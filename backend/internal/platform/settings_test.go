package platform

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"
	"testing"
)

// TestSettingsPatch_Apply 测试目的：验证部分设置合并、显式 false 和边界校验
// 基本验证逻辑：保留未传字段，接受合法换算率并拒绝越界/空单位/超长标题
func TestSettingsPatch_Apply(t *testing.T) {
	current := RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: true, InitialScore: 3, Title: "好友酒局"}
	size := int32(30)
	debt := false
	next, err := (SettingsPatch{BottleSize: &size, AllowDebt: &debt}).Apply(current)
	if err != nil || next.BottleSize != 30 || next.AllowDebt || next.UnitName != "个" || next.InitialScore != 3 {
		t.Fatalf("部分设置合并错误: %+v %v", next, err)
	}
	for _, tc := range []SettingsPatch{
		{},
		func() SettingsPatch { n := int32(0); return SettingsPatch{BottleSize: &n} }(),
		func() SettingsPatch { n := int32(1001); return SettingsPatch{BottleSize: &n} }(),
		func() SettingsPatch { n := " "; return SettingsPatch{UnitName: &n} }(),
		func() SettingsPatch { n := strings.Repeat("字", 5); return SettingsPatch{UnitName: &n} }(),
		func() SettingsPatch { n := strings.Repeat("字", 41); return SettingsPatch{Title: &n} }(),
	} {
		if _, err := tc.Apply(current); !errors.Is(err, ErrInvalidSettings) {
			t.Fatalf("非法设置未拒绝: %+v / %v", tc, err)
		}
	}
}

// TestServer_UpdateSettings 测试目的：验证房主能修改设置且普通成员、归档房间被拒绝
// 基本验证逻辑：检查版本、审计、同值幂等与 HTTP 错误映射
func TestServer_UpdateSettings(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	var snap Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	code, version := snap.Room.Code, snap.Room.Version
	// 普通成员先加入再尝试修改。
	if rec = do(t, env, http.MethodPost, "/v1/rooms/"+code+"/join", env.userToken, ""); rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	rec = do(t, env, http.MethodPut, "/v1/rooms/"+code+"/settings", env.userToken, `{"settings":{"bottleSize":30}}`)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("成员改设置应 403，实际 %d", rec.Code)
	}
	rec = do(t, env, http.MethodPut, "/v1/rooms/"+code+"/settings", env.ownerToken, `{"settings":{"bottleSize":30,"allowDebt":false,"title":"  新酒局  "}}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("房主改设置失败: %d %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Room.Settings.BottleSize != 30 || snap.Room.Settings.AllowDebt || snap.Room.Settings.Title != "新酒局" || snap.Room.Version != version+2 {
		t.Fatalf("设置/版本错误: %+v", snap.Room)
	}
	// 同值重复提交保持版本不变。
	rec = do(t, env, http.MethodPut, "/v1/rooms/"+code+"/settings", env.ownerToken, `{"settings":{"bottleSize":30}}`)
	if rec.Code != http.StatusOK {
		t.Fatal(rec.Code)
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if snap.Room.Version != version+2 {
		t.Fatalf("同值设置不应推进版本: %d", snap.Room.Version)
	}
	// 未知字段与非法值均为 400。
	for _, body := range []string{`{}`, `{"settings":null}`, `{"settings":{}}`, `{"settings":{"bottleSize":null}}`, `{"settings":{"bottleSize":1.5}}`, `{"settings":{"initialScore":10}}`, `{"settings":{"bottleSize":1001}}`, `{"settings":{"unknown":1}}`, `{"settings":{"bottleSize":20}} {}`} {
		rec = do(t, env, http.MethodPut, "/v1/rooms/"+code+"/settings", env.ownerToken, body)
		if rec.Code != http.StatusBadRequest {
			t.Fatalf("非法设置应 400: %d %s", rec.Code, rec.Body.String())
		}
	}
	// 房主关房后修改返回 404。
	if rec = do(t, env, http.MethodPost, "/v1/rooms/"+code+"/close", env.ownerToken, ""); rec.Code != http.StatusNoContent {
		t.Fatal(rec.Code)
	}
	rec = do(t, env, http.MethodPut, "/v1/rooms/"+code+"/settings", env.ownerToken, `{"settings":{"bottleSize":20}}`)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("归档房间设置应 404，实际 %d", rec.Code)
	}
}

// TestService_SettingsPermissionsAndAudit 测试目的：管理员可调整设置，外人不能修改；标题、审计与版本同步
// 基本验证逻辑：在本地 SQLite 提升成员角色，更新单位并检查审计内容、初始分保留和标题同步
func TestService_SettingsPermissionsAndAudit(t *testing.T) {
	ctx := context.Background()
	svc, users, ownerID, memberID := setup(t, 50)
	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: true, InitialScore: 5}})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, snap.Room.Code, memberID); err != nil {
		t.Fatal(err)
	}
	outsider, err := users.CreateTemp(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	unit, title := " 盅 ", "新酒局"
	if _, err := svc.UpdateSettings(ctx, snap.Room.Code, outsider.ID, SettingsPatch{UnitName: &unit}); !errors.Is(err, ErrNotMember) {
		t.Fatalf("外人应拒绝: %v", err)
	}
	// 管理员只修改传入的项，其余沿用当前设置
	if _, err := svc.store.db.ExecContext(ctx, `UPDATE room_members SET role='admin' WHERE user_id=?`, memberID); err != nil {
		t.Fatal(err)
	}
	updated, err := svc.UpdateSettings(ctx, snap.Room.Code, memberID, SettingsPatch{UnitName: &unit, Title: &title})
	if err != nil || updated.Room.Settings.UnitName != "盅" || updated.Room.Settings.InitialScore != 5 || !updated.Room.Settings.AllowDebt {
		t.Fatalf("管理员更新失败: %+v %v", updated, err)
	}
	var count int
	var detail, storedTitle string
	if err := svc.store.db.QueryRowContext(ctx, `SELECT COUNT(*), detail_json FROM audit_logs WHERE action='settings_changed'`).Scan(&count, &detail); err != nil {
		t.Fatal(err)
	}
	if count != 1 || !strings.Contains(detail, `"before"`) || !strings.Contains(detail, `"after"`) {
		t.Fatalf("审计错误: %d %s", count, detail)
	}
	if err := svc.store.db.QueryRowContext(ctx, `SELECT title FROM rooms WHERE code=?`, snap.Room.Code).Scan(&storedTitle); err != nil {
		t.Fatal(err)
	}
	if storedTitle != title {
		t.Fatalf("列表标题未同步: %s", storedTitle)
	}
	// 清空标题不改变换算率，缺失房间有明确错误
	empty := ""
	updated, err = svc.UpdateSettings(ctx, snap.Room.Code, ownerID, SettingsPatch{Title: &empty})
	if err != nil || updated.Room.Settings.Title != "" || updated.Room.Settings.BottleSize != 20 {
		t.Fatalf("清空标题失败: %+v %v", updated, err)
	}
	if _, err := svc.UpdateSettings(ctx, "ZZZZZZ", ownerID, SettingsPatch{UnitName: &unit}); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("不存在房间应拒绝: %v", err)
	}
}

// TestService_SettingsAuditRollback 测试目的：审计写入失败时，设置、标题与版本不能部分提交
// 基本验证逻辑：用 SQLite 触发器模拟审计失败，再读快照核对原值
func TestService_SettingsAuditRollback(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	// 触发器仅影响本测试的内存库
	if _, err := svc.store.db.ExecContext(ctx, `CREATE TRIGGER fail_settings_audit BEFORE INSERT ON audit_logs WHEN NEW.action='settings_changed' BEGIN SELECT RAISE(ABORT, 'audit unavailable'); END`); err != nil {
		t.Fatal(err)
	}
	size := int32(30)
	if _, err := svc.UpdateSettings(ctx, snap.Room.Code, ownerID, SettingsPatch{BottleSize: &size}); err == nil {
		t.Fatal("预期审计失败")
	}
	actual, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil || actual.Room.Settings != snap.Room.Settings || actual.Room.Version != snap.Room.Version {
		t.Fatalf("失败未回滚: %+v %v", actual, err)
	}
}
