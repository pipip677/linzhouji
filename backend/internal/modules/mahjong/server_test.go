package mahjong

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/storage"
)

type httpStubWx struct{}

func (httpStubWx) Code2Session(context.Context, string) (auth.WxSession, error) {
	return auth.WxSession{OpenID: "mj-http-openid"}, nil
}

type httpStubUsers struct{ m map[int64]UserInfo }

func (s *httpStubUsers) MahjongUser(_ context.Context, id int64) (UserInfo, error) {
	return s.m[id], nil
}

type httpEnv struct {
	mux      *http.ServeMux
	authSvc  *auth.Service
	prov     *httpStubUsers
	hostTok  string
	guestTok string
	hostID   int64
	guestID  int64
}

func newHTTPEnv(t *testing.T) *httpEnv {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	authSvc := auth.NewService(auth.NewStore(db), &httpStubWx{}, "secret", time.Hour, true)
	prov := &httpStubUsers{m: map[int64]UserInfo{}}
	mod := New(db, prov)
	if err := storage.Migrate(ctx, db, []modules.Module{mod}); err != nil {
		t.Fatal(err)
	}

	mux := http.NewServeMux()
	mod.RegisterRoutes(mux)
	authSrv := auth.NewServer(authSvc)
	guarded := authSrv.Middleware(mux)
	root := http.NewServeMux()
	root.Handle("/v1/mahjong/", guarded)

	host, err := authSvc.DevLogin(ctx, "东家")
	if err != nil {
		t.Fatal(err)
	}
	guest, err := authSvc.DevLogin(ctx, "西家")
	if err != nil {
		t.Fatal(err)
	}
	prov.m[host.User.ID] = UserInfo{ID: host.User.ID, Nickname: host.User.Nickname}
	prov.m[guest.User.ID] = UserInfo{ID: guest.User.ID, Nickname: guest.User.Nickname}

	return &httpEnv{
		mux: root, authSvc: authSvc, prov: prov,
		hostTok: host.Token, guestTok: guest.Token,
		hostID: host.User.ID, guestID: guest.User.ID,
	}
}

func req(t *testing.T, env *httpEnv, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	if body != "" {
		r.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	env.mux.ServeHTTP(rec, r)
	return rec
}

func TestHTTPUnauthorized(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodGet, "/v1/mahjong/rooms/ABCD", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401，实际 %d", rec.Code)
	}
}

func TestHTTPCreateAndGive(t *testing.T) {
	env := newHTTPEnv(t)
	// 开房。
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{"capacity":4,"startScore":100}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("开房应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var room Room
	if err := json.Unmarshal(rec.Body.Bytes(), &room); err != nil {
		t.Fatal(err)
	}
	if len(room.Code) != CodeLength {
		t.Fatalf("房号应为 %d 位，实际 %s", CodeLength, room.Code)
	}

	// 西家进房。
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("进房应 200，实际 %d", rec.Code)
	}
	// 开局。
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/start", env.hostTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("开局应 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	// 转分。
	give := `{"fromUserId":` + itoa(env.hostID) + `,"toUserId":` + itoa(env.guestID) + `,"amount":30}`
	rec = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, give)
	if rec.Code != http.StatusCreated {
		t.Fatalf("转分应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	// 非玩家（无 token 已测），西家转分给自己应 400（自转）。
	self := `{"fromUserId":` + itoa(env.guestID) + `,"toUserId":` + itoa(env.guestID) + `,"amount":10}`
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.guestTok, self); rec.Code >= 500 {
		t.Fatalf("自转不应 5xx，实际 %d", rec.Code)
	}
}

// TestHTTPMyRoomHistory 测试目的：验证通用历史页可以读取麻将房间摘要
// 基本验证逻辑：创建并加入房间后，成员通过 GET /v1/mahjong/rooms 得到房间号
func TestHTTPMyRoomHistory(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{"capacity":4,"startScore":100}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("开房应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var room Room
	if err := json.Unmarshal(rec.Body.Bytes(), &room); err != nil {
		t.Fatal(err)
	}
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("进房应 200，实际 %d", rec.Code)
	}

	// 成员读取历史列表，结果应包含刚加入的房间
	rec = req(t, env, http.MethodGet, "/v1/mahjong/rooms", env.guestTok, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("历史列表应 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var history roomHistoryResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &history); err != nil {
		t.Fatal(err)
	}
	if len(history.Rooms) != 1 || history.Rooms[0].Code != room.Code {
		t.Fatalf("历史列表内容异常: %+v", history.Rooms)
	}
}

func TestHTTPGiveCannotForgeSender(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{"capacity":4}`)
	var room Room
	if err := json.Unmarshal(rec.Body.Bytes(), &room); err != nil {
		t.Fatal(err)
	}
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, "")
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/start", env.hostTok, "")

	// 房主 token 里带西家的 fromUserId：必须拒绝，不能替别人扣分。
	forge := `{"fromUserId":` + itoa(env.guestID) + `,"toUserId":` + itoa(env.hostID) + `,"amount":10}`
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, forge); rec.Code != http.StatusForbidden {
		t.Fatalf("冒用他人身份转分应 403，实际 %d: %s", rec.Code, rec.Body.String())
	}
	// 不传 fromUserId 时按当前登录用户算，正常转分（生成 pending）。
	valid := `{"toUserId":` + itoa(env.guestID) + `,"amount":10}`
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, valid); rec.Code != http.StatusCreated {
		t.Fatalf("按登录用户转分应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
}

func TestHTTPTransferConfirmReject(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{}`)
	var room Room
	_ = json.Unmarshal(rec.Body.Bytes(), &room)
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, "")
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/start", env.hostTok, "")

	// 房主发起一笔转账。
	give := `{"fromUserId":` + itoa(env.hostID) + `,"toUserId":` + itoa(env.guestID) + `,"amount":30}`
	rec = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, give)
	if rec.Code != http.StatusCreated {
		t.Fatalf("转账应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var giveResp struct {
		Transfer Transfer `json:"transfer"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &giveResp)
	if giveResp.Transfer.Status != TransferPending {
		t.Fatalf("新转账应为 pending，实际 %s", giveResp.Transfer.Status)
	}

	// 西家的待确认列表应有这笔。
	pending := req(t, env, http.MethodGet, "/v1/mahjong/rooms/"+room.Code+"/transfers/pending", env.guestTok, "")
	if pending.Code != http.StatusOK || !strings.Contains(pending.Body.String(), "pending") {
		t.Fatalf("待确认列表异常: %d %s", pending.Code, pending.Body.String())
	}

	// 房主（付款方）不能确认。
	bad := req(t, env, http.MethodPost,
		"/v1/mahjong/rooms/"+room.Code+"/transfers/"+itoa(giveResp.Transfer.ID)+"/confirm", env.hostTok, "")
	if bad.Code != http.StatusForbidden {
		t.Fatalf("非收款方确认应 403，实际 %d", bad.Code)
	}

	// 西家确认 → 分数落账。
	confirmResp := req(t, env, http.MethodPost,
		"/v1/mahjong/rooms/"+room.Code+"/transfers/"+itoa(giveResp.Transfer.ID)+"/confirm", env.guestTok, "")
	if confirmResp.Code != http.StatusOK {
		t.Fatalf("收款方确认应 200，实际 %d: %s", confirmResp.Code, confirmResp.Body.String())
	}
	var confirmed struct {
		Transfer Transfer `json:"transfer"`
	}
	_ = json.Unmarshal(confirmResp.Body.Bytes(), &confirmed)
	if confirmed.Transfer.Status != TransferConfirmed {
		t.Fatalf("确认后状态应为 confirmed，实际 %s", confirmed.Transfer.Status)
	}

	// 重复确认应 400（状态已非 pending）。
	dup := req(t, env, http.MethodPost,
		"/v1/mahjong/rooms/"+room.Code+"/transfers/"+itoa(giveResp.Transfer.ID)+"/confirm", env.guestTok, "")
	if dup.Code != http.StatusBadRequest {
		t.Fatalf("重复确认应 400，实际 %d", dup.Code)
	}
}

func TestHTTPTransferRejectKeepsScore(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{}`)
	var room Room
	_ = json.Unmarshal(rec.Body.Bytes(), &room)
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, "")
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/start", env.hostTok, "")

	give := `{"fromUserId":` + itoa(env.hostID) + `,"toUserId":` + itoa(env.guestID) + `,"amount":25}`
	rec = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, give)
	var giveResp struct {
		Transfer Transfer `json:"transfer"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &giveResp)

	// 西家拒收。
	rj := req(t, env, http.MethodPost,
		"/v1/mahjong/rooms/"+room.Code+"/transfers/"+itoa(giveResp.Transfer.ID)+"/reject", env.guestTok, "")
	if rj.Code != http.StatusOK {
		t.Fatalf("拒收应 200，实际 %d: %s", rj.Code, rj.Body.String())
	}
	// 房间分数仍为起始 100。
	got := req(t, env, http.MethodGet, "/v1/mahjong/rooms/"+room.Code, env.guestTok, "")
	var after Room
	_ = json.Unmarshal(got.Body.Bytes(), &after)
	for _, p := range after.Players {
		if p.Score != 100 {
			t.Fatalf("拒收后分数不应改变，玩家 %d 实际 %d", p.UserID, p.Score)
		}
	}
}

func TestHTTPSettlementRejectsHostConfirm(t *testing.T) {
	env := newHTTPEnv(t)
	rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms", env.hostTok, `{}`)
	var room Room
	_ = json.Unmarshal(rec.Body.Bytes(), &room)
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/join", env.guestTok, "")
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/start", env.hostTok, "")
	give := `{"fromUserId":` + itoa(env.hostID) + `,"toUserId":` + itoa(env.guestID) + `,"amount":20}`
	_ = req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/transfers", env.hostTok, give)

	// 房主发起。
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/settlement/request", env.hostTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("发起结算应 200，实际 %d", rec.Code)
	}
	// 房主自己确认应 403。
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/settlement/confirm", env.hostTok, ""); rec.Code != http.StatusForbidden {
		t.Fatalf("房主自确认应 403，实际 %d", rec.Code)
	}
	// 西家确认应 200。
	if rec := req(t, env, http.MethodPost, "/v1/mahjong/rooms/"+room.Code+"/settlement/confirm", env.guestTok, ""); rec.Code != http.StatusOK {
		t.Fatalf("西家确认应 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
}

func itoa(n int64) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
