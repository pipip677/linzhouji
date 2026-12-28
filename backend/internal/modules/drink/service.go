// Package drink 喝酒记分模块 service 层：用例编排、权限与欠账规则，
// 不 import net/http；房间/成员能力通过 platform.Store 防腐接口访问。
package drink

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/pipip677/linzhouji/internal/platform"
)

// Service drink 用例层。
type Service struct {
	db    *sql.DB
	store *Store
	rooms *platform.Store
	now   func() int64
}

func NewService(db *sql.DB, store *Store, rooms *platform.Store) *Service {
	return &Service{
		db:    db,
		store: store,
		rooms: rooms,
		now:   func() int64 { return time.Now().Unix() },
	}
}

// withNow 测试替换时钟。
func (s *Service) withNow(now func() int64) *Service {
	s.now = now
	return s
}

// CreateRecord 记分：owner/admin 给任意成员加/减个，事务内完成全部校验与落库。
func (s *Service) CreateRecord(ctx context.Context, code string, operatorID int64, in CreateRecordInput) (Record, error) {
	if in.Kind == "" {
		in.Kind = RecordScore
	}
	switch in.Kind {
	case RecordScore:
		err := ValidateDelta(in.Delta)
		if err != nil {
			return Record{}, err
		}
	case RecordBottle:
		if in.Delta != 0 {
			return Record{}, ErrInvalidKind
		}
	default:
		return Record{}, ErrInvalidKind
	}

	var out Record
	err := s.withTx(ctx, func(tx DBTX) error {
		room, err := s.rooms.GetActiveRoomInfoTx(ctx, tx, code)
		if err != nil {
			return err
		}
		// 仅房主/管理员可记分。
		if _, err := s.rooms.RequireRoleTx(ctx, tx, room.ID, operatorID, platform.RoleOwner, platform.RoleAdmin); err != nil {
			return err
		}
		// 目标必须是房间成员。
		if err := s.rooms.IsMemberTx(ctx, tx, room.ID, in.TargetUserID); err != nil {
			return platform.ErrNotMember
		}

		if in.Kind == RecordBottle {
			in.Delta = -room.Settings.BottleSize
		}

		// 欠账校验：聚合目标当前余额后判断。
		aggs, err := s.store.AggregateTx(ctx, tx, room.ID)
		if err != nil {
			return err
		}
		balance := int64(room.Settings.InitialScore)
		for _, a := range aggs {
			if a.userID == in.TargetUserID {
				balance = a.balance + int64(room.Settings.InitialScore)
				break
			}
		}
		if !CanApply(balance, in.Delta, room.Settings.AllowDebt) {
			return ErrDebtNotAllowed
		}

		id, err := s.store.InsertRecordTx(ctx, tx, room.ID, in, operatorID, s.now())
		if err != nil {
			return err
		}
		if err := s.rooms.BumpVersionTx(ctx, tx, room.ID); err != nil {
			return err
		}
		if err := s.rooms.InsertAuditTx(ctx, tx, room.ID, operatorID, "drink_record_added",
			map[string]any{"recordId": id, "target": in.TargetUserID, "delta": in.Delta, "kind": in.Kind}, s.now()); err != nil {
			return err
		}
		row, err := s.store.GetRecordTx(ctx, tx, room.ID, id)
		if err != nil {
			return err
		}
		out = s.decorate(ctx, tx, room, row)
		return nil
	})
	return out, err
}

// RevokeRecord 撤销流水（软删），仅 owner/admin，撤销后统计自动排除。
func (s *Service) RevokeRecord(ctx context.Context, code string, operatorID, recordID int64) error {
	return s.withTx(ctx, func(tx DBTX) error {
		room, err := s.rooms.GetActiveRoomInfoTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if _, err := s.rooms.RequireRoleTx(ctx, tx, room.ID, operatorID, platform.RoleOwner, platform.RoleAdmin); err != nil {
			return err
		}
		if err := s.store.RevokeRecordTx(ctx, tx, room.ID, recordID, operatorID, s.now()); err != nil {
			return err
		}
		if err := s.rooms.BumpVersionTx(ctx, tx, room.ID); err != nil {
			return err
		}
		return s.rooms.InsertAuditTx(ctx, tx, room.ID, operatorID, "drink_record_revoked",
			map[string]any{"recordId": recordID}, s.now())
	})
}

// ScoreBoard 房间记分视图：成员余额/累计 + 统计卡片，房间成员可见。
func (s *Service) ScoreBoard(ctx context.Context, code string, userID int64) (ScoreView, error) {
	room, err := s.rooms.GetRoomInfo(ctx, code)
	if err != nil {
		return ScoreView{}, err
	}
	if err := s.rooms.IsMemberTx(ctx, s.rooms.DB(), room.ID, userID); err != nil {
		return ScoreView{}, err
	}

	members, err := s.rooms.ListMembers(ctx, room.ID)
	if err != nil {
		return ScoreView{}, err
	}
	aggs, err := s.store.AggregateTx(ctx, s.rooms.DB(), room.ID)
	if err != nil {
		return ScoreView{}, err
	}
	aggByUser := make(map[int64]memberAgg, len(aggs))
	for _, a := range aggs {
		aggByUser[a.userID] = a
	}

	scores := make([]MemberScore, 0, len(members))
	totals := make([]MemberTotals, 0, len(members))
	for _, m := range members {
		agg := aggByUser[m.UserID]
		balance := agg.balance + int64(room.Settings.InitialScore)
		score := MemberScore{
			UserID:         m.UserID,
			Nickname:       m.Nickname,
			AvatarURL:      m.Avatar,
			Role:           m.Role,
			IsGuest:        m.IsGuest,
			Balance:        balance,
			DrunkTotal:     agg.drunkTotal,
			ClearedBottles: agg.clearedBottles,
			Display:        FormatBottleUnits(balance, room.Settings.BottleSize),
		}
		scores = append(scores, score)
		totals = append(totals, MemberTotals{
			UserID: m.UserID, Nickname: m.Nickname,
			Balance: balance, DrunkTotal: agg.drunkTotal,
			ClearedBottles: agg.clearedBottles,
		})
	}

	return ScoreView{
		Members:   scores,
		RankCards: BuildRankCards(totals, room.Settings.BottleSize),
	}, nil
}

// RecordsPage 流水分页，房间成员可见。
func (s *Service) RecordsPage(ctx context.Context, code string, userID, cursor int64, limit int) ([]Record, int64, error) {
	room, err := s.rooms.GetRoomInfo(ctx, code)
	if err != nil {
		return nil, 0, err
	}
	if err := s.rooms.IsMemberTx(ctx, s.rooms.DB(), room.ID, userID); err != nil {
		return nil, 0, err
	}
	rows, next, err := s.store.ListRecords(ctx, room.ID, cursor, limit)
	if err != nil {
		return nil, 0, err
	}
	members, err := s.rooms.ListMembers(ctx, room.ID)
	if err != nil {
		return nil, 0, err
	}
	nameByID := make(map[int64]platform.RoomMember, len(members))
	for _, m := range members {
		nameByID[m.UserID] = m
	}
	out := make([]Record, 0, len(rows))
	for _, row := range rows {
		out = append(out, recordToView(row, room.Code, nameByID))
	}
	return out, next, nil
}

// decorate 事务内把存储行转成对外结构并补昵称。
func (s *Service) decorate(ctx context.Context, tx DBTX, room platform.RoomInfo, row recordRow) Record {
	members, _ := s.rooms.ListMembersTx(ctx, tx, room.ID)
	nameByID := make(map[int64]platform.RoomMember, len(members))
	for _, m := range members {
		nameByID[m.UserID] = m
	}
	return recordToView(row, room.Code, nameByID)
}

func recordToView(row recordRow, code string, nameByID map[int64]platform.RoomMember) Record {
	target := nameByID[row.targetUserID]
	operator := nameByID[row.operatorUserID]
	return Record{
		ID:             row.id,
		RoomCode:       code,
		TargetUserID:   row.targetUserID,
		TargetNickname: target.Nickname,
		Delta:          row.delta,
		OperatorUserID: row.operatorUserID,
		OperatorName:   operator.Nickname,
		Remark:         row.remark,
		Revoked:        row.revoked,
		CreatedAt:      row.createdAt,
		Kind:           row.kind,
	}
}

func (s *Service) withTx(ctx context.Context, fn func(tx DBTX) error) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}

// PreviousSession 读取本人参与过的上一局，不将历史结余写入新账单
func (s *Service) PreviousSession(ctx context.Context, code string, userID int64) (PreviousSessionResponse, error) {
	var currentID int64
	if code != "" {
		current, err := s.rooms.GetRoomInfo(ctx, code)
		if err != nil {
			return PreviousSessionResponse{}, err
		}
		currentID = current.ID
	}
	var out PreviousSessionResponse
	err := s.withTx(ctx, func(tx DBTX) error {
		var previous platform.RoomInfo
		if currentID != 0 {
			current, err := s.rooms.GetRoomInfoTx(ctx, tx, currentID)
			if err != nil {
				return err
			}
			err = s.rooms.IsMemberTx(ctx, tx, currentID, userID)
			if err != nil {
				return err
			}
			if current.PreviousRoomID != 0 {
				previous, err = s.rooms.GetRoomInfoTx(ctx, tx, current.PreviousRoomID)
				if err != nil {
					return err
				}
				err = s.rooms.IsMemberTx(ctx, tx, previous.ID, userID)
				if err != nil && !errors.Is(err, platform.ErrNotMember) {
					return err
				}
				if err != nil {
					previous = platform.RoomInfo{}
				}
			}
		}
		if previous.ID == 0 {
			room, err := s.rooms.PreviousRoomInfoTx(ctx, tx, userID, currentID)
			if errors.Is(err, platform.ErrRoomNotFound) {
				return nil
			}
			if err != nil {
				return err
			}
			previous = room
		}
		members, err := s.rooms.ListMembersTx(ctx, tx, previous.ID)
		if err != nil {
			return err
		}
		aggregates, err := s.store.AggregateTx(ctx, tx, previous.ID)
		if err != nil {
			return err
		}
		balances := make(map[int64]int64, len(aggregates))
		for _, aggregate := range aggregates {
			balances[aggregate.userID] = aggregate.balance
		}
		session := &PreviousSession{RoomCode: previous.Code, Title: previous.Title, ClosedAt: previous.ClosedAt, BottleSize: previous.Settings.BottleSize, UnitName: previous.Settings.UnitName, Members: make([]PreviousMember, 0, len(members))}
		for _, member := range members {
			session.Members = append(session.Members, PreviousMember{UserID: member.UserID, Nickname: member.Nickname, Balance: balances[member.UserID] + int64(previous.Settings.InitialScore), IsGuest: member.IsGuest})
			if member.UserID == userID {
				session.CanRestart = member.Role == platform.RoleOwner || member.Role == platform.RoleAdmin
			}
		}
		out.Session = session
		return nil
	})
	return out, err
}
