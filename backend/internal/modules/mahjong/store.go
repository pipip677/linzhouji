package mahjong

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// DBTX *sql.DB 与 *sql.Tx 的共同能力。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// 存储错误，service 层转业务语义。
var (
	ErrNotFound      = errors.New("麻将房间不存在")
	ErrCodeConflict  = errors.New("房号冲突")
	ErrPlayerMissing = errors.New("玩家不在该房间")
)

// Store mahjong 模块 SQL 收口，只操作 mj_* 三张表。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sql.DB { return s.db }

type roomRow struct {
	id             int64
	code           string
	hostUserID     int64
	capacity       int32
	startScore     int64
	status         string
	pendingJSON    string
	settlementJSON string
	version        int64
	createdAt      int64
	startedAt      sql.NullInt64
	settledAt      sql.NullInt64
	endedAt        sql.NullInt64
}

const roomColumns = `id, code, host_user_id, capacity, start_score, status,
	pending_json, settlement_json, version, created_at, started_at, settled_at, ended_at`

func scanRoom(scanner interface{ Scan(...any) error }) (roomRow, error) {
	var r roomRow
	err := scanner.Scan(&r.id, &r.code, &r.hostUserID, &r.capacity, &r.startScore,
		&r.status, &r.pendingJSON, &r.settlementJSON, &r.version,
		&r.createdAt, &r.startedAt, &r.settledAt, &r.endedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return roomRow{}, ErrNotFound
	}
	return r, err
}

// GetActiveByCode 按房号查任意状态房间（麻将房号全局唯一，含已结束）。
func (s *Store) GetByCode(ctx context.Context, code string) (roomRow, error) {
	return s.GetByCodeTx(ctx, s.db, code)
}

func (s *Store) GetByCodeTx(ctx context.Context, tx DBTX, code string) (roomRow, error) {
	return scanRoom(tx.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM mj_rooms WHERE code = ?`, code))
}

func (s *Store) GetByIDTx(ctx context.Context, tx DBTX, id int64) (roomRow, error) {
	return scanRoom(tx.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM mj_rooms WHERE id = ?`, id))
}

// InsertRoomTx 插房；唯一索引冲突返回 ErrCodeConflict 供换号重试。
func (s *Store) InsertRoomTx(ctx context.Context, tx DBTX, r roomRow) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO mj_rooms(code, host_user_id, capacity, start_score, status,
			pending_json, settlement_json, version, created_at)
		 VALUES(?, ?, ?, ?, 'waiting', '', '', 0, ?)`,
		r.code, r.hostUserID, r.capacity, r.startScore, r.createdAt)
	if err != nil {
		if isUniqueViolation(err) {
			return 0, ErrCodeConflict
		}
		return 0, err
	}
	return res.LastInsertId()
}

// UpdateRoomStatusTx 状态迁移并推进版本。
func (s *Store) UpdateRoomStatusTx(ctx context.Context, tx DBTX, roomID int64, status Status, now int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE mj_rooms SET status = ?, version = version + 1,
			started_at = CASE WHEN ? = 'playing' THEN ? ELSE started_at END,
			settled_at = CASE WHEN ? = 'settled' THEN ? ELSE settled_at END,
			ended_at = CASE WHEN ? = 'ended' THEN ? ELSE ended_at END
		 WHERE id = ?`,
		status, status, now, status, now, status, now, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// SetStartScoreTx 房主调整起始分（仅 waiting 态允许，由 service 保证）。
func (s *Store) SetStartScoreTx(ctx context.Context, tx DBTX, roomID, startScore int64) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_rooms SET start_score = ?, version = version + 1 WHERE id = ?`,
		startScore, roomID)
	return err
}

// SetAllScoresTx 把房间内所有玩家分数重置为同一值（未开局时改起始分用）。
func (s *Store) SetAllScoresTx(ctx context.Context, tx DBTX, roomID, score int64) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_players SET score = ? WHERE room_id = ?`, score, roomID)
	return err
}

// ShiftScoresTx 给房间内所有玩家同步加减同一分差（进行中改起始分用，保持净分不变）。
func (s *Store) ShiftScoresTx(ctx context.Context, tx DBTX, roomID, delta int64) error {
	if delta == 0 {
		return nil
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_players SET score = score + ? WHERE room_id = ?`, delta, roomID)
	return err
}

// SavePendingTx 写入/清空待确认结算（pending 为 nil 时清空）。
func (s *Store) SavePendingTx(ctx context.Context, tx DBTX, roomID int64, pending *PendingSettlement) error {
	raw := ""
	if pending != nil {
		b, err := json.Marshal(pending)
		if err != nil {
			return err
		}
		raw = string(b)
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_rooms SET pending_json = ?, version = version + 1 WHERE id = ?`, raw, roomID)
	return err
}

// SaveSettlementTx 落最终结算并清空 pending。
func (s *Store) SaveSettlementTx(ctx context.Context, tx DBTX, roomID int64, st Settlement, now int64) error {
	raw, err := json.Marshal(st)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`UPDATE mj_rooms SET settlement_json = ?, pending_json = '',
			status = 'settled', settled_at = ?, version = version + 1 WHERE id = ?`,
		string(raw), now, roomID)
	return err
}

// ClearRoundTx 再来一局：重置玩家分、清流水（由 service 在同事务删记录）。
func (s *Store) ResetRoomForRestartTx(ctx context.Context, tx DBTX, roomID, startScore, now int64) error {
	if _, err := tx.ExecContext(ctx,
		`UPDATE mj_rooms SET status = 'playing', started_at = ?, settled_at = NULL,
			pending_json = '', settlement_json = '', start_score = ?,
			version = version + 1 WHERE id = ?`, now, startScore, roomID); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_players SET score = ? WHERE room_id = ?`, startScore, roomID)
	return err
}

// ---------- 玩家 ----------

func (s *Store) AddPlayerTx(ctx context.Context, tx DBTX, roomID, userID int64, nickname, avatar string, score int64, seat int32, now int64) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO mj_players(room_id, user_id, nickname, avatar_url, score, seat, joined_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?)`,
		roomID, userID, nickname, avatar, score, seat, now)
	if err != nil {
		if isUniqueViolation(err) {
			return ErrPlayerMissing // 已存在视为幂等冲突，由 service 先查
		}
		return err
	}
	return nil
}

func (s *Store) GetPlayerTx(ctx context.Context, tx DBTX, roomID, userID int64) (Player, error) {
	var p Player
	err := tx.QueryRowContext(ctx,
		`SELECT user_id, nickname, avatar_url, score, seat, joined_at
		 FROM mj_players WHERE room_id = ? AND user_id = ?`, roomID, userID).
		Scan(&p.UserID, &p.Nickname, &p.Avatar, &p.Score, &p.Seat, &p.JoinedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Player{}, ErrPlayerMissing
	}
	return p, err
}

func (s *Store) ListPlayersTx(ctx context.Context, tx DBTX, roomID int64) ([]Player, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT user_id, nickname, avatar_url, score, seat, joined_at
		 FROM mj_players WHERE room_id = ? ORDER BY seat, id`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := make([]Player, 0, 6)
	for rows.Next() {
		var p Player
		if err := rows.Scan(&p.UserID, &p.Nickname, &p.Avatar, &p.Score, &p.Seat, &p.JoinedAt); err != nil {
			return nil, err
		}
		out = append(out, p)
	}
	return out, rows.Err()
}

func (s *Store) CountPlayersTx(ctx context.Context, tx DBTX, roomID int64) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mj_players WHERE room_id = ?`, roomID).Scan(&n)
	return n, err
}

// ListMyRooms 按加入顺序倒序返回用户参与的麻将房间
func (s *Store) ListMyRooms(ctx context.Context, userID, cursor int64, limit int) ([]RoomHistory, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT p.id, r.code, r.status, r.host_user_id, r.capacity,
		       (SELECT COUNT(*) FROM mj_players WHERE room_id = r.id),
		       r.start_score, p.score, r.created_at,
		       COALESCE(r.ended_at, r.settled_at, 0)
		FROM mj_players p
		JOIN mj_rooms r ON r.id = p.room_id
		WHERE p.user_id = ? AND (? = 0 OR p.id < ?)
		ORDER BY p.id DESC
		LIMIT ?`, userID, cursor, cursor, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]RoomHistory, 0, limit)
	var lastPlayerID int64
	for rows.Next() {
		var item RoomHistory
		var hostID int64
		var status string
		if err := rows.Scan(
			&lastPlayerID, &item.Code, &status, &hostID, &item.Capacity,
			&item.MemberCount, &item.StartScore, &item.MyScore,
			&item.CreatedAt, &item.ClosedAt,
		); err != nil {
			return nil, 0, err
		}
		item.Status = Status(status)
		item.MyRole = "member"
		if hostID == userID {
			item.MyRole = "host"
		}
		out = append(out, item)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var next int64
	if len(out) == limit {
		next = lastPlayerID
	}
	return out, next, nil
}

func (s *Store) UpdateScoreTx(ctx context.Context, tx DBTX, roomID, userID, delta int64) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE mj_players SET score = score + ? WHERE room_id = ? AND user_id = ?`,
		delta, roomID, userID)
	return err
}

func (s *Store) RenamePlayerTx(ctx context.Context, tx DBTX, roomID, userID int64, nickname string) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE mj_players SET nickname = ? WHERE room_id = ? AND user_id = ?`,
		nickname, roomID, userID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil || n == 0 {
		return ErrPlayerMissing
	}
	return nil
}

func (s *Store) RemovePlayerTx(ctx context.Context, tx DBTX, roomID, userID int64) (bool, error) {
	res, err := tx.ExecContext(ctx,
		`DELETE FROM mj_players WHERE room_id = ? AND user_id = ?`, roomID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// ---------- 流水 ----------

func (s *Store) InsertTransferTx(ctx context.Context, tx DBTX, roomID, fromID, toID, amount int64, typ string, status TransferStatus, reverseOf sql.NullInt64, now int64) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO mj_records(room_id, from_user_id, to_user_id, amount, type, reverse_of_id, status, created_at)
		 VALUES(?, ?, ?, ?, ?, ?, ?, ?)`,
		roomID, fromID, toID, amount, typ, reverseOf, string(status), now)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

func (s *Store) GetTransferTx(ctx context.Context, tx DBTX, roomID, recordID int64) (Transfer, error) {
	var t Transfer
	var reverse sql.NullInt64
	var status string
	err := tx.QueryRowContext(ctx,
		`SELECT id, from_user_id, to_user_id, amount, type, reverse_of_id, status, created_at
		 FROM mj_records WHERE id = ? AND room_id = ?`, recordID, roomID).
		Scan(&t.ID, &t.FromUserID, &t.ToUserID, &t.Amount, &t.Type, &reverse, &status, &t.CreatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return Transfer{}, ErrNotFound
	}
	t.ReverseOfID = reverse.Int64
	t.Status = TransferStatus(status)
	return t, err
}

// UpdateTransferStatusTx 变更转账确认状态。
func (s *Store) UpdateTransferStatusTx(ctx context.Context, tx DBTX, roomID, recordID int64, status TransferStatus) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE mj_records SET status = ? WHERE id = ? AND room_id = ?`,
		string(status), recordID, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

// ListPendingForUserTx 查某玩家作为收款方、待其确认的转账。
func (s *Store) ListPendingForUserTx(ctx context.Context, tx DBTX, roomID, userID int64) ([]Transfer, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT id, from_user_id, to_user_id, amount, type, reverse_of_id, status, created_at
		 FROM mj_records WHERE room_id = ? AND to_user_id = ? AND status = 'pending'
		 ORDER BY id`, roomID, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanTransfers(rows)
}

// HasReverseOfTx 是否已有冲正指向某条流水。
func (s *Store) HasReverseOfTx(ctx context.Context, tx DBTX, roomID, originalID int64) (bool, error) {
	var n int
	err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM mj_records WHERE room_id = ? AND reverse_of_id = ?`,
		roomID, originalID).Scan(&n)
	return n > 0, err
}

func (s *Store) DeleteRecordsTx(ctx context.Context, tx DBTX, roomID int64) error {
	_, err := tx.ExecContext(ctx, `DELETE FROM mj_records WHERE room_id = ?`, roomID)
	return err
}

func (s *Store) ListRecords(ctx context.Context, roomID, cursor int64, limit int) ([]Transfer, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, from_user_id, to_user_id, amount, type, reverse_of_id, status, created_at
		 FROM mj_records WHERE room_id = ? AND (? = 0 OR id < ?)
		 ORDER BY id DESC LIMIT ?`, roomID, cursor, cursor, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()
	out, err := scanTransfers(rows)
	if err != nil {
		return nil, 0, err
	}
	var next int64
	if len(out) == limit {
		next = out[len(out)-1].ID
	}
	return out, next, nil
}

// scanTransfers 扫描多行流水（统一含 status 列）。
func scanTransfers(rows interface {
	Next() bool
	Scan(dest ...any) error
	Err() error
	Close() error
}) ([]Transfer, error) {
	out := make([]Transfer, 0, 8)
	for rows.Next() {
		var t Transfer
		var reverse sql.NullInt64
		var status string
		if err := rows.Scan(&t.ID, &t.FromUserID, &t.ToUserID, &t.Amount,
			&t.Type, &reverse, &status, &t.CreatedAt); err != nil {
			return nil, err
		}
		t.ReverseOfID = reverse.Int64
		t.Status = TransferStatus(status)
		out = append(out, t)
	}
	return out, rows.Err()
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}
