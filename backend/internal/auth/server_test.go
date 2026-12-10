package auth

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

type errorEnvelope struct {
	Error struct {
		Code    string `json:"code"`
		Message string `json:"message"`
	} `json:"error"`
}

func newTestServer(t *testing.T, devLogin bool) (*Server, *Service) {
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
	stub := &stubWxClient{session: WxSession{OpenID: "openid-http-1"}}
	svc := NewService(NewStore(db), stub, "http-secret", time.Hour, devLogin)
	return NewServer(svc), svc
}

func TestWxLoginEndpoint(t *testing.T) {
	srv, _ := newTestServer(t, false)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	body := `{"code":"abc","nickname":"王五"}`
	req := httptest.NewRequest(http.MethodPost, "/v1/auth/wx-login", strings.NewReader(body))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("状态码应为 200，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var out LoginResult
	if err := json.Unmarshal(rec.Body.Bytes(), &out); err != nil {
		t.Fatal(err)
	}
	if out.Token == "" || out.User.Nickname != "王五" || !out.IsNewUser {
		t.Fatalf("登录响应异常: %+v", out)
	}
}

func TestWxLoginRejectsEmptyCode(t *testing.T) {
	srv, _ := newTestServer(t, false)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/wx-login", strings.NewReader(`{"code":""}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("空 code 应 400，实际 %d", rec.Code)
	}
	var env errorEnvelope
	if err := json.Unmarshal(rec.Body.Bytes(), &env); err != nil || env.Error.Code != "BAD_REQUEST" {
		t.Fatalf("错误信封异常: %s", rec.Body.String())
	}
}

func TestWxLoginRejectsBadJSON(t *testing.T) {
	srv, _ := newTestServer(t, false)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/wx-login", strings.NewReader("{not-json"))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("坏 JSON 应 400，实际 %d", rec.Code)
	}
}

func TestDevLoginHiddenWhenDisabled(t *testing.T) {
	srv, _ := newTestServer(t, false)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	req := httptest.NewRequest(http.MethodPost, "/v1/auth/dev-login", strings.NewReader(`{"nickname":"x"}`))
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("未开启 dev login 应 404 隐藏端点，实际 %d", rec.Code)
	}
}

func TestMiddlewareAllowsValidToken(t *testing.T) {
	srv, svc := newTestServer(t, true)
	mux := http.NewServeMux()
	srv.RegisterRoutes(mux)

	// 先拿临时账号 token。
	login, err := svc.DevLogin(context.Background(), "赵六")
	if err != nil {
		t.Fatal(err)
	}

	called := false
	protected := srv.Middleware(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		u := MustCurrentUser(req.Context())
		if u.Nickname != "赵六" {
			t.Errorf("context 用户错误: %+v", u)
		}
		called = true
		w.WriteHeader(http.StatusNoContent)
	}))
	mux.Handle("GET /protected", protected)

	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req.Header.Set("Authorization", "Bearer "+login.Token)
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, req)

	if !called || rec.Code != http.StatusNoContent {
		t.Fatalf("合法 token 应通过中间件，code=%d called=%v", rec.Code, called)
	}
}

func TestMiddlewareRejectsMissingAndBadToken(t *testing.T) {
	srv, _ := newTestServer(t, false)
	protected := srv.Middleware(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		t.Fatal("不应通过鉴权")
	}))

	for _, header := range []string{"", "Bearer ", "Bearer garbage", "Basic abc"} {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		if header != "" {
			req.Header.Set("Authorization", header)
		}
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, req)
		if rec.Code != http.StatusUnauthorized {
			t.Fatalf("header=%q 应 401，实际 %d", header, rec.Code)
		}
	}
}
