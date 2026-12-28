package drink

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"testing"

	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/platform"
	"github.com/pipip677/linzhouji/internal/storage"
)

// TestService_Bottle 测试目的：划瓶扣除房间换算率并保留原账目
// 基本验证逻辑：累计 24 后划瓶成 4，再记 3 成 7，撤销划瓶恢复累计
func TestService_Bottle(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	// 普通记账按原有方式逐笔累加
	for i := 0; i < 3; i++ {
		_, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Delta: 8})
		if err != nil {
			t.Fatal(err)
		}
	}
	bottle, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Kind: RecordBottle})
	if err != nil {
		t.Fatal(err)
	}
	if bottle.Delta != -20 || bottle.Kind != RecordBottle {
		t.Fatalf("划瓶记录错误: %+v", bottle)
	}
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{TargetUserID: f.member.ID, Delta: 3})
	if err != nil {
		t.Fatal(err)
	}
	board, err := f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if board.Members[1].Balance != 7 || board.Members[1].DrunkTotal != 27 || board.Members[1].ClearedBottles != 1 {
		t.Fatalf("划瓶后的累计错误: %+v", board.Members[1])
	}
	topCard, totalCard := RankCard{}, RankCard{}
	for _, card := range board.RankCards {
		switch card.Kind {
		case RankTopBalance:
			topCard = card
		case RankTotalBottles:
			totalCard = card
		}
	}
	if topCard.UserID != f.member.ID || topCard.ValueText != "1 瓶" {
		t.Fatalf("酒王应按手动划掉的 1 瓶计算: %+v", topCard)
	}
	if totalCard.ValueText != "共 1 瓶" {
		t.Fatalf("本轮进度应按手动划瓶计算: %+v", totalCard)
	}
	// 撤销不删除原记录，酒账和统计恢复，日志保留类型
	err = f.drinkSvc.RevokeRecord(ctx, f.room.Code, f.owner.ID, bottle.ID)
	if err != nil {
		t.Fatal(err)
	}
	board, err = f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.owner.ID)
	if err != nil {
		t.Fatal(err)
	}
	if board.Members[1].Balance != 27 || board.Members[1].ClearedBottles != 0 {
		t.Fatalf("撤销后余额或划瓶数错误: %+v", board.Members[1])
	}
	for _, card := range board.RankCards {
		if card.Kind == RankTopBalance || card.Kind == RankTotalBottles {
			t.Fatalf("撤销唯一划瓶后不应再保留酒王或进度卡片: %+v", card)
		}
	}
	records, _, err := f.drinkSvc.RecordsPage(ctx, f.room.Code, f.owner.ID, 0, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 5 || records[1].Kind != RecordBottle || !records[1].Revoked {
		t.Fatalf("原账目应保留: %+v", records)
	}
}

// TestService_BottleRules 测试目的：划瓶遵守权限、欠账和房间设置
// 基本验证逻辑：覆盖管理员/成员、非成员目标、归档、初始余额和大换算率
func TestService_BottleRules(t *testing.T) {
	cases := []struct {
		name          string
		size, initial int32
		debt          bool
		actor, target string
		closed        bool
		kind          string
		delta         int32
		want          error
	}{
		{name: "正常划瓶", size: 20, debt: true},
		{name: "大换算率", size: 200, debt: true},
		{name: "最大换算率", size: 1000, debt: true},
		{name: "欠账关闭", size: 20, want: ErrDebtNotAllowed},
		{name: "初始分足够", size: 20, initial: 20},
		{name: "管理员可划", size: 20, debt: true, actor: "admin"},
		{name: "普通成员拒绝", size: 20, debt: true, actor: "member", want: platform.ErrForbidden},
		{name: "外人成员拒绝", size: 20, debt: true, target: "outsider", want: platform.ErrNotMember},
		{name: "归档拒绝", size: 20, debt: true, closed: true, want: platform.ErrRoomNotFound},
		{name: "伪造扣减值", size: 20, debt: true, delta: -1, want: ErrInvalidKind},
		{name: "未知类型", size: 20, debt: true, kind: "invalid", want: ErrInvalidKind},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			f := setupFixture(t, platform.RoomSettings{BottleSize: tc.size, InitialScore: tc.initial, AllowDebt: tc.debt})
			actorID, targetID := f.owner.ID, f.member.ID
			kind := RecordBottle
			if tc.kind != "" {
				kind = tc.kind
			}
			// 模拟各角色与归档状态，不改变生产鉴权逻辑
			if tc.actor != "" {
				actorID = f.member.ID
			}
			if tc.actor == "admin" {
				_, err := f.drinkSvc.db.ExecContext(ctx, `UPDATE room_members SET role='admin' WHERE user_id=?`, f.member.ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			if tc.target == "outsider" {
				targetID = 999999
			}
			if tc.closed {
				err := f.roomSvc.Leave(ctx, f.room.Code, f.owner.ID)
				if err != nil {
					t.Fatal(err)
				}
			}
			result, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, actorID, CreateRecordInput{TargetUserID: targetID, Kind: kind, Delta: tc.delta})
			if tc.want != nil {
				if !errors.Is(err, tc.want) {
					t.Fatalf("预期 %v，实际 %v", tc.want, err)
				}
				return
			}
			if err != nil {
				t.Fatal(err)
			}
			if result.Delta != -tc.size {
				t.Fatalf("应按设置扣 %d，实际 %d", tc.size, result.Delta)
			}
		})
	}
}

// TestServer_BottleContract 测试目的：HTTP 划瓶只接收目标与类型，返回后端计算的负数
// 基本验证逻辑：检查新增类型字段、普通记分兼容和非法参数拒绝
func TestServer_BottleContract(t *testing.T) {
	env := newHTTPFixture(t)
	path := "/v1/rooms/" + env.code + "/drink/records"
	target := strconv.FormatInt(env.memberID, 10)
	// 未传 delta，服务端按设置生成 -20
	response := req(t, env, http.MethodPost, path, env.ownerToken, `{"targetUserId":`+target+`,"kind":"bottle"}`)
	if response.Code != http.StatusCreated {
		t.Fatalf("划瓶失败: %d %s", response.Code, response.Body.String())
	}
	var result Record
	err := json.Unmarshal(response.Body.Bytes(), &result)
	if err != nil {
		t.Fatal(err)
	}
	if result.Delta != -20 || result.Kind != RecordBottle {
		t.Fatalf("响应不符合协议: %+v", result)
	}
	response = req(t, env, http.MethodPost, path, env.ownerToken, `{"targetUserId":`+target+`,"kind":"bottle","delta":-5}`)
	if response.Code != http.StatusBadRequest {
		t.Fatalf("伪造扣减应拒绝，实际 %d", response.Code)
	}
}

// TestModule_BottleMigration 测试目的：旧流水升级后默认普通记分，重复启动不重复加列
// 基本验证逻辑：先应用旧版建表并写入流水，再迁移和读回类型
func TestModule_BottleMigration(t *testing.T) {
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	err = storage.Migrate(ctx, db, nil)
	if err != nil {
		t.Fatal(err)
	}
	// 用原始 schema 模拟线上未升级的模块表
	_, err = db.ExecContext(ctx, schemaSQL)
	if err != nil {
		t.Fatal(err)
	}
	_, err = db.ExecContext(ctx, `INSERT INTO schema_migrations(version,applied_at) VALUES('module/drink/init',1);
 INSERT INTO users(id,nickname,created_at) VALUES(1,'房主',1);
 INSERT INTO rooms(id,code,owner_user_id,settings_json,created_at) VALUES(1,'ABC234',1,'{}',1);
 INSERT INTO drink_records(room_id,target_user_id,operator_user_id,delta,created_at) VALUES(1,1,1,8,1);`)
	if err != nil {
		t.Fatal(err)
	}
	// 升级两次仍只应用一次增量迁移
	for i := 0; i < 2; i++ {
		err = storage.Migrate(ctx, db, []modules.Module{New(db, platform.NewStore(db))})
		if err != nil {
			t.Fatal(err)
		}
	}
	record, err := NewStore(db).GetRecordTx(ctx, db, 1, 1)
	if err != nil {
		t.Fatal(err)
	}
	if record.kind != RecordScore || record.delta != 8 {
		t.Fatalf("旧记录语义变化: %+v", record)
	}
}
