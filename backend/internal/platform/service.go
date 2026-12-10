package platform

import (
	"context"
	"crypto/rand"
	"encoding/json"
	"errors"
	"io"
	"time"
)

// Service 房间生命周期用例层。角色校验在本层完成，server 只做协议转换。
type Service struct {
	store       *Store
	maxMembers  int
	randReader  io.Reader
	now         func() int64
}

func NewService(store *Store, maxMembers int) *Service {
	return &Service{
		store:      store,
		maxMembers: maxMembers,
		randReader: rand.Reader,
		now:        func() int64 { return time.Now().Unix() },
	}
}

// withClock/withRand 仅供测试替换。
func (s *Service) withClock(now func() int64) *Service { s.now = now; return s }
func (s *Service) withRand(r io.Reader) *Service       { s.randReader = r; return s }

// Snapshot 房间快照（drink 数据由后续模块在自己的用例里补充）。
type Snapshot struct {
	Room    Room         `json:"room"`
	Members []RoomMember `json:"members"`
}

const maxCodeRetries = 5

// CreateRoom 开房：房号冲突自动重试，房间 + owner 成员 + 审计同事务提交。
func (s *Service) CreateRoom(ctx context.Context, ownerID int64, settings RoomSettings) (Snapshot, error) {
	norm, ok := settings.Normalize()
	if !ok {
		return Snapshot{}, errors.New("房间设置非法")
	}
	settingsJSON, err := json.Marshal(norm)
	if err != nil {
		return Snapshot{}, err
	}
	now := s.now()

	var row roomRow
	for attempt := 0; attempt < maxCodeRetries; attempt++ {
		code, err := GenerateRoomCode(s.randReader)
		if err != nil {
			return Snapshot{}, err
		}
		txErr := s.withTx(ctx, func(tx DBTX) error {
			id, err := s.store.InsertRoomTx(ctx, tx, roomRow{
				code: code, title: norm.Title, ownerUserID: ownerID,
				settingsJSON: string(settingsJSON), createdAt: now,
			})
			if err != nil {
				return err
			}
			if _, err := s.store.AddMemberTx(ctx, tx, id, ownerID, RoleOwner, now); err != nil {
				return err
			}
			if err := s.store.InsertAuditTx(ctx, tx, id, ownerID, "room_created",
				map[string]any{"code": code}, now); err != nil {
				return err
			}
			r, err := s.store.GetRoomByIDTx(ctx, tx, id)
			if err != nil {
				return err
			}
			row = r
			return nil
		})
		if errors.Is(txErr, ErrCodeConflict) {
			continue
		}
		if txErr != nil {
			return Snapshot{}, txErr
		}
		// 事务已提交，走普通连接读快照。
		return s.snapshotOf(ctx, s.store.db, row)
	}
	return Snapshot{}, errors.New("房号生成连续冲突，请重试")
}

// Join 进房，重复进房幂等，不产生重复成员与审计。
func (s *Service) Join(ctx context.Context, code string, userID int64) (Snapshot, error) {
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	now := s.now()

	err = s.withTx(ctx, func(tx DBTX) error {
		if _, err := s.store.GetMemberRoleTx(ctx, tx, row.id, userID); err == nil {
			return nil // 已在房间，幂等返回
		} else if !errors.Is(err, ErrNotMember) {
			return err
		}
		count, err := s.store.CountMembersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		if count >= s.maxMembers {
			return ErrRoomFull
		}
		added, err := s.store.AddMemberTx(ctx, tx, row.id, userID, RoleMember, now)
		if err != nil {
			return err
		}
		if added {
			if err := s.store.InsertAuditTx(ctx, tx, row.id, userID, "member_joined", nil, now); err != nil {
				return err
			}
			return s.store.BumpVersionTx(ctx, tx, row.id)
		}
		return nil
	})
	if err != nil {
		return Snapshot{}, err
	}
	return s.snapshotOf(ctx, s.store.db, row)
}

// Leave 退房；owner 退房直接关房。
func (s *Service) Leave(ctx context.Context, code string, userID int64) error {
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return err
	}
	now := s.now()

	return s.withTx(ctx, func(tx DBTX) error {
		role, err := s.store.GetMemberRoleTx(ctx, tx, row.id, userID)
		if err != nil {
			return err
		}
		if role == RoleOwner {
			if err := s.store.CloseRoomTx(ctx, tx, row.id, now); err != nil {
				return err
			}
			return s.store.InsertAuditTx(ctx, tx, row.id, userID, "room_closed", nil, now)
		}
		removed, err := s.store.RemoveMemberTx(ctx, tx, row.id, userID)
		if err != nil {
			return err
		}
		if removed {
			if err := s.store.InsertAuditTx(ctx, tx, row.id, userID, "member_left", nil, now); err != nil {
				return err
			}
			return s.store.BumpVersionTx(ctx, tx, row.id)
		}
		return nil
	})
}

// SnapshotOf 成员视角的房间快照，非成员拒绝。
func (s *Service) SnapshotOf(ctx context.Context, code string, userID int64) (Snapshot, error) {
	row, err := s.store.GetActiveRoom(ctx, code)
	if err != nil {
		return Snapshot{}, err
	}
	if _, err := s.store.GetMemberRoleTx(ctx, s.store.db, row.id, userID); err != nil {
		return Snapshot{}, err
	}
	return s.snapshotOf(ctx, s.store.db, row)
}

func (s *Service) snapshotOf(ctx context.Context, tx DBTX, row roomRow) (Snapshot, error) {
	var settings RoomSettings
	if err := json.Unmarshal([]byte(row.settingsJSON), &settings); err != nil {
		return Snapshot{}, err
	}
	members, err := s.store.ListMembersTx(ctx, tx, row.id)
	if err != nil {
		return Snapshot{}, err
	}
	return Snapshot{
		Room: Room{
			Code:        row.code,
			Settings:    settings,
			OwnerUserID: row.ownerUserID,
			Status:      row.status,
			Version:     row.version,
			CreatedAt:   row.createdAt,
		},
		Members: members,
	}, nil
}

func (s *Service) withTx(ctx context.Context, fn func(tx DBTX) error) error {
	tx, err := s.store.DB().BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() { _ = tx.Rollback() }()
	if err := fn(tx); err != nil {
		return err
	}
	return tx.Commit()
}
