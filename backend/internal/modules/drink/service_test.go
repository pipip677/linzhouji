package drink

import (
	"context"
	"errors"
	"testing"

	"github.com/pipip677/shenmu-jiuju/internal/auth"
	"github.com/pipip677/shenmu-jiuju/internal/modules"
	"github.com/pipip677/shenmu-jiuju/internal/platform"
	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

type fixture struct {
	authSvc  *auth.Service
	roomSvc  *platform.Service
	drinkSvc *Service
	owner    auth.User
	member   auth.User
	room     platform.Room
}

// stubWx drink 测试本地的微信桩，实现 auth.WxClient。
type stubWx struct{}

func (stubWx) Code2Session(context.Context, string) (auth.WxSession, error) {
	return auth.WxSession{OpenID: "drink-test-openid"}, nil
}

func setupFixture(t *testing.T, settings platform.RoomSettings) *fixture {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	platformStore := platform.NewStore(db)
	mods := []modules.Module{New(db, platformStore)}
	if err := storage.Migrate(ctx, db, mods); err != nil {
		t.Fatal(err)
	}

	authSvc := auth.NewService(auth.NewStore(db), &stubWx{}, "secret", 0, true)
	roomSvc := platform.NewService(platformStore, 50)
	drinkSvc := NewService(db, NewStore(db), platformStore)

	owner, err := authSvc.DevLogin(ctx, "房主")
	if err != nil {
		t.Fatal(err)
	}
	member, err := authSvc.DevLogin(ctx, "酒友")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := roomSvc.CreateRoom(ctx, owner.User.ID, platform.CreateRoomParams{
		Settings: settings,
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := roomSvc.Join(ctx, snap.Room.Code, member.User.ID); err != nil {
		t.Fatal(err)
	}
	return &fixture{
		authSvc: authSvc, roomSvc: roomSvc, drinkSvc: drinkSvc,
		owner: owner.User, member: member.User, room: snap.Room,
	}
}

func TestCreateRecordAndBottleDisplay(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: true})

	// 房主给成员记 +23。
	rec, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: 23, Remark: "开场",
	})
	if err != nil {
		t.Fatal(err)
	}
	if rec.Delta != 23 || rec.TargetNickname != "酒友" || rec.OperatorName != "房主" {
		t.Fatalf("流水字段异常: %+v", rec)
	}

	board, err := f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.member.ID)
	if err != nil {
		t.Fatal(err)
	}
	var ms MemberScore
	for _, m := range board.Members {
		if m.UserID == f.member.ID {
			ms = m
		}
	}
	if ms.Balance != 23 {
		t.Fatalf("余额应为 23，实际 %d", ms.Balance)
	}
	if ms.Display.Bottles != 1 || ms.Display.Units != 3 {
		t.Fatalf("23 个应显示 1 瓶 3 个，实际 %+v", ms.Display)
	}
}

func TestMemberCannotScore(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	_, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.member.ID, CreateRecordInput{
		TargetUserID: f.owner.ID, Delta: 1,
	})
	if !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("普通成员记分应被拒，实际 %v", err)
	}
}

func TestScoreNonMemberRejected(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	outsider, err := f.authSvc.DevLogin(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	_, err = f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: outsider.User.ID, Delta: 1,
	})
	if !errors.Is(err, platform.ErrNotMember) {
		t.Fatalf("给非成员记分应被拒，实际 %v", err)
	}
}

func TestInvalidDelta(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	for _, delta := range []int32{0, 101, -200} {
		_, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
			TargetUserID: f.member.ID, Delta: delta,
		})
		if !errors.Is(err, ErrInvalidDelta) {
			t.Fatalf("delta=%d 应报 ErrInvalidDelta，实际 %v", delta, err)
		}
	}
}

func TestDebtNotAllowed(t *testing.T) {
	ctx := context.Background()
	// 关闭欠账，初始余额 0，记 -1 应被拒。
	f := setupFixture(t, platform.RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: false})
	_, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: -1,
	})
	if !errors.Is(err, ErrDebtNotAllowed) {
		t.Fatalf("关闭欠账后打成负数应被拒，实际 %v", err)
	}

	// 先 +5 再 -3（余额仍非负）应允许。
	if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: 5,
	}); err != nil {
		t.Fatal(err)
	}
	if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: -3,
	}); err != nil {
		t.Fatalf("余额非负的冲减应允许，实际 %v", err)
	}
}

func TestDebtAllowedProducesDebtCard(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: true})

	// 成员先 +10，再 -33 → 余额 -23（欠 1 瓶 3 个）。
	for _, d := range []int32{10, -33} {
		if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
			TargetUserID: f.member.ID, Delta: d,
		}); err != nil {
			t.Fatal(err)
		}
	}
	board, err := f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.member.ID)
	if err != nil {
		t.Fatal(err)
	}
	var debtCard *RankCard
	for i := range board.RankCards {
		if board.RankCards[i].Kind == RankDebtMost {
			debtCard = &board.RankCards[i]
		}
	}
	if debtCard == nil {
		t.Fatal("负余额应产生欠得最多卡片")
	}
	if debtCard.ValueText != "欠 1 瓶 3 个" {
		t.Fatalf("欠账文案错误: %s", debtCard.ValueText)
	}
}

func TestRevokeExcludesFromStats(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())

	rec, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: 10,
	})
	if err != nil {
		t.Fatal(err)
	}
	// 撤销。
	if err := f.drinkSvc.RevokeRecord(ctx, f.room.Code, f.owner.ID, rec.ID); err != nil {
		t.Fatal(err)
	}
	board, _ := f.drinkSvc.ScoreBoard(ctx, f.room.Code, f.member.ID)
	for _, m := range board.Members {
		if m.UserID == f.member.ID && (m.Balance != 0 || m.DrunkTotal != 0) {
			t.Fatalf("撤销后统计应归零，实际 balance=%d drunk=%d", m.Balance, m.DrunkTotal)
		}
	}
	// 重复撤销报错。
	if err := f.drinkSvc.RevokeRecord(ctx, f.room.Code, f.owner.ID, rec.ID); !errors.Is(err, ErrRecordRevoked) {
		t.Fatalf("重复撤销应报 ErrRecordRevoked，实际 %v", err)
	}
}

func TestRevokeRequiresPermission(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	rec, _ := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
		TargetUserID: f.member.ID, Delta: 5,
	})
	if err := f.drinkSvc.RevokeRecord(ctx, f.room.Code, f.member.ID, rec.ID); !errors.Is(err, platform.ErrForbidden) {
		t.Fatalf("成员撤销应被拒，实际 %v", err)
	}
}

func TestRecordsPagination(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	for i := 0; i < 3; i++ {
		if _, err := f.drinkSvc.CreateRecord(ctx, f.room.Code, f.owner.ID, CreateRecordInput{
			TargetUserID: f.member.ID, Delta: 1,
		}); err != nil {
			t.Fatal(err)
		}
	}
	page1, cursor, err := f.drinkSvc.RecordsPage(ctx, f.room.Code, f.member.ID, 0, 2)
	if err != nil {
		t.Fatal(err)
	}
	if len(page1) != 2 || cursor == 0 {
		t.Fatalf("第一页应 2 条且有游标，实际 %d cursor=%d", len(page1), cursor)
	}
	page2, next, err := f.drinkSvc.RecordsPage(ctx, f.room.Code, f.member.ID, cursor, 2)
	if err != nil || len(page2) != 1 || next != 0 {
		t.Fatalf("第二页分页异常: %d 条 next=%d err=%v", len(page2), next, err)
	}
	if page1[1].ID == page2[0].ID {
		t.Fatal("两页出现重复流水")
	}
}

func TestOutsiderCannotReadBoard(t *testing.T) {
	ctx := context.Background()
	f := setupFixture(t, platform.DefaultSettings())
	outsider, err := f.authSvc.DevLogin(ctx, "外人")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.drinkSvc.ScoreBoard(ctx, f.room.Code, outsider.User.ID); !errors.Is(err, platform.ErrNotMember) {
		t.Fatalf("外人看记分板应被拒，实际 %v", err)
	}
}
