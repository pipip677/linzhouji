package drink

import (
	"context"
	"database/sql"
	"errors"
)

// DBTX *sql.DB 与 *sql.Tx 共同能力，store 同时支持事务内外调用。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// Store drink 模块全部 SQL 收口处，只操作 drink_records 表，
// 房间/成员信息通过 platform 能力获取，不跨模块读对方的表。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

func (s *Store) DB() *sql.DB { return s.db }

type recordRow struct {
	id             int64
	roomID         int64
	targetUserID   int64
	delta          int32
	operatorUserID int64
	remark         string
	revoked        bool
	revokedBy      sql.NullInt64
	revokedAt      sql.NullInt64
	createdAt      int64
	kind           string
}

// InsertRecordTx 写入一条流水并返回自增 id。
func (s *Store) InsertRecordTx(ctx context.Context, tx DBTX, roomID int64, in CreateRecordInput, operatorID, now int64) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO drink_records
		   (room_id, target_user_id, delta, operator_user_id, remark, revoked, created_at, kind)
		 VALUES(?, ?, ?, ?, ?, 0, ?, ?)`,
		roomID, in.TargetUserID, in.Delta, operatorID, in.Remark, now, in.Kind)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// GetRecordTx 取单条流水（含已撤销），不存在返回 ErrRecordNotFound。
func (s *Store) GetRecordTx(ctx context.Context, tx DBTX, roomID, recordID int64) (recordRow, error) {
	var r recordRow
	var revoked int
	err := tx.QueryRowContext(ctx,
		`SELECT id, room_id, target_user_id, delta, operator_user_id, remark,
		        revoked, revoked_by, revoked_at, created_at, kind
		 FROM drink_records WHERE id = ? AND room_id = ?`, recordID, roomID).
		Scan(&r.id, &r.roomID, &r.targetUserID, &r.delta, &r.operatorUserID,
			&r.remark, &revoked, &r.revokedBy, &r.revokedAt, &r.createdAt, &r.kind)
	if errors.Is(err, sql.ErrNoRows) {
		return recordRow{}, ErrRecordNotFound
	}
	if err != nil {
		return recordRow{}, err
	}
	r.revoked = revoked == 1
	return r, nil
}

// RevokeRecordTx 软删：置 revoked 并记录撤销人与时间，已撤销返回 ErrRecordRevoked。
func (s *Store) RevokeRecordTx(ctx context.Context, tx DBTX, roomID, recordID, operatorID, now int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE drink_records SET revoked = 1, revoked_by = ?, revoked_at = ?
		 WHERE id = ? AND room_id = ? AND revoked = 0`,
		operatorID, now, recordID, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		// 区分「不存在」与「已撤销」。
		if _, err := s.GetRecordTx(ctx, tx, roomID, recordID); err != nil {
			return err
		}
		return ErrRecordRevoked
	}
	return nil
}

// memberAgg 聚合查询行。
type memberAgg struct {
	userID         int64
	balance        int64
	drunkTotal     int64
	clearedBottles int64
}

// AggregateTx 按用户聚合有效流水（排除已撤销），balance=Σdelta，
// drunkTotal=Σ 正向 delta，clearedBottles=有效划瓶记录数。
func (s *Store) AggregateTx(ctx context.Context, tx DBTX, roomID int64) ([]memberAgg, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT target_user_id,
		        COALESCE(SUM(delta), 0) AS balance,
		        COALESCE(SUM(CASE WHEN delta > 0 THEN delta ELSE 0 END), 0) AS drunk,
		        COALESCE(SUM(CASE WHEN kind = 'bottle' THEN 1 ELSE 0 END), 0) AS cleared_bottles
		 FROM drink_records
		 WHERE room_id = ? AND revoked = 0
		 GROUP BY target_user_id`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]memberAgg, 0, 8)
	for rows.Next() {
		var a memberAgg
		if err := rows.Scan(&a.userID, &a.balance, &a.drunkTotal, &a.clearedBottles); err != nil {
			return nil, err
		}
		out = append(out, a)
	}
	return out, rows.Err()
}

// ListRecords 分页取流水（最新在前），返回行与总数。
func (s *Store) ListRecords(ctx context.Context, roomID int64, cursor int64, limit int) ([]recordRow, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	// 游标用 record id：首页 cursor=0，后续传上一页最小 id。
	args := []any{roomID, cursor, cursor, limit}
	rows, err := s.db.QueryContext(ctx,
		`SELECT id, room_id, target_user_id, delta, operator_user_id, remark,
		        revoked, revoked_by, revoked_at, created_at, kind
		 FROM drink_records
		 WHERE room_id = ? AND (? = 0 OR id < ?)
		 ORDER BY id DESC LIMIT ?`, args...)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]recordRow, 0, limit)
	var minID int64
	for rows.Next() {
		var r recordRow
		var revoked int
		if err := rows.Scan(&r.id, &r.roomID, &r.targetUserID, &r.delta, &r.operatorUserID,
			&r.remark, &revoked, &r.revokedBy, &r.revokedAt, &r.createdAt, &r.kind); err != nil {
			return nil, 0, err
		}
		r.revoked = revoked == 1
		out = append(out, r)
		minID = r.id
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}

	var total int64
	if err := s.db.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM drink_records WHERE room_id = ?`, roomID).Scan(&total); err != nil {
		return nil, 0, err
	}
	var next int64
	if len(out) == limit {
		next = minID
	}
	return out, next, nil
}
