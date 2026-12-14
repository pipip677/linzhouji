package drink

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/platform"
	"github.com/pipip677/linzhouji/internal/storage"
)

// TestService_GuestScoresPersist 测试目的：独自开局、手动成员记分和关房档案均可持久回看
// 基本验证逻辑：在真实 SQLite 文件记分，重开连接后核对余额、排名、流水与只读权限
func TestService_GuestScoresPersist(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "drink.db")
	db, err := storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	rooms := platform.NewStore(db)
	err = storage.Migrate(ctx, db, []modules.Module{New(db, rooms)})
	if err != nil {
		t.Fatal(err)
	}
	users := auth.NewStore(db)
	owner, err := users.CreateTemp(ctx, "房主")
	if err != nil {
		t.Fatal(err)
	}
	roomSvc := platform.NewService(rooms, 50)
	drinkSvc := NewService(db, NewStore(db), rooms)
	snap, err := roomSvc.CreateRoom(ctx, owner.ID, platform.CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	// 只有房主也可记分，然后添加无需登录的手动成员
	_, err = drinkSvc.CreateRecord(ctx, snap.Room.Code, owner.ID, CreateRecordInput{TargetUserID: owner.ID, Delta: 2})
	if err != nil {
		t.Fatal(err)
	}
	guest, err := roomSvc.AddGuest(ctx, snap.Room.Code, owner.ID, "老张")
	if err != nil {
		t.Fatal(err)
	}
	_, err = drinkSvc.CreateRecord(ctx, snap.Room.Code, owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Delta: 23, Remark: "开场"})
	if err != nil {
		t.Fatal(err)
	}
	_, err = drinkSvc.CreateRecord(ctx, snap.Room.Code, owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Delta: -3})
	if err != nil {
		t.Fatal(err)
	}
	// 关闭酒局后重启连接，模拟重新进入与服务重启
	err = roomSvc.Leave(ctx, snap.Room.Code, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	err = db.Close()
	if err != nil {
		t.Fatal(err)
	}
	db, err = storage.Open(ctx, path)
	if err != nil {
		t.Fatal(err)
	}
	rooms = platform.NewStore(db)
	err = storage.Migrate(ctx, db, []modules.Module{New(db, rooms)})
	if err != nil {
		t.Fatal(err)
	}
	roomSvc = platform.NewService(rooms, 50)
	drinkSvc = NewService(db, NewStore(db), rooms)
	board, err := drinkSvc.ScoreBoard(ctx, snap.Room.Code, owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(board.Members) != 2 || board.Members[0].Balance != 2 || board.Members[1].Balance != 20 || board.Members[1].DrunkTotal != 23 || !board.Members[1].IsGuest {
		t.Fatalf("重启后成员酒账错误: %+v", board)
	}
	if board.Members[1].Display.Bottles != 1 || board.Members[1].Display.Units != 0 {
		t.Fatalf("瓶个换算错误: %+v", board.Members[1])
	}
	records, _, err := drinkSvc.RecordsPage(ctx, snap.Room.Code, owner.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 3 || records[1].TargetNickname != "老张" || records[1].Remark != "开场" {
		t.Fatalf("档案流水错误: %+v", records)
	}
	// 归档只能查看，不能添加成员、加分或撤销
	_, err = roomSvc.AddGuest(ctx, snap.Room.Code, owner.ID, "老李")
	if !errors.Is(err, platform.ErrRoomNotFound) {
		t.Fatalf("归档后不能添加: %v", err)
	}
	_, err = drinkSvc.CreateRecord(ctx, snap.Room.Code, owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Delta: 1})
	if !errors.Is(err, platform.ErrRoomNotFound) {
		t.Fatalf("归档后不能记分: %v", err)
	}
	err = drinkSvc.RevokeRecord(ctx, snap.Room.Code, owner.ID, records[0].ID)
	if !errors.Is(err, platform.ErrRoomNotFound) {
		t.Fatalf("归档后不能撤销: %v", err)
	}
	_, err = drinkSvc.ScoreBoard(ctx, snap.Room.Code, 99999)
	if !errors.Is(err, platform.ErrNotMember) {
		t.Fatalf("外人不能查看档案: %v", err)
	}
}
