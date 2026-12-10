package platform

import (
	"context"
	"errors"
	"testing"
)

func TestCreateRoomWithLocation(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	loc := Location{Name: "人民路烧烤店", Address: "神木市人民路 1 号", Latitude: 38.84, Longitude: 110.50}

	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{
		Settings: RoomSettings{},
		Location: loc,
	})
	if err != nil {
		t.Fatal(err)
	}
	if snap.Room.Location != loc {
		t.Fatalf("地点未持久化: %+v", snap.Room.Location)
	}

	// 重新查快照，确认落库后读回一致。
	again, err := svc.SnapshotOf(ctx, snap.Room.Code, ownerID)
	if err != nil {
		t.Fatal(err)
	}
	if again.Room.Location.Name != loc.Name {
		t.Fatalf("读回地点不一致: %+v", again.Room.Location)
	}
}

func TestUpdateLocationPermission(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	_, _ = svc.Join(ctx, snap.Room.Code, memberID)

	loc := Location{Name: "二场·KTV"}
	// 普通成员无权改地点。
	if _, err := svc.UpdateLocation(ctx, snap.Room.Code, memberID, loc); !errors.Is(err, ErrForbidden) {
		t.Fatalf("成员改地点应被拒，实际 %v", err)
	}
	// 房主可改。
	updated, err := svc.UpdateLocation(ctx, snap.Room.Code, ownerID, loc)
	if err != nil {
		t.Fatal(err)
	}
	if updated.Room.Location.Name != "二场·KTV" {
		t.Fatalf("地点更新失败: %+v", updated.Room.Location)
	}
	// 非法地点（无名）拒绝。
	if _, err := svc.UpdateLocation(ctx, snap.Room.Code, ownerID, Location{}); err == nil {
		t.Fatal("空地点名应拒绝")
	}
}

func TestSnapshotAvailableAfterClose(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	_, _ = svc.Join(ctx, snap.Room.Code, memberID)

	if err := svc.Leave(ctx, snap.Room.Code, ownerID); err != nil {
		t.Fatal(err)
	}
	// 关房后成员仍能查看档案。
	archived, err := svc.SnapshotOf(ctx, snap.Room.Code, memberID)
	if err != nil {
		t.Fatalf("关房后成员应能查看档案，实际 %v", err)
	}
	if archived.Room.Status != RoomClosed || archived.Room.ClosedAt == 0 {
		t.Fatalf("档案状态异常: %+v", archived.Room)
	}
	// 外人仍被拒绝。
	if _, err := svc.ShareInfo(ctx, snap.Room.Code, 999999); !errors.Is(err, ErrNotMember) {
		t.Fatalf("外人看分享信息应拒绝，实际 %v", err)
	}
}

func TestListMyRoomsHistory(t *testing.T) {
	ctx := context.Background()
	svc, authStore, ownerID, memberID := setup(t, 50)

	// 成员参与两个房间，第一个随后关房。
	first, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{
		Settings: RoomSettings{},
		Location: Location{Name: "第一场"},
	})
	_, _ = svc.Join(ctx, first.Room.Code, memberID)
	second, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{
		Settings: RoomSettings{},
		Location: Location{Name: "第二场"},
	})
	_, _ = svc.Join(ctx, second.Room.Code, memberID)
	if err := svc.Leave(ctx, first.Room.Code, ownerID); err != nil {
		t.Fatal(err)
	}

	// 成员视角：全部历史，倒序，两条。
	rooms, next, err := svc.ListMyRooms(ctx, memberID, "", 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(rooms) != 2 || rooms[0].Code != second.Room.Code {
		t.Fatalf("历史顺序/数量异常: %+v", rooms)
	}
	if rooms[1].Location.Name != "第一场" || rooms[1].Status != RoomClosed {
		t.Fatalf("关房档案字段异常: %+v", rooms[1])
	}
	if next != 0 {
		t.Fatal("不足一页不应有游标")
	}

	// 状态过滤：只看已关房。
	closed, _, err := svc.ListMyRooms(ctx, memberID, RoomClosed, 0, 20)
	if err != nil || len(closed) != 1 || closed[0].Code != first.Room.Code {
		t.Fatalf("关房过滤异常: %v %+v", err, closed)
	}

	// 外人没有任何历史。
	outsider, _ := authStore.CreateTemp(ctx, "外人")
	rooms, _, _ = svc.ListMyRooms(ctx, outsider.ID, "", 0, 20)
	if len(rooms) != 0 {
		t.Fatalf("外人历史应为空，实际 %d 条", len(rooms))
	}
}

func TestListMyRoomsPagination(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	// 成员连续进 3 个房间。
	for i := 0; i < 3; i++ {
		snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
		_, _ = svc.Join(ctx, snap.Room.Code, memberID)
	}
	// 每页 2 条：第一页有游标，第二页 1 条且无游标。
	page1, cursor, err := svc.ListMyRooms(ctx, memberID, "", 0, 2)
	if err != nil || len(page1) != 2 || cursor == 0 {
		t.Fatalf("第一页分页异常: %d 条 cursor=%d err=%v", len(page1), cursor, err)
	}
	page2, next, err := svc.ListMyRooms(ctx, memberID, "", cursor, 2)
	if err != nil || len(page2) != 1 || next != 0 {
		t.Fatalf("第二页分页异常: %+v cursor=%d", page2, next)
	}
	// 两页不重叠。
	if page1[1].Code == page2[0].Code {
		t.Fatal("分页出现重复房间")
	}
}

func TestListMyRoomsBadStatus(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	if _, _, err := svc.ListMyRooms(ctx, ownerID, "weird", 0, 20); err == nil {
		t.Fatal("非法状态过滤应报错")
	}
}

func TestShareInfo(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{
		Settings: RoomSettings{Title: ""},
		Location: Location{Name: "夜市啤酒摊"},
	})
	_, _ = svc.Join(ctx, snap.Room.Code, memberID)

	info, err := svc.ShareInfo(ctx, snap.Room.Code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	if info.Code != snap.Room.Code || info.MemberCount != 2 {
		t.Fatalf("分享信息异常: %+v", info)
	}
	if info.Scene != "room="+snap.Room.Code || info.PagePath == "" {
		t.Fatalf("转发 path/scene 异常: %+v", info)
	}
	if info.Location.Name != "夜市啤酒摊" {
		t.Fatalf("分享信息缺地点: %+v", info)
	}
}
