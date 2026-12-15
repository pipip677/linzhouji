package drink

import (
	"context"
	"errors"
	"testing"

	"github.com/pipip677/linzhouji/internal/platform"
)

// TestService_SettingsPreserveLedger 测试目的：换算率改变后旧划瓶数值不变，新划瓶使用新值
// 基本验证逻辑：先划 20 再改为 30，余额保持并按新设置扣减；关闭欠酒后拒绝透支
func TestService_SettingsPreserveLedger(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Delta: 60}); err != nil {
		t.Fatal(err)
	}
	first, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Kind: RecordBottle})
	if err != nil {
		t.Fatal(err)
	}
	size := int32(30)
	debt := false
	if _, err := f.roomSvc.UpdateSettings(ctx, f.room.Code, f.owner.ID, platform.SettingsPatch{BottleSize: &size, AllowDebt: &debt}); err != nil {
		t.Fatal(err)
	}
	// 设置保存后余额仍为 40，只改变瓶/个显示
	board, err := f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.owner.ID)
	if err != nil || board.Members[1].Balance != 40 || board.Members[1].Display.Bottles != 1 || board.Members[1].Display.Units != 10 {
		t.Fatalf("设置重算了余额: %+v %v", board, err)
	}
	second, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Kind: RecordBottle})
	if err != nil || second.Delta != -30 {
		t.Fatalf("新划瓶未用 30: %+v %v", second, err)
	}
	// 旧流水仍是 -20，下一次余额不足一瓶应拒绝
	records, _, err := f.drinkSvc.RecordsPage(ctx, f.room.Code, f.owner.ID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	for _, record := range records {
		if record.ID == first.ID && record.Delta != -20 {
			t.Fatalf("旧划瓶变化: %+v", record)
		}
	}
	if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Kind: RecordBottle}); !errors.Is(err, ErrDebtNotAllowed) {
		t.Fatalf("新欠酒规则未生效: %v", err)
	}
}
