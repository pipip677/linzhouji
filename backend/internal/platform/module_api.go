package platform

import (
	"context"
	"encoding/json"
)

// RoomInfo 暴露给业务模块的房间只读信息（防腐层：不泄露 roomRow 存储结构）。
type RoomInfo struct {
	ID             int64
	Code           string
	OwnerUserID    int64
	Status         string
	Version        int64
	Settings       RoomSettings
	Title          string
	ClosedAt       int64
	PreviousRoomID int64
}

func roomRowToInfo(r roomRow) (RoomInfo, error) {
	var settings RoomSettings
	if err := json.Unmarshal([]byte(r.settingsJSON), &settings); err != nil {
		return RoomInfo{}, err
	}
	return RoomInfo{
		ID: r.id, Code: r.code, OwnerUserID: r.ownerUserID,
		Status: r.status, Version: r.version, Settings: settings,
		Title: r.title, ClosedAt: r.closedAt.Int64, PreviousRoomID: r.previousRoomID,
	}, nil
}

// GetRoomInfo 按房号读取房间信息，包含已关房档案
func (s *Store) GetRoomInfo(ctx context.Context, code string) (RoomInfo, error) {
	row, err := s.GetRoomAnyStatus(ctx, code)
	if err != nil {
		return RoomInfo{}, err
	}
	return roomRowToInfo(row)
}

// GetActiveRoomInfo 按房号查进行中的房间（模块用例入口）。
func (s *Store) GetActiveRoomInfo(ctx context.Context, code string) (RoomInfo, error) {
	row, err := s.GetActiveRoom(ctx, code)
	if err != nil {
		return RoomInfo{}, err
	}
	return roomRowToInfo(row)
}

// GetActiveRoomInfoTx 事务内版本：单连接池下事务回调必须走 tx，否则自死锁。
func (s *Store) GetActiveRoomInfoTx(ctx context.Context, tx DBTX, code string) (RoomInfo, error) {
	row, err := scanRoom(tx.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM rooms WHERE code = ? AND status = 'active'`, code))
	if err != nil {
		return RoomInfo{}, err
	}
	return roomRowToInfo(row)
}

// GetRoomInfoTx 事务内按 id 查房间，供模块在同一事务里读取设置。
func (s *Store) GetRoomInfoTx(ctx context.Context, tx DBTX, roomID int64) (RoomInfo, error) {
	row, err := s.GetRoomByIDTx(ctx, tx, roomID)
	if err != nil {
		return RoomInfo{}, err
	}
	return roomRowToInfo(row)
}

// RequireRoleTx 校验用户在房间内且具备指定角色之一，返回其实际角色。
func (s *Store) RequireRoleTx(ctx context.Context, tx DBTX, roomID, userID int64, roles ...string) (string, error) {
	role, err := s.GetMemberRoleTx(ctx, tx, roomID, userID)
	if err != nil {
		return "", err
	}
	for _, allowed := range roles {
		if role == allowed {
			return role, nil
		}
	}
	return role, ErrForbidden
}

// IsMemberTx 校验目标用户是否房间成员。
func (s *Store) IsMemberTx(ctx context.Context, tx DBTX, roomID, userID int64) error {
	_, err := s.GetMemberRoleTx(ctx, tx, roomID, userID)
	return err
}

// PreviousRoomInfoTx 读取本人参与过的最近已结束酒局，按结束时间排序
func (s *Store) PreviousRoomInfoTx(ctx context.Context, tx DBTX, userID, beforeRoomID int64) (RoomInfo, error) {
	row, err := scanRoom(tx.QueryRowContext(ctx,
		`SELECT `+roomColumns+` FROM rooms WHERE status = 'closed'
   AND (? = 0 OR (id < ? AND closed_at <= (SELECT created_at FROM rooms WHERE id = ?)))
   AND EXISTS (SELECT 1 FROM room_members WHERE room_id = rooms.id AND user_id = ?)
   ORDER BY closed_at DESC, id DESC LIMIT 1`, beforeRoomID, beforeRoomID, beforeRoomID, userID))
	if err != nil {
		return RoomInfo{}, err
	}
	return roomRowToInfo(row)
}
