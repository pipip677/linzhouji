package storage

import (
	"context"
	"testing"
)

// TestMigrate_GuestUpgrade 测试目的：旧库升级保留已有用户和成员，迁移可以重复启动
// 基本验证逻辑：建立旧版本库，插入成员，再执行当前迁移并检查默认来源标识
func TestMigrate_GuestUpgrade(t *testing.T) {
	ctx := context.Background()
	db, err := Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	// 仅应用发布过的旧迁移，模拟升级前数据库
	for _, name := range []string{"0001_platform.sql", "0002_room_location.sql"} {
		content, err := migrationFS.ReadFile("migrations/" + name)
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.ExecContext(ctx, string(content))
		if err != nil {
			t.Fatal(err)
		}
		_, err = db.ExecContext(ctx, `INSERT INTO schema_migrations(version, applied_at) VALUES(?, 1)`, "platform/"+name)
		if err != nil {
			t.Fatal(err)
		}
	}
	_, err = db.ExecContext(ctx, `INSERT INTO users(id, nickname, created_at) VALUES(1, '房主', 1);
		INSERT INTO rooms(id, code, owner_user_id, settings_json, created_at) VALUES(1, 'ABC234', 1, '{}', 1);
		INSERT INTO room_members(room_id, user_id, role, joined_at) VALUES(1, 1, 'owner', 1);`)
	if err != nil {
		t.Fatal(err)
	}
	// 升级与再次启动均应成功，已有成员不能被误标记为手动添加
	for i := 0; i < 2; i++ {
		err = Migrate(ctx, db, nil)
		if err != nil {
			t.Fatal(err)
		}
	}
	var name string
	var guest bool
	err = db.QueryRowContext(ctx, `SELECT u.nickname, m.is_guest FROM room_members m JOIN users u ON u.id = m.user_id`).Scan(&name, &guest)
	if err != nil {
		t.Fatal(err)
	}
	var previousID int64
	err = db.QueryRowContext(ctx, `SELECT COALESCE(previous_room_id,0) FROM rooms WHERE id=1`).Scan(&previousID)
	if err != nil {
		t.Fatal(err)
	}
	if previousID != 0 {
		t.Fatal("旧库升级不应自动关联历史酒局")
	}
	if name != "房主" || guest {
		t.Fatalf("旧成员升级错误: name=%s guest=%v", name, guest)
	}
}
