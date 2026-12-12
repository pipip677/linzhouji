package mahjong

import (
	"context"
	"errors"
	"testing"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/storage"
)

// stubUsers 内存用户资料提供者。
type stubUsers struct {
	users map[int64]UserInfo
}

func (s *stubUsers) MahjongUser(_ context.Context, id int64) (UserInfo, error) {
	if u, ok := s.users[id]; ok {
		return u, nil
	}
	return UserInfo{}, errors.New("用户不存在")
}

type fixture struct {
	svc     *Service
	authSvc *auth.Service
	users   map[int64]auth.User
	prov    *stubUsers
}

func setup(t *testing.T) *fixture {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	authSvc := auth.NewService(auth.NewStore(db), &stubWx{}, "secret", 0, true)
	prov := &stubUsers{users: map[int64]UserInfo{}}

	mod := New(db, prov)
	if err := storage.Migrate(ctx, db, []modules.Module{mod}); err != nil {
		t.Fatal(err)
	}
	return &fixture{
		svc:     mod.svc,
		authSvc: authSvc,
		users:   map[int64]auth.User{},
		prov:    prov,
	}
}

type stubWx struct{}

func (stubWx) Code2Session(context.Context, string) (auth.WxSession, error) {
	return auth.WxSession{OpenID: "mj-openid"}, nil
}

// login 注册一个 dev 用户并同步到 mahjong 用户表。
func (f *fixture) login(t *testing.T, nickname string) UserInfo {
	t.Helper()
	u, err := f.authSvc.DevLogin(context.Background(), nickname)
	if err != nil {
		t.Fatal(err)
	}
	info := UserInfo{ID: u.User.ID, Nickname: u.User.Nickname, Avatar: ""}
	f.prov.users[info.ID] = info
	f.users[info.ID] = u.User
	return info
}

func TestCreateAndJoin(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	guest := f.login(t, "牌友")

	room, err := f.svc.CreateRoom(ctx, host, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	if len(room.Code) != CodeLength {
		t.Fatalf("房号应为 4 位，实际 %s", room.Code)
	}
	if room.Status != StatusWaiting || len(room.Players) != 1 {
		t.Fatalf("开房状态异常: %+v", room)
	}

	// 进房。
	joined, err := f.svc.Join(ctx, room.Code, guest)
	if err != nil {
		t.Fatal(err)
	}
	if len(joined.Players) != 2 {
		t.Fatalf("进房后应有 2 人，实际 %d", len(joined.Players))
	}
	// 重复进房幂等。
	again, err := f.svc.Join(ctx, room.Code, guest)
	if err != nil || len(again.Players) != 2 {
		t.Fatalf("重复进房应幂等，实际 err=%v 人数=%d", err, len(again.Players))
	}
}

// TestListMyRoomsHistory 测试目的：验证通用历史页所需的麻将房间分类数据
// 基本验证逻辑：房主和成员只看到自己参与的房间，角色与结束状态正确
func TestListMyRoomsHistory(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	guest := f.login(t, "牌友")

	first, err := f.svc.CreateRoom(ctx, host, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	second, err := f.svc.CreateRoom(ctx, host, 3, 200)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Join(ctx, first.Code, guest); err != nil {
		t.Fatal(err)
	}

	// 房主应看到两间房，最新创建的排在前面
	hostRooms, _, err := f.svc.ListMyRooms(ctx, host.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(hostRooms) != 2 || hostRooms[0].Code != second.Code {
		t.Fatalf("房主历史异常: %+v", hostRooms)
	}
	if hostRooms[0].MyRole != "host" || hostRooms[0].MemberCount != 1 {
		t.Fatalf("房主角色/人数异常: %+v", hostRooms[0])
	}

	// 成员只看到自己加入的房间
	guestRooms, _, err := f.svc.ListMyRooms(ctx, guest.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(guestRooms) != 1 || guestRooms[0].Code != first.Code || guestRooms[0].MyRole != "member" {
		t.Fatalf("成员历史异常: %+v", guestRooms)
	}

	// 未参与房间的用户不能看到任何历史
	outsider := f.login(t, "路人")
	outsiderRooms, _, err := f.svc.ListMyRooms(ctx, outsider.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(outsiderRooms) != 0 {
		t.Fatalf("非成员不应看到房间历史: %+v", outsiderRooms)
	}

	// 房主结束房间后，历史仍保留且状态变为 ended
	if _, err := f.svc.Leave(ctx, first.Code, host.ID); err != nil {
		t.Fatal(err)
	}
	guestRooms, _, err = f.svc.ListMyRooms(ctx, guest.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(guestRooms) != 1 || guestRooms[0].Status != StatusEnded || guestRooms[0].ClosedAt == 0 {
		t.Fatalf("结束房间历史异常: %+v", guestRooms)
	}
}

func TestJoinRoomFull(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	room, err := f.svc.CreateRoom(ctx, host, 2, 100)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.Join(ctx, room.Code, f.login(t, "乙")); err != nil {
		t.Fatal(err)
	}
	third := f.login(t, "丙")
	if _, err := f.svc.Join(ctx, room.Code, third); !errors.Is(err, ErrRoomFull) {
		t.Fatalf("满员应报 ErrRoomFull，实际 %v", err)
	}
}

func TestStartRequiresHostAndTwoPlayers(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	guest := f.login(t, "牌友")
	room, _ := f.svc.CreateRoom(ctx, host, 4, 100)

	// 单人不能开局。
	if _, err := f.svc.Start(ctx, room.Code, host.ID); !errors.Is(err, ErrNeedTwoPlayers) {
		t.Fatalf("单人开局应拒绝，实际 %v", err)
	}
	if _, err := f.svc.Join(ctx, room.Code, guest); err != nil {
		t.Fatal(err)
	}
	// 非房主不能开局。
	if _, err := f.svc.Start(ctx, room.Code, guest.ID); !errors.Is(err, ErrHostOnly) {
		t.Fatalf("非房主开局应拒绝，实际 %v", err)
	}
	started, err := f.svc.Start(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	if started.Status != StatusPlaying {
		t.Fatalf("开局后状态应为 playing，实际 %s", started.Status)
	}
	// 重复开局。
	if _, err := f.svc.Start(ctx, room.Code, host.ID); !errors.Is(err, ErrAlreadyStarted) {
		t.Fatalf("重复开局应拒绝，实际 %v", err)
	}
}

// startGame 开房+两人进房+开局，返回房间与两个玩家。
func (f *fixture) startGame(t *testing.T) (*Room, UserInfo, UserInfo) {
	t.Helper()
	ctx := context.Background()
	host := f.login(t, "房主")
	guest := f.login(t, "牌友")
	room, _ := f.svc.CreateRoom(ctx, host, 4, 100)
	_, _ = f.svc.Join(ctx, room.Code, guest)
	room, err := f.svc.Start(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	return room, host, guest
}

// giveConfirmed 发起一笔转账并由收款方确认（分数真正落账）。
func (f *fixture) giveConfirmed(t *testing.T, code string, from, to UserInfo, amount int64, typ string) Transfer {
	t.Helper()
	ctx := context.Background()
	_, tr, err := f.svc.Give(ctx, code, from.ID, to.ID, amount, typ)
	if err != nil {
		t.Fatalf("发起转账失败: %v", err)
	}
	if tr.Status != TransferPending {
		t.Fatalf("新转账应为 pending，实际 %s", tr.Status)
	}
	_, confirmed, err := f.svc.Confirm(ctx, code, to.ID, tr.ID)
	if err != nil {
		t.Fatalf("确认转账失败: %v", err)
	}
	if confirmed.Status != TransferConfirmed {
		t.Fatalf("确认后应为 confirmed，实际 %s", confirmed.Status)
	}
	return *confirmed
}

func TestGiveTransfersScore(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)

	// 发起后是 pending，分数不变。
	pendingRoom, tr, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 30, TransferNormal)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Amount != 30 || tr.FromUserID != host.ID || tr.Status != TransferPending {
		t.Fatalf("流水异常: %+v", tr)
	}
	for _, p := range pendingRoom.Players {
		if p.Score != 100 {
			t.Fatalf("pending 阶段不应改分，玩家 %d 分数 %d", p.UserID, p.Score)
		}
	}

	// 收款方确认后才落账。
	f.giveConfirmed(t, room.Code, host, guest, 30, TransferNormal)
	after, err := f.svc.Get(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	var hostScore, guestScore int64
	for _, p := range after.Players {
		switch p.UserID {
		case host.ID:
			hostScore = p.Score
		case guest.ID:
			guestScore = p.Score
		}
	}
	if hostScore != 70 || guestScore != 130 {
		t.Fatalf("确认后分数错误: 房主=%d 牌友=%d", hostScore, guestScore)
	}

	// 自转/非法金额。
	if _, _, err := f.svc.Give(ctx, room.Code, host.ID, host.ID, 10, ""); !errors.Is(err, ErrSelfTransfer) {
		t.Fatalf("自转应拒绝，实际 %v", err)
	}
	for _, bad := range []int64{0, -5, MaxGiveAmount + 1} {
		if _, _, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, bad, ""); !errors.Is(err, ErrAmountRange) {
			t.Fatalf("amount=%d 应拒绝，实际 %v", bad, err)
		}
	}
}

func TestTransferConfirmReject(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)

	// 非收款方不能确认/拒收。
	_, tr, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 25, TransferNormal)
	if err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.Confirm(ctx, room.Code, host.ID, tr.ID); !errors.Is(err, ErrOnlyPayeeConfirm) {
		t.Fatalf("付款方确认应拒绝，实际 %v", err)
	}
	// 收款方拒收：分数不变，记录置 rejected。
	rejectedRoom, err := f.svc.Reject(ctx, room.Code, guest.ID, tr.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range rejectedRoom.Players {
		if p.Score != 100 {
			t.Fatalf("拒收不应改分，玩家 %d 分数 %d", p.UserID, p.Score)
		}
	}
	// rejected 不能再确认。
	if _, _, err := f.svc.Confirm(ctx, room.Code, guest.ID, tr.ID); !errors.Is(err, ErrTransferState) {
		t.Fatalf("拒收后再确认应报状态错误，实际 %v", err)
	}

	// 第二笔：确认流程正常落账。
	_, tr2, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 15, TransferDragon)
	if err != nil {
		t.Fatal(err)
	}
	if tr2.Type != TransferDragon {
		t.Fatalf("龙类型未保留: %s", tr2.Type)
	}
	if _, _, err := f.svc.Confirm(ctx, room.Code, guest.ID, tr2.ID); err != nil {
		t.Fatalf("确认龙转账失败: %v", err)
	}
	got, err := f.svc.Get(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 第一笔被拒收，只有第二笔 15 落账：房主 85，牌友 115。
	for _, p := range got.Players {
		want := int64(100)
		if p.UserID == host.ID {
			want = 85
		}
		if p.UserID == guest.ID {
			want = 115
		}
		if p.Score != want {
			t.Fatalf("玩家 %d 分数=%d 期望 %d", p.UserID, p.Score, want)
		}
	}

	// 待确认列表：当前无 pending。
	pending, err := f.svc.ListPending(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 0 {
		t.Fatalf("确认后应无待办，实际 %d 条", len(pending))
	}
}

func TestReverseByPayee(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	// 先发起并由收款人确认，分数落账后才能冲正。
	tr := f.giveConfirmed(t, room.Code, host, guest, 30, TransferNormal)
	// 非原收款人（房主=付款人）不能冲正。
	if _, err := f.svc.Reverse(ctx, room.Code, host.ID, tr.ID); !errors.Is(err, ErrOnlyPayeeReverse) {
		t.Fatalf("付款人冲正应拒绝，实际 %v", err)
	}
	// 原收款人冲正，分数回滚。
	rev, err := f.svc.Reverse(ctx, room.Code, guest.ID, tr.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range rev.Players {
		if p.Score != 100 {
			t.Fatalf("冲正后应回到起始分，玩家 %d 实际 %d", p.UserID, p.Score)
		}
	}
	// 重复冲正。
	if _, err := f.svc.Reverse(ctx, room.Code, guest.ID, tr.ID); err == nil {
		t.Fatal("重复冲正应失败")
	}
}

func TestSettlementFlow(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	// 房主 -30，牌友 +30（经收款方确认后落账）。
	f.giveConfirmed(t, room.Code, host, guest, 30, TransferNormal)

	// 非房主不能发起结算。
	if _, err := f.svc.RequestSettle(ctx, room.Code, guest.ID); !errors.Is(err, ErrHostOnly) {
		t.Fatalf("非房主发起结算应拒绝，实际 %v", err)
	}
	pending, err := f.svc.RequestSettle(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	_ = pending
	// 待确认期间转分被冻结。
	if _, _, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 5, ""); !errors.Is(err, ErrSettling) {
		t.Fatalf("结算确认中应冻结转分，实际 %v", err)
	}
	// 房主不能自己确认。
	if _, _, err := f.svc.ConfirmSettle(ctx, room.Code, host.ID); !errors.Is(err, ErrNeedOtherConfirm) {
		t.Fatalf("房主自确认应拒绝，实际 %v", err)
	}
	// 牌友确认 → 结算。
	settled, st, err := f.svc.ConfirmSettle(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if settled.Status != StatusSettled || st.NetSum != 0 {
		t.Fatalf("结算异常: status=%s netSum=%d", settled.Status, st.NetSum)
	}
	if len(st.Pairs) != 1 || st.Pairs[0].Points != 30 {
		t.Fatalf("转账配对错误: %+v", st.Pairs)
	}
}

func TestCancelSettlement(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	if _, err := f.svc.RequestSettle(ctx, room.Code, host.ID); err != nil {
		t.Fatal(err)
	}
	cancelled, err := f.svc.CancelSettle(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	// 撤回后可继续转分。
	if _, _, err := f.svc.Give(ctx, cancelled.Code, host.ID, guest.ID, 10, ""); err != nil {
		t.Fatalf("撤回后应能转分，实际 %v", err)
	}
	// 无待确认时撤回报错。
	if _, err := f.svc.CancelSettle(ctx, room.Code, guest.ID); !errors.Is(err, ErrNoPending) {
		t.Fatalf("无待确认撤回应报错，实际 %v", err)
	}
}

func TestKickAndRestart(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	room, _ := f.svc.CreateRoom(ctx, host, 4, 100)
	guest := f.login(t, "牌友")
	if _, err := f.svc.Join(ctx, room.Code, guest); err != nil {
		t.Fatal(err)
	}
	// 未参与给分可踢。
	kicked, err := f.svc.Kick(ctx, room.Code, host.ID, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(kicked.Players) != 1 {
		t.Fatalf("踢人后应剩 1 人，实际 %d", len(kicked.Players))
	}
	// 非房主踢人拒绝。
	if _, err := f.svc.Kick(ctx, room.Code, guest.ID, host.ID); !errors.Is(err, ErrHostOnly) {
		t.Fatalf("非房主踢人应拒绝，实际 %v", err)
	}

	// 再来一局：重新开局给分（确认落账）后 restart，分数与流水重置。
	_, _ = f.svc.Join(ctx, room.Code, guest)
	playing, _ := f.svc.Start(ctx, room.Code, host.ID)
	f.giveConfirmed(t, playing.Code, host, guest, 20, TransferNormal)
	restarted, err := f.svc.Restart(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range restarted.Players {
		if p.Score != 100 {
			t.Fatalf("再来一局后分数应重置，玩家 %d 实际 %d", p.UserID, p.Score)
		}
	}
	records, _, err := f.svc.ListRecords(ctx, room.Code, host.ID, 0, 20)
	if err != nil {
		t.Fatal(err)
	}
	if len(records) != 0 {
		t.Fatalf("再来一局应清空流水，实际 %d 条", len(records))
	}
}

func TestLeaveRules(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	room, _ := f.svc.CreateRoom(ctx, host, 4, 100)
	guest := f.login(t, "牌友")
	_, _ = f.svc.Join(ctx, room.Code, guest)

	// waiting 态房主离开 → 房间结束。
	if _, err := f.svc.Leave(ctx, room.Code, host.ID); err != nil {
		t.Fatalf("waiting 态房主应能结束房间，实际 %v", err)
	}
	ended, err := f.svc.Get(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if ended.Status != StatusEnded {
		t.Fatalf("房主离开后应 ended，实际 %s", ended.Status)
	}
}

func TestLeaveDuringPlayingRequiresSettlement(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	// 确认落账后 guest 分数才变动。
	f.giveConfirmed(t, room.Code, host, guest, 10, TransferNormal)
	// 进行中有分数变动，成员不能直接退。
	if _, err := f.svc.Leave(ctx, room.Code, guest.ID); !errors.Is(err, ErrPlayerHasScore) {
		t.Fatalf("有分数时退房应要求先结算，实际 %v", err)
	}
	// 房主进行中也不能结束。
	if _, err := f.svc.Leave(ctx, room.Code, host.ID); !errors.Is(err, ErrGameInProgress) {
		t.Fatalf("进行中房主结束应拒绝，实际 %v", err)
	}
}

// 进行中改起始分：全桌分数同步加减差额，净输赢不变，零和仍成立。
func TestUpdateStartScoreKeepsNet(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)

	// 房主给牌友 30（确认落账）：房主 70（净 -30），牌友 130（净 +30）。
	f.giveConfirmed(t, room.Code, host, guest, 30, TransferNormal)

	// 起始分 100 → 200：每人 +100，当前分变了但净分不变。
	updated, err := f.svc.UpdateStartScore(ctx, room.Code, host.ID, 200)
	if err != nil {
		t.Fatal(err)
	}
	if updated.StartScore != 200 {
		t.Fatalf("起始分应为 200，实际 %d", updated.StartScore)
	}
	scores := map[int64]int64{}
	for _, p := range updated.Players {
		scores[p.UserID] = p.Score
	}
	if scores[host.ID] != 170 || scores[guest.ID] != 230 {
		t.Fatalf("改起始分后分数错误: 房主=%d 牌友=%d", scores[host.ID], scores[guest.ID])
	}
	if scores[host.ID]-updated.StartScore != -30 || scores[guest.ID]-updated.StartScore != 30 {
		t.Fatalf("净分应保持不变: 房主净=%d 牌友净=%d", scores[host.ID]-updated.StartScore, scores[guest.ID]-updated.StartScore)
	}
	var sum int64
	for _, s := range scores {
		sum += s
	}
	if sum != int64(len(scores))*updated.StartScore {
		t.Fatalf("改起始分后零和被破坏: 总分=%d", sum)
	}
}

// 未开局改起始分：所有人分数直接对齐新起始分。
func TestUpdateStartScoreBeforeStart(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	host := f.login(t, "房主")
	room, err := f.svc.CreateRoom(ctx, host, 4, 100)
	if err != nil {
		t.Fatal(err)
	}
	guest := f.login(t, "牌友")
	if _, err := f.svc.Join(ctx, room.Code, guest); err != nil {
		t.Fatal(err)
	}

	updated, err := f.svc.UpdateStartScore(ctx, room.Code, host.ID, 50)
	if err != nil {
		t.Fatal(err)
	}
	if updated.StartScore != 50 {
		t.Fatalf("起始分应为 50，实际 %d", updated.StartScore)
	}
	for _, p := range updated.Players {
		if p.Score != 50 {
			t.Fatalf("%s 的分数应对齐到 50，实际 %d", p.Nickname, p.Score)
		}
	}
}

// 给分可以带特效类型，未知类型回落 normal（pending 阶段类型即保留）。
func TestGiveWithEffectTypes(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)

	_, tr, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 10, TransferPersimmon)
	if err != nil {
		t.Fatal(err)
	}
	if tr.Type != TransferPersimmon {
		t.Fatalf("特效类型应保留 persimmon，实际 %s", tr.Type)
	}
	_, tr2, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 5, "unknown-effect")
	if err != nil {
		t.Fatal(err)
	}
	if tr2.Type != TransferNormal {
		t.Fatalf("未知特效应回落 normal，实际 %s", tr2.Type)
	}
}

// 已结算后不允许再改起始分，避免结算单与房间数据对不上。
func TestUpdateStartScoreAfterSettleRejected(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	if _, err := f.svc.RequestSettle(ctx, room.Code, host.ID); err != nil {
		t.Fatal(err)
	}
	if _, _, err := f.svc.ConfirmSettle(ctx, room.Code, guest.ID); err != nil {
		t.Fatal(err)
	}
	if _, err := f.svc.UpdateStartScore(ctx, room.Code, host.ID, 200); !errors.Is(err, ErrRoundSettled) {
		t.Fatalf("已结算改起始分应拒绝，实际 %v", err)
	}
}

func TestPendingTransferDoesNotChangeScore(t *testing.T) {
	ctx := context.Background()
	f := setup(t)
	room, host, guest := f.startGame(t)
	// 发起后保持 pending：双方分数都不变。
	_, tr, err := f.svc.Give(ctx, room.Code, host.ID, guest.ID, 40, TransferNormal)
	if err != nil {
		t.Fatal(err)
	}
	cur, err := f.svc.Get(ctx, room.Code, host.ID)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range cur.Players {
		if p.Score != 100 {
			t.Fatalf("pending 阶段分数应保持 100，玩家 %d 实际 %d", p.UserID, p.Score)
		}
	}
	// 收款方在待确认列表能看到这笔。
	pending, err := f.svc.ListPending(ctx, room.Code, guest.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(pending) != 1 || pending[0].ID != tr.ID || pending[0].Status != TransferPending {
		t.Fatalf("待确认列表异常: %+v", pending)
	}
	// 非收款方看不到。
	others, err := f.svc.ListPending(ctx, room.Code, host.ID)
	if err != nil || len(others) != 0 {
		t.Fatalf("付款方不应有待确认，实际 %v", others)
	}
}
