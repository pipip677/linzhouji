package drink

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"testing"

	"github.com/pipip677/linzhouji/internal/platform"
)

// TestService_PreviousSession 测试目的：续局显示上次同桌欠酒，同时新账从零开始
// 基本验证逻辑：结束包含负数和划瓶的旧局，续局后读取提醒、旧账与新账，验证身份隔离
func TestService_PreviousSession(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	guest, err := f.roomSvc.AddGuest(ctx, f.room.Code, f.owner.ID, "老张")
	if err != nil {
		t.Fatal(err)
	}
	// 旧局记 15 再划 20，最终欠 5
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Delta: 15})
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Kind: RecordBottle})
	if err != nil {
		t.Fatal(err)
	}
	err = f.roomSvc.Close(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	latest, err := f.drinkSvc.PreviousSession(ctx, "", f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if latest.Session == nil || latest.Session.RoomCode != f.room.Code || !latest.Session.CanRestart {
		t.Fatalf("上次酒局提醒错误: %+v", latest)
	}
	next, err := f.roomSvc.NextRoom(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	reminder, err := f.drinkSvc.PreviousSession(ctx, next.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reminder.Session == nil || len(reminder.Session.Members) != 3 || reminder.Session.Members[2].Balance != -5 {
		t.Fatalf("欠酒提醒错误: %+v", reminder.Session)
	}
	// 新局不自动带入旧欠账，旧局完整账单仍可查看
	board, err := f.drinkSvc.ScoreBoard(ctx, next.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, member := range board.Members {
		if member.Balance != 0 || member.DrunkTotal != 0 {
			t.Fatalf("旧账不得带入: %+v", member)
		}
	}
	records, _, err := f.drinkSvc.RecordsPage(ctx, f.room.Code, f.owner.ID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 2 || records[0].Kind != RecordBottle {
		t.Fatalf("旧账单丢失: %+v", records)
	}
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: guest.UserID, Delta: 1})
	if !errors.Is(err, platform.ErrRoomNotFound) {
		t.Fatalf("结束后不应可记分: %v", err)
	}
	// 新加入的外人不能读取自己未参加的旧酒局，老成员未进新局也不能读取新局
	outsider, err := f.authSvc.DevLogin(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.roomSvc.Join(ctx, next.Room.Code, outsider.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	hidden, err := f.drinkSvc.PreviousSession(ctx, next.Room.Code, outsider.User.ID)
	if err != nil {
		t.Fatal(err)
	}
	if hidden.Session != nil {
		t.Fatal("不应向新成员泄露他人历史")
	}
	_, err = f.drinkSvc.PreviousSession(ctx, next.Room.Code, f.member.ID)
	if !errors.Is(err, platform.ErrNotMember) {
		t.Fatalf("非新局成员不应访问: %v", err)
	}
	_, err = f.roomSvc.Join(ctx, next.Room.Code, f.member.ID)
	if err != nil {
		t.Fatal(err)
	}
	joined, err := f.drinkSvc.PreviousSession(ctx, next.Room.Code, f.member.ID)
	if err != nil {
		t.Fatal(err)
	}
	if joined.Session == nil || joined.Session.CanRestart {
		t.Fatal("老成员入局后应能看到本人历史，但无管理权限")
	}
}

// TestService_NoPreviousOrSameName 测试目的：首次开局无提醒，同名新成员不能误认旧欠账
// 基本验证逻辑：新房间与旧局同名成员使用不同 ID，查询提醒与新分数
func TestService_NoPreviousOrSameName(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	empty, err := f.drinkSvc.PreviousSession(ctx, "", f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if empty.Session != nil {
		t.Fatal("没有已结束历史时应无提醒")
	}
	old, err := f.roomSvc.AddGuest(ctx, f.room.Code, f.owner.ID, "同名")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: old.UserID, Delta: -5})
	if err != nil {
		t.Fatal(err)
	}
	err = f.roomSvc.Close(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := f.roomSvc.CreateRoom(ctx, f.owner.ID, platform.CreateRoomParams{PreviousRoomCode: f.room.Code, Settings: platform.RoomSettings{InitialScore: 99}})
	if err != nil {
		t.Fatal(err)
	}
	newer, err := f.roomSvc.AddGuest(ctx, fresh.Room.Code, f.owner.ID, "同名")
	if err != nil {
		t.Fatal(err)
	}
	if newer.UserID == old.UserID {
		t.Fatal("不能按名字自动合并成员")
	}
	board, err := f.drinkSvc.ScoreBoard(ctx, fresh.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if fresh.Room.Settings.InitialScore != 0 || board.Members[1].Balance != 0 {
		t.Fatal("关联旧局的新账必须为零")
	}
}

// TestServer_PreviousSession 测试目的：上次酒局接口受登录和房间成员权限保护
// 基本验证逻辑：没有历史返回 null，越权查询被拒绝
func TestServer_PreviousSession(t *testing.T) {
	env := newHTTPFixture(t)
	// 当前房间是进行中，没有已结束历史
	response := req(t, env, http.MethodGet, "/v1/me/drink/previous", env.ownerToken, "")
	if response.Code != http.StatusOK {
		t.Fatalf("本人上次历史查询失败: %d %s", response.Code, response.Body.String())
	}
	response = req(t, env, http.MethodGet, "/v1/rooms/"+env.code+"/drink/previous", env.ownerToken, "")
	if response.Code != http.StatusOK {
		t.Fatalf("查询失败: %d", response.Code)
	}
	var result PreviousSessionResponse
	err := json.Unmarshal(response.Body.Bytes(), &result)
	if err != nil {
		t.Fatal(err)
	}
	if result.Session != nil {
		t.Fatal("进行中不能作为上次历史")
	}
	response = req(t, env, http.MethodGet, "/v1/rooms/"+env.code+"/drink/previous", "", "")
	if response.Code != http.StatusUnauthorized {
		t.Fatalf("未登录应拒绝: %d", response.Code)
	}
}

// TestService_PreviousSourceOrder 测试目的：明确关联的上一局优先，创建后才结束的旧局不冒充上一局
// 基本验证逻辑：构造多场先后结束的酒局，校验来源选择与时间边界
func TestService_PreviousSourceOrder(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	err := f.roomSvc.Close(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	another, err := f.roomSvc.CreateRoom(ctx, f.owner.ID, platform.CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	err = f.roomSvc.Close(ctx, another.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	linked, err := f.roomSvc.NextRoom(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 即使本人又参与其他局，也优先展示明确关联来源
	reminder, err := f.drinkSvc.PreviousSession(ctx, linked.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reminder.Session == nil || reminder.Session.RoomCode != f.room.Code {
		t.Fatalf("未优先关联上一局: %+v", reminder)
	}
	// 旧局在当前新局创建之后才结束，不能当成上次已完成账单
	_, err = f.drinkSvc.db.ExecContext(ctx, `UPDATE rooms SET closed_at=created_at+1000 WHERE code IN (?,?)`, f.room.Code, another.Room.Code)
	if err != nil {
		t.Fatal(err)
	}
	fresh, err := f.roomSvc.CreateRoom(ctx, f.owner.ID, platform.CreateRoomParams{})
	if err != nil {
		t.Fatal(err)
	}
	reminder, err = f.drinkSvc.PreviousSession(ctx, fresh.Room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if reminder.Session != nil {
		t.Fatalf("未来才结束的局不属于上次账单: %+v", reminder.Session)
	}
}
