package auth

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// TestHTTPWxClient_Code2Session 测试目的：验证使用小程序 jscode2session 契约换身份
// 基本验证逻辑：注入 HTTP transport 检查端点及凭证参数，并解析微信响应
func TestHTTPWxClient_Code2Session(t *testing.T) {
	client := NewHTTPWxClient("test-app", "test-secret")
	client.http.Transport = &wxTransportMock{roundTrip: func(req *http.Request) (*http.Response, error) {
		q := req.URL.Query()
		if req.URL.Host != "api.weixin.qq.com" || req.URL.Path != "/sns/jscode2session" || q.Get("appid") != "test-app" || q.Get("secret") != "test-secret" || q.Get("js_code") != "test-code" || q.Get("grant_type") != "authorization_code" {
			t.Fatal("微信身份交换请求不符合小程序协议")
		}
		return &http.Response{StatusCode: 200, Body: io.NopCloser(strings.NewReader(`{"openid":"wx-user","session_key":"server-only"}`))}, nil
	}}
	// session_key 只在后端 client 内部返回，不进入 User JSON
	session, err := client.Code2Session(context.Background(), "test-code")
	if err != nil || session.OpenID != "wx-user" || session.SessionKey != "server-only" {
		t.Fatalf("身份交换失败: %+v %v", session, err)
	}
}

// TestHTTPWxClient_SanitizedFailures 测试目的：确保微信失败分类明确且不泄露请求中的 Secret
// 基本验证逻辑：模拟凭证缺失、微信业务失败、HTTP 失败和传输错误，再检查对外错误信封
func TestHTTPWxClient_SanitizedFailures(t *testing.T) {
	for _, tc := range []struct {
		name    string
		status  int
		body    string
		network bool
	}{
		{"wechat-error", 200, `{"errcode":40029,"errmsg":"bad code"}`, false},
		{"missing-openid", 200, `{}`, false},
		{"bad-json", 200, `bad`, false},
		{"http-error", 503, `{}`, false},
		{"network", 0, "", true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			srv, svc := newTestServer(t, false)
			client := NewHTTPWxClient("test-app", "never-expose-secret")
			client.http.Transport = &wxTransportMock{roundTrip: func(req *http.Request) (*http.Response, error) {
				if tc.network {
					return nil, fmt.Errorf("request failed: %s", req.URL.String())
				}
				return &http.Response{StatusCode: tc.status, Body: io.NopCloser(strings.NewReader(tc.body))}, nil
			}}
			svc.wx = client
			mux := http.NewServeMux()
			srv.RegisterRoutes(mux)
			// HTTP 登录失败只能返回已脱敏的 WX_LOGIN_FAILED
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/v1/auth/wx-login", strings.NewReader(`{"code":"test-code"}`)))
			if rec.Code != 401 || !strings.Contains(rec.Body.String(), "WX_LOGIN_FAILED") || strings.Contains(rec.Body.String(), "never-expose-secret") {
				t.Fatalf("失败信封错误: %d %s", rec.Code, rec.Body.String())
			}
		})
	}
	client := NewHTTPWxClient("", "")
	client.http.Transport = &wxTransportMock{roundTrip: func(*http.Request) (*http.Response, error) {
		t.Fatal("凭证缺失时不应请求微信")
		return nil, errors.New("unexpected")
	}}
	if _, err := client.Code2Session(context.Background(), "code"); err == nil {
		t.Fatal("凭证缺失应明确失败")
	}
}
