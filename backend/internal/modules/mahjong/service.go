// Package mahjong service 层：麻将房间用例、状态机与权限。
// 不 import net/http；用户资料通过 UserProvider 防腐接口获取，不直读 users 表。
package mahjong

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"io"
	"time"
)

// UserInfo 防腐层只暴露麻将需要的用户字段。
type UserInfo struct {
	ID       int64
	Nickname string
	Avatar   string
}

// UserProvider 由 main 用 auth.Store 适配注入。
type UserProvider interface {
	MahjongUser(ctx context.Context, userID int64) (UserInfo, error)
}

// Service 麻将用例层。
type Service struct {
	store *Store
	users UserProvider
	now   func() int64
	rand  io.Reader
}

func NewService(store *Store, users UserProvider) *Service {
	return &Service{
		store: store,
		users: users,
		now:   func() int64 { return time.Now().UnixMilli() },
		rand:  rand.Reader,
	}
}

// withClock/withRand 仅供测试替换。
func (s *Service) withClock(now func() int64) *Service { s.now = now; return s }
func (s *Service) withRand(r io.Reader) *Service       { s.rand = r; return s }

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

// loadActiveTx 取房间并校验处于可操作状态（未结束）。
func (s *Service) loadActiveTx(ctx context.Context, tx DBTX, code string) (roomRow, error) {
	row, err := s.store.GetByCodeTx(ctx, tx, code)
	if err != nil {
		return roomRow{}, err
	}
	if Status(row.status) == StatusEnded {
		return roomRow{}, ErrRoomEnded
	}
	return row, nil
}

// assertPlaying 校验房间处于进行中（waiting 态不能转分/冲正）。
func assertPlaying(row roomRow) error {
	switch Status(row.status) {
	case StatusEnded:
		return ErrRoomEnded
	case StatusSettled:
		return ErrRoundSettled
	}
	return nil
}

func (s *Service) assertNotSettling(row roomRow) error {
	if row.pendingJSON != "" {
		return ErrSettling
	}
	return nil
}

// ---------- 开房 / 进房 / 查询 ----------

// CreateRoom 开房：房号冲突自动重试，房主作为首个玩家。
func (s *Service) CreateRoom(ctx context.Context, user UserInfo, capacity int, startScore int64) (*Room, error) {
	start, err := NormalizeStartScore(startScore)
	if err != nil {
		return nil, err
	}
	cap := NormalizeCapacity(capacity)
	now := s.now()

	var row roomRow
	for attempt := 0; attempt < 5; attempt++ {
		code, err := GenerateCode(s.rand, func(c string) bool {
			_, e := s.store.GetByCode(ctx, c)
			return e == nil
		})
		if err != nil {
			if errors.Is(err, ErrCodeGenerate) {
				continue
			}
			return nil, err
		}
		txErr := s.withTx(ctx, func(tx DBTX) error {
			id, err := s.store.InsertRoomTx(ctx, tx, roomRow{
				code: code, hostUserID: user.ID, capacity: int32(cap),
				startScore: start, createdAt: now,
			})
			if err != nil {
				return err
			}
			if err := s.store.AddPlayerTx(ctx, tx, id, user.ID,
				truncateNick(user.Nickname), user.Avatar, start, 0, now); err != nil {
				return err
			}
			r, err := s.store.GetByIDTx(ctx, tx, id)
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
			return nil, txErr
		}
		return s.assembleRoom(ctx, s.store.DB(), row)
	}
	return nil, errors.New("开房失败，请重试")
}

// Join 进房，重复进房幂等返回当前房间。
func (s *Service) Join(ctx context.Context, code string, user UserInfo) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if err := s.assertNotSettling(row); err != nil {
			return err
		}
		// 已在房间：幂等。
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, user.ID); err == nil {
			return nil
		}
		count, err := s.store.CountPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		if count >= int(row.capacity) {
			return ErrRoomFull
		}
		// 仅 waiting 态允许加入新玩家。
		if Status(row.status) != StatusWaiting {
			return ErrAlreadyStarted
		}
		return s.store.AddPlayerTx(ctx, tx, row.id, user.ID,
			truncateNick(user.Nickname), user.Avatar, row.startScore, int32(count), s.now())
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, user.ID)
}

// Get 查询房间，非成员拒绝。
func (s *Service) Get(ctx context.Context, code string, userID int64) (*Room, error) {
	row, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetPlayerTx(ctx, s.store.DB(), row.id, userID); err != nil {
		return nil, ErrNotPlayer
	}
	return s.assembleRoom(ctx, s.store.DB(), row)
}

// ---------- 开局 ----------

func (s *Service) Start(ctx context.Context, code string, hostID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.hostUserID != hostID {
			return ErrHostOnly
		}
		if Status(row.status) == StatusPlaying {
			return ErrAlreadyStarted
		}
		count, err := s.store.CountPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		if count < MinCapacity {
			return ErrNeedTwoPlayers
		}
		return s.store.UpdateRoomStatusTx(ctx, tx, row.id, StatusPlaying, s.now())
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, hostID)
}

// ---------- 转分 / 冲正 ----------

func (s *Service) Give(ctx context.Context, code string, fromID, toID int64, amount int64, typ string) (*Room, *Transfer, error) {
	if err := ValidateGiveAmount(amount); err != nil {
		return nil, nil, err
	}
	if fromID == toID {
		return nil, nil, ErrSelfTransfer
	}
	typ = NormalizeTransferType(typ)
	var transferID int64
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if err := assertPlaying(row); err != nil {
			return err
		}
		if err := s.assertNotSettling(row); err != nil {
			return err
		}
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, fromID); err != nil {
			return ErrNotPlayer
		}
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, toID); err != nil {
			return ErrNotPlayer
		}
		// 只生成 pending 记录，不立即改分；待收款方 Confirm 后才落账。
		id, err := s.store.InsertTransferTx(ctx, tx, row.id, fromID, toID, amount,
			typ, TransferPending, sql.NullInt64{}, s.now())
		if err != nil {
			return err
		}
		transferID = id
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	room, err := s.Get(ctx, code, fromID)
	if err != nil {
		return nil, nil, err
	}
	tr, err := s.store.GetTransferTx(ctx, s.store.DB(), room.ID, transferID)
	if err != nil {
		return nil, nil, err
	}
	return room, &tr, nil
}

// Confirm 收款方确认一笔 pending 转账：状态置 confirmed 并真正调整双方分数。
func (s *Service) Confirm(ctx context.Context, code string, userID, recordID int64) (*Room, *Transfer, error) {
	var confirmed Transfer
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if err := assertPlaying(row); err != nil {
			return err
		}
		rec, err := s.store.GetTransferTx(ctx, tx, row.id, recordID)
		if err != nil {
			return err
		}
		if rec.ToUserID != userID {
			return ErrOnlyPayeeConfirm
		}
		if rec.Status != TransferPending {
			return ErrTransferState
		}
		if err := s.store.UpdateTransferStatusTx(ctx, tx, row.id, recordID, TransferConfirmed); err != nil {
			return err
		}
		if err := s.store.UpdateScoreTx(ctx, tx, row.id, rec.FromUserID, -rec.Amount); err != nil {
			return err
		}
		if err := s.store.UpdateScoreTx(ctx, tx, row.id, rec.ToUserID, rec.Amount); err != nil {
			return err
		}
		confirmed = rec
		confirmed.Status = TransferConfirmed
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	room, err := s.Get(ctx, code, userID)
	return room, &confirmed, err
}

// Reject 收款方拒收一笔 pending 转账：状态置 rejected，双方分数不变。
func (s *Service) Reject(ctx context.Context, code string, userID, recordID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if err := assertPlaying(row); err != nil {
			return err
		}
		rec, err := s.store.GetTransferTx(ctx, tx, row.id, recordID)
		if err != nil {
			return err
		}
		if rec.ToUserID != userID {
			return ErrOnlyPayeeConfirm
		}
		if rec.Status != TransferPending {
			return ErrTransferState
		}
		return s.store.UpdateTransferStatusTx(ctx, tx, row.id, recordID, TransferRejected)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, userID)
}

// ListPending 查当前用户作为收款方待确认的转账。
func (s *Service) ListPending(ctx context.Context, code string, userID int64) ([]Transfer, error) {
	row, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, err
	}
	if _, err := s.store.GetPlayerTx(ctx, s.store.DB(), row.id, userID); err != nil {
		return nil, ErrNotPlayer
	}
	return s.store.ListPendingForUserTx(ctx, s.store.DB(), row.id, userID)
}

// Reverse 原收款人发起冲正，生成一笔反向流水并回滚分数。
func (s *Service) Reverse(ctx context.Context, code string, playerID, recordID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if err := assertPlaying(row); err != nil {
			return err
		}
		rec, err := s.store.GetTransferTx(ctx, tx, row.id, recordID)
		if err != nil {
			return err
		}
		// 只能冲正已经确认落账的转账；pending/rejected 不参与。
		if rec.Status != TransferConfirmed {
			return ErrTransferState
		}
		if rec.ReverseOfID != 0 {
			return ErrReverseSelf
		}
		reversed, err := s.store.HasReverseOfTx(ctx, tx, row.id, recordID)
		if err != nil {
			return err
		}
		if reversed {
			return ErrAlreadyReversed
		}
		if rec.ToUserID != playerID {
			return ErrOnlyPayeeReverse
		}
		// 冲正本身是对已落账记录的纠正，直接 confirmed 并即时改分。
		id, err := s.store.InsertTransferTx(ctx, tx, row.id, playerID, rec.FromUserID,
			rec.Amount, TransferNormal, TransferConfirmed,
			sql.NullInt64{Int64: recordID, Valid: true}, s.now())
		if err != nil {
			return err
		}
		// 反向：原收款人减、原付款人加。
		if err := s.store.UpdateScoreTx(ctx, tx, row.id, playerID, -rec.Amount); err != nil {
			return err
		}
		if err := s.store.UpdateScoreTx(ctx, tx, row.id, rec.FromUserID, rec.Amount); err != nil {
			return err
		}
		_ = id
		return nil
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, playerID)
}

// ---------- 设置 / 改名 / 踢人 ----------

func (s *Service) UpdateStartScore(ctx context.Context, code string, hostID, startScore int64) (*Room, error) {
	start, err := NormalizeStartScore(startScore)
	if err != nil {
		return nil, err
	}
	err = s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.hostUserID != hostID {
			return ErrHostOnly
		}
		if err := s.assertNotSettling(row); err != nil {
			return err
		}
		// 改起始分不能改变每个人的净输赢：未开局直接对齐新起始分，
		// 进行中则给全桌同步加减差额（分数会变、净分不变，零和仍成立）。
		switch Status(row.status) {
		case StatusSettled:
			return ErrRoundSettled
		case StatusWaiting:
			if err := s.store.SetAllScoresTx(ctx, tx, row.id, start); err != nil {
				return err
			}
		default:
			if err := s.store.ShiftScoresTx(ctx, tx, row.id, start-row.startScore); err != nil {
				return err
			}
		}
		return s.store.SetStartScoreTx(ctx, tx, row.id, start)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, hostID)
}

// Rename 玩家改自己昵称；房主可改任意人。
func (s *Service) Rename(ctx context.Context, code string, operatorID, targetID int64, nickname string) (*Room, error) {
	name := truncateNick(nickname)
	if name == "" {
		return nil, errors.New("昵称不能为空")
	}
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		op, err := s.store.GetPlayerTx(ctx, tx, row.id, operatorID)
		if err != nil {
			return ErrNotPlayer
		}
		if targetID != operatorID && !op.IsHost && row.hostUserID != operatorID {
			return ErrHostOnly
		}
		return s.store.RenamePlayerTx(ctx, tx, row.id, targetID, name)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, operatorID)
}

func (s *Service) Kick(ctx context.Context, code string, hostID, targetID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.hostUserID != hostID {
			return ErrHostOnly
		}
		if err := s.assertNotSettling(row); err != nil {
			return err
		}
		if targetID == hostID {
			return errors.New("不能踢自己")
		}
		target, err := s.store.GetPlayerTx(ctx, tx, row.id, targetID)
		if err != nil {
			return ErrPlayerMissing
		}
		if target.Score != row.startScore {
			return ErrPlayerHasScore
		}
		_, err = s.store.RemovePlayerTx(ctx, tx, row.id, targetID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, hostID)
}

// ---------- 结算流程 ----------

func (s *Service) RequestSettle(ctx context.Context, code string, hostID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.hostUserID != hostID {
			return ErrHostOnly
		}
		if err := assertPlaying(row); err != nil {
			return err
		}
		if row.pendingJSON != "" {
			return ErrSettling
		}
		count, err := s.store.CountPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		if count < MinCapacity {
			return ErrNeedTwoPlayers
		}
		players, err := s.store.ListPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		st := s.buildSettlement(row, players)
		pending := &PendingSettlement{
			RequestedBy: hostID, RequestedAt: s.now(), Settlement: st,
		}
		return s.store.SavePendingTx(ctx, tx, row.id, pending)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, hostID)
}

func (s *Service) ConfirmSettle(ctx context.Context, code string, playerID int64) (*Room, *Settlement, error) {
	var settled Settlement
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.pendingJSON == "" {
			return ErrNoPending
		}
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, playerID); err != nil {
			return ErrNotPlayer
		}
		if playerID == row.hostUserID {
			return ErrNeedOtherConfirm
		}
		players, err := s.store.ListPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		st := s.buildSettlement(row, players)
		if err := s.store.SaveSettlementTx(ctx, tx, row.id, st, s.now()); err != nil {
			return err
		}
		settled = st
		return nil
	})
	if err != nil {
		return nil, nil, err
	}
	room, err := s.Get(ctx, code, playerID)
	return room, &settled, err
}

func (s *Service) CancelSettle(ctx context.Context, code string, playerID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, playerID); err != nil {
			return ErrNotPlayer
		}
		if row.pendingJSON == "" {
			return ErrNoPending
		}
		return s.store.SavePendingTx(ctx, tx, row.id, nil)
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, playerID)
}

// Restart 房主再来一局：分数重置、流水清空、回到 playing。
func (s *Service) Restart(ctx context.Context, code string, hostID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if row.hostUserID != hostID {
			return ErrHostOnly
		}
		if err := s.store.DeleteRecordsTx(ctx, tx, row.id); err != nil {
			return err
		}
		return s.store.ResetRoomForRestartTx(ctx, tx, row.id, row.startScore, s.now())
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, hostID)
}

// Leave 成员退房；房主在非进行中可关闭房间。
func (s *Service) Leave(ctx context.Context, code string, playerID int64) (*Room, error) {
	err := s.withTx(ctx, func(tx DBTX) error {
		row, err := s.loadActiveTx(ctx, tx, code)
		if err != nil {
			return err
		}
		if _, err := s.store.GetPlayerTx(ctx, tx, row.id, playerID); err != nil {
			return ErrNotPlayer
		}
		if err := s.assertNotSettling(row); err != nil {
			return err
		}
		if row.hostUserID == playerID {
			if Status(row.status) == StatusPlaying {
				return ErrGameInProgress
			}
			return s.store.UpdateRoomStatusTx(ctx, tx, row.id, StatusEnded, s.now())
		}
		// 成员：已有分数变动则需先结算。
		players, err := s.store.ListPlayersTx(ctx, tx, row.id)
		if err != nil {
			return err
		}
		for _, p := range players {
			if p.UserID == playerID && p.Score != row.startScore {
				return ErrPlayerHasScore
			}
		}
		_, err = s.store.RemovePlayerTx(ctx, tx, row.id, playerID)
		return err
	})
	if err != nil {
		return nil, err
	}
	return s.Get(ctx, code, playerID)
}

// ListRecords 流水分页，房间成员可见。
func (s *Service) ListRecords(ctx context.Context, code string, userID, cursor int64, limit int) ([]Transfer, int64, error) {
	row, err := s.store.GetByCode(ctx, code)
	if err != nil {
		return nil, 0, err
	}
	if _, err := s.store.GetPlayerTx(ctx, s.store.DB(), row.id, userID); err != nil {
		return nil, 0, ErrNotPlayer
	}
	return s.store.ListRecords(ctx, row.id, cursor, limit)
}

// ListMyRooms 查询我参与过的麻将房间，供通用历史页分类展示
func (s *Service) ListMyRooms(ctx context.Context, userID, cursor int64, limit int) ([]RoomHistory, int64, error) {
	if userID <= 0 {
		return nil, 0, ErrNotPlayer
	}
	return s.store.ListMyRooms(ctx, userID, cursor, limit)
}

// ---------- 装配与领域桥接 ----------

func (s *Service) buildSettlement(row roomRow, players []Player) Settlement {
	scores := make([]PlayerScore, 0, len(players))
	for _, p := range players {
		scores = append(scores, PlayerScore{
			UserID: p.UserID, Nickname: p.Nickname, Score: p.Score,
		})
	}
	return BuildSettlement(row.startScore, scores)
}

func (s *Service) assembleRoom(ctx context.Context, q DBTX, row roomRow) (*Room, error) {
	players, err := s.store.ListPlayersTx(ctx, q, row.id)
	if err != nil {
		return nil, err
	}
	for i := range players {
		players[i].IsHost = players[i].UserID == row.hostUserID
	}
	room := &Room{
		ID: row.id, Code: row.code, HostID: row.hostUserID,
		Capacity: row.capacity, StartScore: row.startScore,
		Status: Status(row.status), Players: players, Version: row.version,
		CreatedAt: row.createdAt,
		StartedAt: row.startedAt.Int64, SettledAt: row.settledAt.Int64,
		EndedAt: row.endedAt.Int64,
	}
	// 解析待确认结算与最终结算快照（空串表示无）。
	if row.pendingJSON != "" {
		var pending PendingSettlement
		if err := json.Unmarshal([]byte(row.pendingJSON), &pending); err == nil {
			room.Pending = &pending
		}
	}
	if row.settlementJSON != "" {
		var st Settlement
		if err := json.Unmarshal([]byte(row.settlementJSON), &st); err == nil {
			room.Settlement = &st
		}
	}
	return room, nil
}

// truncateNick 昵称最长 8 字，与原云函数规则一致。
func truncateNick(name string) string {
	r := []rune(name)
	if len(r) > 8 {
		return string(r[:8])
	}
	return name
}
