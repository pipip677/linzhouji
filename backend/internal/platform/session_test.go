package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"
)

// TestService_ClosePermissions 测试目的：房主/管理员可结束，普通成员与外人不可结束
// 基本验证逻辑：逐角色调用并确认成员保留、重复结束只推进一次版本与审计
func TestService_ClosePermissions(t *testing.T) {
	for _, role := range []string{RoleOwner, RoleAdmin, RoleMember, "outsider"} {
		t.Run(role, func(t *testing.T) {
			ctx := context.Background()
			svc, _, ownerID, memberID := setup(t, 50)
			snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
			if err != nil {
				t.Fatal(err)
			}
			actor := ownerID
			// 构造调用者角色，并保留真实的房间成员关系
			if role != RoleOwner {
				actor = memberID
			}
			if role == RoleAdmin || role == RoleMember {
				_, err = svc.Join(ctx, snap.Room.Code, memberID)
				if err != nil {
					t.Fatal(err)
				}
			}
			if role == RoleAdmin {
				_, err = svc.store.DB().ExecContext(ctx, `UPDATE room_members SET role='admin' WHERE user_id=?`, memberID)
				if err != nil {
					t.Fatal(err)
				}
			}
			before, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
			if err != nil {
				t.Fatal(err)
			}
			err = svc.Close(ctx, snap.Room.Code, actor)
			if role == RoleMember {
				if !errors.Is(err, ErrForbidden) {
					t.Fatalf("普通成员必须拒绝: %v", err)
				}
				return
			}
			if role == "outsider" {
				if !errors.Is(err, ErrNotMember) {
					t.Fatalf("外人必须拒绝: %v", err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			// 重复结束不丢成员、不重复审计和版本
			err = svc.Close(ctx, snap.Room.Code, actor)
			if err != nil {
				t.Fatal(err)
			}
			after, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
			if err != nil {
				t.Fatal(err)
			}
			if after.Room.Status != RoomClosed || after.Room.ClosedAt == 0 || after.Room.Version != before.Room.Version+1 || len(after.Members) != len(before.Members) {
				t.Fatalf("归档数据错误: %+v", after)
			}
			var count int
			err = svc.store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action='room_closed'`).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 1 {
				t.Fatalf("审计不应重复: %d", count)
			}
		})
	}
}

// TestService_NextRoom 测试目的：再开一局沿用手动成员身份和规则，但账单从零开始
// 基本验证逻辑：旧局归档后续局，校验新房号、来源、角色及成员身份，旧档案保持不变
func TestService_NextRoom(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	old, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{BottleSize: 40, UnitName: "盅", AllowDebt: true, InitialScore: 30, Title: "朋友局"}})
	if err != nil {
		t.Fatal(err)
	}
	guest, err := svc.AddGuest(ctx, old.Room.Code, ownerID, "老张")
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.Join(ctx, old.Room.Code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	// 未结束不能续局，非成员不能关联他人历史
	_, err = svc.NextRoom(ctx, old.Room.Code, ownerID)
	if err == nil {
		t.Fatal("进行中的局不能直接再开")
	}
	err = svc.Close(ctx, old.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.NextRoom(ctx, old.Room.Code, memberID)
	if !errors.Is(err, ErrForbidden) {
		t.Fatalf("普通成员不能沿用整桌: %v", err)
	}
	next, err := svc.NextRoom(ctx, old.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if next.Room.Code == old.Room.Code || next.Room.PreviousRoomCode != old.Room.Code || next.Room.Settings.InitialScore != 0 || next.Room.Settings.BottleSize != 40 || next.Room.Settings.UnitName != "盅" {
		t.Fatalf("续局设置错误: %+v", next.Room)
	}
	if len(next.Members) != 2 || next.Members[1].UserID != guest.UserID || !next.Members[1].IsGuest {
		t.Fatalf("只能沿用手动成员，不能替真实用户自动加入: %+v", next.Members)
	}
	archived, err := svc.SnapshotOf(ctx, old.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if len(archived.Members) != 3 || archived.Room.Settings.InitialScore != 30 {
		t.Fatalf("旧档案不能变化: %+v", archived)
	}
}

// TestServer_CloseAndNext 测试目的：HTTP 结束、归档和续局接口可由客户端完整使用
// 基本验证逻辑：检查认证、权限、204 结束响应及 201 新快照
func TestServer_CloseAndNext(t *testing.T) {
	env := newTestEnv(t, 50)
	response := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	var room Snapshot
	err := json.Unmarshal(response.Body.Bytes(), &room)
	if err != nil {
		t.Fatal(err)
	}
	path := "/v1/rooms/" + room.Room.Code
	// 非房间成员与未登录均不可结束
	response = do(t, env, http.MethodPost, path+"/close", env.userToken, "")
	if response.Code != http.StatusForbidden {
		t.Fatalf("外人应拒绝: %d", response.Code)
	}
	response = do(t, env, http.MethodPost, path+"/close", "", "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应拒绝: %d", response.Code)
	}
	response = do(t, env, http.MethodPost, path+"/close", env.ownerToken, "")
	if response.Code != http.StatusNoContent {
		t.Fatalf("结束失败: %d %s", response.Code, response.Body.String())
	}
	response = do(t, env, http.MethodGet, path, env.ownerToken, "")
	if response.Code != http.StatusOK {
		t.Fatalf("历史快照应保留: %d", response.Code)
	}
	response = do(t, env, http.MethodPost, path+"/next", env.ownerToken, "")
	if response.Code != http.StatusCreated {
		t.Fatalf("续局失败: %d %s", response.Code, response.Body.String())
	}
	var next Snapshot
	err = json.Unmarshal(response.Body.Bytes(), &next)
	if err != nil {
		t.Fatal(err)
	}
	if next.Room.PreviousRoomCode != room.Room.Code || next.Room.Status != RoomActive {
		t.Fatalf("续局返回错误: %+v", next.Room)
	}
}

// TestService_SessionIsolation 测试目的：续局不能越权关联他人历史，人数超限完整回滚
// 基本验证逻辑：尝试外人关联旧局与超限续局，检查房间数不增加
func TestService_SessionIsolation(t *testing.T) {
	ctx := context.Background()
	svc, users, ownerID, _ := setup(t, 50)
	old, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AddGuest(ctx, old.Room.Code, ownerID, "老张")
	if err != nil {
		t.Fatal(err)
	}
	err = svc.Close(ctx, old.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	outsider, err := users.CreateTemp(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	// 外人即使知道旧房号也不能关联
	_, err = svc.CreateRoom(ctx, outsider.ID, CreateRoomParams{PreviousRoomCode: old.Room.Code})
	if !errors.Is(err, ErrNotMember) {
		t.Fatalf("外人不能关联他人历史: %v", err)
	}
	svc.maxMembers = 1
	_, err = svc.NextRoom(ctx, old.Room.Code, ownerID)
	if !errors.Is(err, ErrRoomFull) {
		t.Fatalf("超限不能续局: %v", err)
	}
	// 新房间与成员插入必须一起回滚
	var count int
	err = svc.store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM rooms`).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 1 {
		t.Fatalf("失败不能留下新房: %d", count)
	}
}
