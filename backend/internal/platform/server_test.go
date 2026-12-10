package platform

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pipip677/shenmu-jiuju/internal/auth"
	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

type testEnv struct {
	mux        *http.ServeMux
	ownerToken string
	userToken  string
	svc        *Service
}

// httpStubQr HTTP 测试用的小程序码桩，固定返回 JPEG 魔数开头字节。
type httpStubQr struct{}

func (httpStubQr) GetUnlimited(context.Context, string, string) ([]byte, error) {
	return []byte{0xFF, 0xD8, 0xFF, 0xE0}, nil
}

func newTestEnv(t *testing.T, maxMembers int) testEnv {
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

	authSvc := auth.NewService(auth.NewStore(db),
		&stubWx{}, "server-secret", time.Hour, true)
	authSrv := auth.NewServer(authSvc)

	owner, err := authSvc.DevLogin(ctx, "房主")
	if err != nil {
		t.Fatal(err)
	}
	user, err := authSvc.DevLogin(ctx, "酒友")
	if err != nil {
		t.Fatal(err)
	}

	svc := NewService(NewStore(db), maxMembers).WithWxacode(httpStubQr{}, "pages/room/join")
	protected := http.NewServeMux()
	NewServer(svc).RegisterRoutes(protected)

	mux := http.NewServeMux()
	authSrv.RegisterRoutes(mux)
	guarded := authSrv.Middleware(protected)
	// 精确路径与子树同时挂载，否则 ServeMux 会把 /v1/rooms 307 到 /v1/rooms/。
	mux.Handle("/v1/rooms", guarded)
	mux.Handle("/v1/rooms/", guarded)
	return testEnv{mux: mux, ownerToken: owner.Token, userToken: user.Token, svc: svc}
}

type stubWx struct{}

func (stubWx) Code2Session(context.Context, string) (auth.WxSession, error) {
	return auth.WxSession{OpenID: "stub-openid"}, nil
}

func do(t *testing.T, env testEnv, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	env.mux.ServeHTTP(rec, req)
	return rec
}

func TestHTTPCreateAndJoin(t *testing.T) {
	env := newTestEnv(t, 50)

	// 无 token 被拦。
	if rec := do(t, env, http.MethodPost, "/v1/rooms", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录开房应 401，实际 %d", rec.Code)
	}

	// 房主开房（空 body 走默认设置）。
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	if rec.Code != http.StatusCreated {
		t.Fatalf("开房应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var snap Snapshot
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	code := snap.Room.Code
	if len(snap.Members) != 1 {
		t.Fatalf("开房成员数异常: %d", len(snap.Members))
	}

	// 成员进房。
	rec = do(t, env, http.MethodPost, "/v1/rooms/"+code+"/join", env.userToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("进房应 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &snap); err != nil {
		t.Fatal(err)
	}
	if len(snap.Members) != 2 {
		t.Fatalf("进房后应 2 人，实际 %d", len(snap.Members))
	}

	// 成员能看快照。
	rec = do(t, env, http.MethodGet, "/v1/rooms/"+code, env.userToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("成员看快照应 200，实际 %d", rec.Code)
	}
}

func TestHTTPBadRoomCode(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodGet, "/v1/rooms/AB0234", env.ownerToken, "")
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("含 0 的房号应 400，实际 %d", rec.Code)
	}
}

func TestHTTPRoomNotFound(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms/HJKMPQ/join", env.ownerToken, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("不存在房间应 404，实际 %d", rec.Code)
	}
}

func TestHTTPOwnerLeaveClosesRoom(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, `{"settings":{"bottleSize":10,"unitName":"盅"}}`)
	if rec.Code != http.StatusCreated {
		t.Fatalf("自定义设置开房失败: %d %s", rec.Code, rec.Body.String())
	}
	var snap Snapshot
	_ = json.Unmarshal(rec.Body.Bytes(), &snap)
	if snap.Room.Settings.BottleSize != 10 || snap.Room.Settings.UnitName != "盅" {
		t.Fatalf("自定义设置未生效: %+v", snap.Room.Settings)
	}
	code := snap.Room.Code

	rec = do(t, env, http.MethodPost, "/v1/rooms/"+code+"/leave", env.ownerToken, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("房主退房应 204，实际 %d", rec.Code)
	}
	rec = do(t, env, http.MethodGet, "/v1/rooms/"+code, env.ownerToken, "")
	if rec.Code != http.StatusNotFound {
		t.Fatalf("关房后快照应 404，实际 %d", rec.Code)
	}
}

func TestHTTPInvalidSettings(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, `{"settings":{"bottleSize":9999}}`)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("非法换算率应 400，实际 %d", rec.Code)
	}
}

func TestHTTPRoomQRCode(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	var snap Snapshot
	_ = json.Unmarshal(rec.Body.Bytes(), &snap)
	code := snap.Room.Code
	// 成员进房后才能取码。
	_ = do(t, env, http.MethodPost, "/v1/rooms/"+code+"/join", env.userToken, "")

	// 未登录 401。
	if rec := do(t, env, http.MethodGet, "/v1/rooms/"+code+"/qrcode", "", ""); rec.Code != http.StatusUnauthorized {
		t.Fatalf("未登录取码应 401，实际 %d", rec.Code)
	}
	// 成员取码 200 且为 JPEG。
	rec = do(t, env, http.MethodGet, "/v1/rooms/"+code+"/qrcode", env.userToken, "")
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/jpeg" {
		t.Fatalf("取码应 200 image/jpeg，实际 %d %s", rec.Code, rec.Header().Get("Content-Type"))
	}
	if rec.Body.Len() == 0 {
		t.Fatal("小程序码内容为空")
	}
}

func TestHTTPRoomQRCodeForbiddenToOutsider(t *testing.T) {
	env := newTestEnv(t, 50)
	rec := do(t, env, http.MethodPost, "/v1/rooms", env.ownerToken, "")
	var snap Snapshot
	_ = json.Unmarshal(rec.Body.Bytes(), &snap)

	// 另建一个不在房间的用户 token。
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/dev-login", strings.NewReader(`{"nickname":"外人"}`))
	loginRec := httptest.NewRecorder()
	env.mux.ServeHTTP(loginRec, req)
	var login struct {
		Token string `json:"token"`
	}
	_ = json.Unmarshal(loginRec.Body.Bytes(), &login)

	rec = do(t, env, http.MethodGet, "/v1/rooms/"+snap.Room.Code+"/qrcode", login.Token, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("外人取码应 403，实际 %d", rec.Code)
	}
}
