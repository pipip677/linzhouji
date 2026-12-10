package platform

import (
	"context"
	"errors"
	"testing"

	"github.com/pipip677/shenmu-jiuju/internal/auth"
	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

func setup(t *testing.T, maxMembers int) (*Service, *auth.Store, int64, int64) {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := storage.Migrate(ctx, db, nil); err != nil {
		t.Fatal(err)
	}
	authStore := auth.NewStore(db)
	owner, err := authStore.CreateTemp(ctx, "房主")
	if err != nil {
		t.Fatal(err)
	}
	member, err := authStore.CreateTemp(ctx, "成员")
	if err != nil {
		t.Fatal(err)
	}
	return NewService(NewStore(db), maxMembers), authStore, owner.ID, member.ID
}

func TestCreateRoomDefaults(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)

	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if err != nil {
		t.Fatal(err)
	}
	if !ValidRoomCode(snap.Room.Code) {
		t.Fatalf("房号非法: %s", snap.Room.Code)
	}
	if snap.Room.Settings.BottleSize != 20 || !snap.Room.Settings.AllowDebt {
		t.Fatalf("默认设置错误: %+v", snap.Room.Settings)
	}
	if len(snap.Members) != 1 || snap.Members[0].Role != RoleOwner || snap.Members[0].UserID != ownerID {
		t.Fatalf("开房后应只有房主: %+v", snap.Members)
	}
}

func TestJoinIdempotent(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	code := snap.Room.Code

	first, err := svc.Join(ctx, code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	if len(first.Members) != 2 {
		t.Fatalf("进房后应有 2 名成员，实际 %d", len(first.Members))
	}
	// 重复进房：成员数不变、不报错。
	again, err := svc.Join(ctx, code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Members) != 2 {
		t.Fatalf("重复进房不应新增成员，实际 %d", len(again.Members))
	}
	// 房主再进也幂等。
	if _, err := svc.Join(ctx, code, ownerID); err != nil {
		t.Fatal(err)
	}
}

func TestSnapshotRejectsOutsider(t *testing.T) {
	ctx := context.Background()
	svc, authStore, ownerID, _ := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})

	outsider, err := authStore.CreateTemp(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.SnapshotOf(ctx, snap.Room.Code, outsider.ID); !errors.Is(err, ErrNotMember) {
		t.Fatalf("非成员看快照应被拒，实际 %v", err)
	}
}

func TestJoinClosedOrMissingRoom(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})

	if err := svc.Leave(ctx, snap.Room.Code, ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, snap.Room.Code, memberID); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("关房后进房应报 ErrRoomNotFound，实际 %v", err)
	}
	if _, err := svc.Join(ctx, "ZZZZZZ", memberID); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("不存在房号应报 ErrRoomNotFound，实际 %v", err)
	}
}

func TestOwnerLeaveClosesRoom(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	_, _ = svc.Join(ctx, snap.Room.Code, memberID)

	// 普通成员退房不关房。
	if err := svc.Leave(ctx, snap.Room.Code, memberID); err != nil {
		t.Fatal(err)
	}
	again, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil {
		t.Fatalf("成员退房后房间应仍在: %v", err)
	}
	if len(again.Members) != 1 {
		t.Fatalf("成员退房后应剩房主 1 人，实际 %d", len(again.Members))
	}

	// 房主退房 → 关房：成员仍可看档案，但 Join 必须拒绝。
	if err := svc.Leave(ctx, snap.Room.Code, ownerID); err != nil {
		t.Fatal(err)
	}
	archived, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil {
		t.Fatalf("关房后成员应能查看档案，实际 %v", err)
	}
	if archived.Room.Status != RoomClosed {
		t.Fatalf("档案状态应为 closed，实际 %s", archived.Room.Status)
	}
	// 新人不能再进已关房房间。
	if _, err := svc.Join(ctx, snap.Room.Code, memberID); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("关房后 Join 应报 ErrRoomNotFound，实际 %v", err)
	}
}

func TestRoomFull(t *testing.T) {
	ctx := context.Background()
	svc, authStore, ownerID, _ := setup(t, 2)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})

	first, err := authStore.CreateTemp(ctx, "甲")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := svc.Join(ctx, snap.Room.Code, first.ID); err != nil {
		t.Fatal(err)
	}
	second, err := authStore.CreateTemp(ctx, "乙")
	if err != nil {
		t.Fatal(err)
	}
	// 上限 2：房主 + 甲已满，乙进房应被拒。
	if _, err := svc.Join(ctx, snap.Room.Code, second.ID); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("超过人数上限应报 ErrRoomFull，实际 %v", err)
	}
}

// seqReader 无限循环输出字节：前 RoomCodeLength 个为 0（房号 AAAAAA），
// 之后为 1，用于确定性地制造一次房号冲突后换号成功。
type seqReader struct{ n int }

func (r *seqReader) Read(p []byte) (int, error) {
	for i := range p {
		if r.n < RoomCodeLength {
			p[i] = 0
		} else {
			p[i] = 1
		}
		r.n++
	}
	return len(p), nil
}

func TestCreateRoomRetriesOnCodeConflict(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	svc.withRand(&seqReader{})

	// 第一次开房占用 AAAAAA。
	first, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if err != nil {
		t.Fatal(err)
	}
	if first.Room.Code != "AAAAAA" {
		t.Fatalf("首个房号应为 AAAAAA，实际 %s", first.Room.Code)
	}
	// 第二次先撞 AAAAAA，重试取下一序列房号成功。
	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if err != nil {
		t.Fatalf("撞号应重试成功，实际 %v", err)
	}
	if snap.Room.Code == "AAAAAA" || !ValidRoomCode(snap.Room.Code) {
		t.Fatalf("重试房号应换新且合法，实际 %s", snap.Room.Code)
	}
}

func TestLeaveWithoutMembership(t *testing.T) {
	ctx := context.Background()
	svc, authStore, ownerID, _ := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	outsider, _ := authStore.CreateTemp(ctx, "外人")
	if err := svc.Leave(ctx, snap.Room.Code, outsider.ID); !errors.Is(err, ErrNotMember) {
		t.Fatalf("非成员退房应报 ErrNotMember，实际 %v", err)
	}
}
