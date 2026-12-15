package platform

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strings"
)

// DBTX *sql.DB 与 *sql.Tx 的共同能力，store 方法同时支持事务内外调用。
type DBTX interface {
	ExecContext(ctx context.Context, query string, args ...any) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row
}

// rowScanner *sql.Row 与 *sql.Rows 的共同 Scan 能力。
type rowScanner interface {
	Scan(dest ...any) error
}

// ErrRoomNotFound 房间不存在或已关房；ErrCodeConflict 房号撞号需重试。
var (
	ErrRoomNotFound = errors.New("房间不存在或已关房")
	ErrCodeConflict = errors.New("房间号冲突")
	ErrNotMember    = errors.New("不是房间成员")
	ErrRoomFull     = errors.New("房间人数已达上限")
	ErrForbidden    = errors.New("权限不足")
)

// Store platform 模块 SQL 收口处。
type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

// DB 暴露连接给 service 做事务编排。
func (s *Store) DB() *sql.DB { return s.db }

type roomRow struct {
	id              int64
	code            string
	title           string
	ownerUserID     int64
	settingsJSON    string
	status          string
	version         int64
	createdAt       int64
	locationName    string
	locationAddress string
	latitude        float64
	longitude       float64
	closedAt        sql.NullInt64
	previousRoomID  int64
}

// roomColumns 全列清单，保证 scanRoom 与各查询顺序一致。
const roomColumns = `id, code, title, owner_user_id, settings_json, status, version, created_at,
	location_name, location_address, latitude, longitude, closed_at, COALESCE(previous_room_id, 0)`

func scanRoom(scanner rowScanner) (roomRow, error) {
	var r roomRow
	err := scanner.Scan(&r.id, &r.code, &r.title, &r.ownerUserID, &r.settingsJSON,
		&r.status, &r.version, &r.createdAt,
		&r.locationName, &r.locationAddress, &r.latitude, &r.longitude, &r.closedAt, &r.previousRoomID)
	if errors.Is(err, sql.ErrNoRows) {
		return roomRow{}, ErrRoomNotFound
	}
	return r, err
}

// InsertRoomTx 插入房间；唯一索引冲突交给 service 换号重试。
func (s *Store) InsertRoomTx(ctx context.Context, tx DBTX, r roomRow) (int64, error) {
	res, err := tx.ExecContext(ctx,
		`INSERT INTO rooms(code, title, owner_user_id, settings_json, status, version, created_at,
			location_name, location_address, latitude, longitude, previous_room_id)
		 VALUES(?, ?, ?, ?, 'active', 0, ?, ?, ?, ?, ?, NULLIF(?, 0))`,
		r.code, r.title, r.ownerUserID, r.settingsJSON, r.createdAt,
		r.locationName, r.locationAddress, r.latitude, r.longitude, r.previousRoomID)
	if err != nil {
		// SQLite 唯一约束错误信息含 UNIQUE，保持依赖最小化用字符串判别。
		if isUniqueViolation(err) {
			return 0, ErrCodeConflict
		}
		return 0, err
	}
	return res.LastInsertId()
}

// GetActiveRoom 只查未关房的房间。
func (s *Store) GetActiveRoom(ctx context.Context, code string) (roomRow, error) {
	return scanRoom(s.db.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM rooms WHERE code = ? AND status = 'active'`, code))
}

// GetRoomAnyStatus 成员视角查房间（含已关房），档案回溯用。
func (s *Store) GetRoomAnyStatus(ctx context.Context, code string) (roomRow, error) {
	return scanRoom(s.db.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM rooms WHERE code = ?`, code))
}

// GetRoomByCodeTx 事务内查询房间，包含已结束档案
func (s *Store) GetRoomByCodeTx(ctx context.Context, tx DBTX, code string) (roomRow, error) {
	return scanRoom(tx.QueryRowContext(ctx, `SELECT `+roomColumns+` FROM rooms WHERE code = ?`, code))
}

func (s *Store) GetRoomByID(ctx context.Context, id int64) (roomRow, error) {
	return s.GetRoomByIDTx(ctx, s.db, id)
}

// GetRoomByIDTx 事务内查询版本：单连接池下事务回调必须走 tx，
// 否则会等待自身释放连接形成死锁。
func (s *Store) GetRoomByIDTx(ctx context.Context, tx DBTX, id int64) (roomRow, error) {
	return scanRoom(tx.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM rooms WHERE id = ?`, id))
}

// UpdateSettingsTx 同步房间标题、设置和版本，历史流水与初始余额不在此写入。
func (s *Store) UpdateSettingsTx(ctx context.Context, tx DBTX, roomID int64, title, settingsJSON string) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE rooms SET title = ?, settings_json = ?, version = version + 1
		 WHERE id = ? AND status = 'active'`, title, settingsJSON, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRoomNotFound
	}
	return nil
}

// UpdateLocationTx 更新房间地点并推进版本号。
func (s *Store) UpdateLocationTx(ctx context.Context, tx DBTX, roomID int64, loc Location) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE rooms SET location_name = ?, location_address = ?,
			latitude = ?, longitude = ?, version = version + 1 WHERE id = ?`,
		loc.Name, loc.Address, loc.Latitude, loc.Longitude, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRoomNotFound
	}
	return nil
}

// AddMemberTx 幂等加成员；已存在时返回 false 表示复用。
func (s *Store) AddMemberTx(ctx context.Context, tx DBTX, roomID, userID int64, role string, now int64) (bool, error) {
	if _, err := s.GetMemberRoleTx(ctx, tx, roomID, userID); err == nil {
		return false, nil
	} else if !errors.Is(err, ErrNotMember) {
		return false, err
	}
	_, err := tx.ExecContext(ctx,
		`INSERT INTO room_members(room_id, user_id, role, joined_at)
		 VALUES(?, ?, ?, ?)`, roomID, userID, role, now)
	if err != nil {
		if isUniqueViolation(err) {
			return false, nil
		}
		return false, err
	}
	return true, nil
}

// AddGuestTx 加入手动成员，用户创建由 auth.Store 在同一事务内完成
func (s *Store) AddGuestTx(ctx context.Context, tx DBTX, roomID, userID, now int64) error {
	_, err := tx.ExecContext(ctx,
		`INSERT INTO room_members(room_id, user_id, role, joined_at, is_guest)
		 VALUES(?, ?, 'member', ?, 1)`, roomID, userID, now)
	return err
}

func (s *Store) GetMemberRoleTx(ctx context.Context, tx DBTX, roomID, userID int64) (string, error) {
	var role string
	err := tx.QueryRowContext(ctx,
		`SELECT role FROM room_members WHERE room_id = ? AND user_id = ?`,
		roomID, userID).Scan(&role)
	if errors.Is(err, sql.ErrNoRows) {
		return "", ErrNotMember
	}
	return role, err
}

func (s *Store) CountMembersTx(ctx context.Context, tx DBTX, roomID int64) (int, error) {
	var n int
	err := tx.QueryRowContext(ctx,
		`SELECT COUNT(*) FROM room_members WHERE room_id = ?`, roomID).Scan(&n)
	return n, err
}

// ListMembers 联表 users 取昵称头像，供房间快照。
func (s *Store) ListMembers(ctx context.Context, roomID int64) ([]RoomMember, error) {
	return s.ListMembersTx(ctx, s.db, roomID)
}

// ListMembersTx 事务内版本，避免单连接池事务回调中的自死锁。
func (s *Store) ListMembersTx(ctx context.Context, tx DBTX, roomID int64) ([]RoomMember, error) {
	rows, err := tx.QueryContext(ctx,
		`SELECT m.user_id, u.nickname, u.avatar_url, m.role, m.joined_at, m.is_guest
		 FROM room_members m JOIN users u ON u.id = m.user_id
		 WHERE m.room_id = ? ORDER BY m.joined_at, m.id`, roomID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	out := make([]RoomMember, 0, 8)
	for rows.Next() {
		var m RoomMember
		if err := rows.Scan(&m.UserID, &m.Nickname, &m.Avatar, &m.Role, &m.JoinedAt, &m.IsGuest); err != nil {
			return nil, err
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

// RemoveMemberTx 删成员；返回是否真的删了行。
func (s *Store) RemoveMemberTx(ctx context.Context, tx DBTX, roomID, userID int64) (bool, error) {
	res, err := tx.ExecContext(ctx,
		`DELETE FROM room_members WHERE room_id = ? AND user_id = ?`, roomID, userID)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	return n > 0, err
}

// CloseRoomTx 关房并推进版本号。
func (s *Store) CloseRoomTx(ctx context.Context, tx DBTX, roomID int64, now int64) error {
	res, err := tx.ExecContext(ctx,
		`UPDATE rooms SET status = 'closed', closed_at = ?, version = version + 1
		 WHERE id = ? AND status = 'active'`, now, roomID)
	if err != nil {
		return err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if n == 0 {
		return ErrRoomNotFound
	}
	return nil
}

// BumpVersionTx 任意写操作后推进房间版本，作为 WS 事件对账基准。
func (s *Store) BumpVersionTx(ctx context.Context, tx DBTX, roomID int64) error {
	_, err := tx.ExecContext(ctx,
		`UPDATE rooms SET version = version + 1 WHERE id = ?`, roomID)
	return err
}

// InsertAuditTx 写审计日志，detail 为可序列化结构体。
func (s *Store) InsertAuditTx(ctx context.Context, tx DBTX, roomID, actor int64, action string, detail any, now int64) error {
	raw, err := json.Marshal(detail)
	if err != nil {
		return err
	}
	_, err = tx.ExecContext(ctx,
		`INSERT INTO audit_logs(room_id, actor_user_id, action, detail_json, created_at)
		 VALUES(?, ?, ?, ?, ?)`, roomID, actor, action, string(raw), now)
	return err
}

func isUniqueViolation(err error) bool {
	return err != nil && strings.Contains(err.Error(), "UNIQUE")
}

// ListMyRooms 我参与过的房间（含已关房），按参与记录倒序游标分页。
// cursor 传 0 表示第一页；statusFilter 为空时不过滤状态。
// 返回列表与下一页游标（0 表示没有更多）。
func (s *Store) ListMyRooms(ctx context.Context, userID int64, statusFilter string, cursor int64, limit int) ([]RoomSummary, int64, error) {
	if limit <= 0 || limit > 100 {
		limit = 20
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT m.id, r.code, r.title, r.status, r.created_at, COALESCE(r.closed_at, 0),
		       r.location_name, r.location_address, r.latitude, r.longitude,
		       m.role,
		       (SELECT COUNT(*) FROM room_members WHERE room_id = r.id)
		FROM room_members m
		JOIN rooms r ON r.id = m.room_id
		WHERE m.user_id = ?
		  AND (? = 0 OR m.id < ?)
		  AND (? = '' OR r.status = ?)
		ORDER BY m.id DESC
		LIMIT ?`,
		userID, cursor, cursor, statusFilter, statusFilter, limit)
	if err != nil {
		return nil, 0, err
	}
	defer rows.Close()

	out := make([]RoomSummary, 0, limit)
	var lastMemberID int64
	for rows.Next() {
		var sum RoomSummary
		if err := rows.Scan(
			&lastMemberID,
			&sum.Code, &sum.Title, &sum.Status, &sum.CreatedAt, &sum.ClosedAt,
			&sum.Location.Name, &sum.Location.Address,
			&sum.Location.Latitude, &sum.Location.Longitude,
			&sum.MyRole, &sum.MemberCount,
		); err != nil {
			return nil, 0, err
		}
		out = append(out, sum)
	}
	if err := rows.Err(); err != nil {
		return nil, 0, err
	}
	// 不足一页说明没有更多；否则用本页最后一条成员记录 id 作游标。
	var next int64
	if len(out) == limit {
		next = lastMemberID
	}
	return out, next, nil
}
