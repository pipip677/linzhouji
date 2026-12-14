package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// TestService_AddGuest 测试目的：独自开局可添加手动成员并与真实成员共存
// 基本验证逻辑：检查昵称、来源、版本、审计和快照读回
func TestService_AddGuest(t *testing.T) {
	ctx := context.Background()
	svc, users, ownerID, memberID := setup(t, 3)
	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	// 无需等待他人进房，房主可直接添加成员
	guest, err := svc.AddGuest(ctx, snap.Room.Code, ownerID, " 老张 ")
	if err != nil {
		t.Fatal(err)
	}
	if guest.Nickname != "老张" || !guest.IsGuest || guest.Role != RoleMember || guest.UserID == ownerID {
		t.Fatalf("手动成员字段错误: %+v", guest)
	}
	user, err := users.GetByID(ctx, guest.UserID)
	if err != nil {
		t.Fatal(err)
	}
	if !user.IsTemp || user.OpenID != "" {
		t.Fatalf("手动成员不应绑定微信: %+v", user)
	}
	// 真实好友可以继续加入同一局，并与手动成员区分
	joined, err := svc.Join(ctx, snap.Room.Code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	if len(joined.Members) != 3 || !joined.Members[1].IsGuest || joined.Members[2].IsGuest {
		t.Fatalf("混合成员来源错误: %+v", joined.Members)
	}
	again, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Room.Version != snap.Room.Version+2 || again.Members[1] != guest {
		t.Fatalf("版本或成员未持久化: %+v", again)
	}
	var audits int
	err = svc.store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM audit_logs WHERE action = 'guest_added' AND actor_user_id = ?`, ownerID).Scan(&audits)
	if err != nil {
		t.Fatal(err)
	}
	if audits != 1 {
		t.Fatalf("应写一次添加审计，实际 %d", audits)
	}
	// 手动成员占用人数名额，房间满后不能继续添加
	_, err = svc.AddGuest(ctx, snap.Room.Code, ownerID, "老李")
	if !errors.Is(err, ErrRoomFull) {
		t.Fatalf("满房应拒绝添加，实际 %v", err)
	}
}

// TestService_AddGuestRejected 测试目的：拒绝越权、非法名字与已关房写入
// 基本验证逻辑：覆盖各角色、名字边界及房间状态，失败不创建用户
func TestService_AddGuestRejected(t *testing.T) {
	cases := []struct {
		name, role, nickname string
		closed               bool
		want                 error
	}{
		{name: "普通成员", role: RoleMember, nickname: "老张", want: ErrForbidden},
		{name: "管理员", role: RoleAdmin, nickname: "老张", want: ErrForbidden},
		{name: "外人", role: "outsider", nickname: "老张", want: ErrNotMember},
		{name: "空名字", role: RoleOwner, nickname: "  "},
		{name: "超长名字", role: RoleOwner, nickname: strings.Repeat("张", 25)},
		{name: "已关房", role: RoleOwner, nickname: "老张", closed: true, want: ErrRoomNotFound},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			svc, _, ownerID, memberID := setup(t, 50)
			snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
			if err != nil {
				t.Fatal(err)
			}
			actor := ownerID
			// 构造被拒绝的调用者身份与房间状态
			if tc.role != RoleOwner {
				actor = memberID
			}
			if tc.role == RoleMember || tc.role == RoleAdmin {
				_, err = svc.Join(ctx, snap.Room.Code, memberID)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.role == RoleAdmin {
				_, err = svc.store.DB().ExecContext(ctx, `UPDATE room_members SET role = 'admin' WHERE user_id = ?`, memberID)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.closed {
				err = svc.Leave(ctx, snap.Room.Code, ownerID)
				if err != nil {
					t.Fatal(err)
				}
			}
			_, err = svc.AddGuest(ctx, snap.Room.Code, actor, tc.nickname)
			if err == nil || (tc.want != nil && !errors.Is(err, tc.want)) {
				t.Fatalf("错误不符合预期: %v", err)
			}
			// 失败不能遗留临时用户
			var count int
			err = svc.store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
			if err != nil {
				t.Fatal(err)
			}
			if count != 2 {
				t.Fatalf("拒绝添加后用户数应不变，实际 %d", count)
			}
		})
	}
}

// TestService_AddGuestRollback 测试目的：审计失败时不遗留半成品成员或用户
// 基本验证逻辑：让审计写入失败，验证用户、成员与版本均回滚
func TestService_AddGuestRollback(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	// 在隔离测试库中模拟事务尾部落库失败
	_, err = svc.store.DB().ExecContext(ctx, `CREATE TRIGGER fail_guest_audit BEFORE INSERT ON audit_logs WHEN NEW.action = 'guest_added' BEGIN SELECT RAISE(ABORT, 'audit failed'); END`)
	if err != nil {
		t.Fatal(err)
	}
	_, err = svc.AddGuest(ctx, snap.Room.Code, ownerID, "老张")
	if err == nil {
		t.Fatal("审计失败应使添加失败")
	}
	again, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Members) != 1 || again.Room.Version != snap.Room.Version {
		t.Fatalf("事务未回滚: %+v", again)
	}
	var count int
	err = svc.store.DB().QueryRowContext(ctx, `SELECT COUNT(*) FROM users`).Scan(&count)
	if err != nil {
		t.Fatal(err)
	}
	if count != 2 {
		t.Fatalf("回滚后不应遗留临时用户，实际 %d", count)
	}
}

// TestServer_AddGuest 测试目的：手动添加接口遵守认证、参数和响应契约
// 基本验证逻辑：通过真实 HTTP handler 检查各状态码与返回成员
func TestServer_AddGuest(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	var snap Snapshot
	err := json.Unmarshal(rec.Body.Bytes(), &snap)
	if err != nil {
		t.Fatal(err)
	}
	path := "/v1/rooms/" + snap.Room.Code + "/guests"
	// 无认证与非房主不能添加
	rec = do(t, env, http.MethodPost, path, "", `{"nickname":"老张"}`)
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应 401，实际 %d", rec.Code)
	}
	rec = do(t, env, http.MethodPost, "/v1/rooms/"+snap.Room.Code+"/join", env.userToken, "")
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Body.String())
	}
	rec = do(t, env, http.MethodPost, path, env.userToken, `{"nickname":"老张"}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("普通成员应 403，实际 %d", rec.Code)
	}
	for _, body := range []string{`{`, `{}`, `{"nickname":"  "}`} {
		rec = do(t, env, http.MethodPost, path, env.ownerToken, body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法请求 %q 应 400，实际 %d", body, rec.Code)
		}
	}
	// 正常返回成员，不返回登录 token
	rec = do(t, env, http.MethodPost, path, env.ownerToken, `{"nickname":"老张"}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("添加失败: %d %s", rec.Code, rec.Body.String())
	}
	var member RoomMember
	err = json.Unmarshal(rec.Body.Bytes(), &member)
	if err != nil {
		t.Fatal(err)
	}
	if member.UserID == 0 || !member.IsGuest || member.Nickname != "老张" || strings.Contains(rec.Body.String(), "token") {
		t.Fatalf("响应不符合契约: %s", rec.Body.String())
	}
}
