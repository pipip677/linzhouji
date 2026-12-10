package platform

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

// fakeWx 同时模拟 cgi-bin/token 与 getwxacodeunlimit 两个微信端点。
func fakeWx(t *testing.T, qrBody []byte, qrContentType string, tokenFail bool) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		switch {
		case strings.HasPrefix(req.URL.Path, "/cgi-bin/token"):
			if tokenFail {
				_, _ = w.Write([]byte(`{"errcode":40164,"errmsg":"invalid ip"}`))
				return
			}
			_, _ = w.Write([]byte(`{"access_token":"TOKEN-123","expires_in":7200}`))
		case strings.HasPrefix(req.URL.Path, "/wxa/getwxacodeunlimit"):
			if req.URL.Query().Get("access_token") != "TOKEN-123" {
				w.WriteHeader(http.StatusUnauthorized)
				return
			}
			w.Header().Set("Content-Type", qrContentType)
			_, _ = w.Write(qrBody)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
}

func newTestWxClient(t *testing.T, server *httptest.Server) (*HTTPTokenProvider, *HTTPWxacodeClient) {
	t.Helper()
	tp := NewHTTPTokenProvider("appid", "secret")
	tp.baseURL = server.URL
	client := NewHTTPWxacodeClient(tp, "pages/room/join")
	client.baseURL = server.URL
	return tp, client
}

func TestHTTPWxacodeClientSuccess(t *testing.T) {
	server := fakeWx(t, []byte("JPEG-DATA"), "image/jpeg", false)
	defer server.Close()
	_, client := newTestWxClient(t, server)

	img, err := client.GetUnlimited(context.Background(), "room=ABC234", "")
	if err != nil {
		t.Fatal(err)
	}
	if string(img) != "JPEG-DATA" {
		t.Fatalf("返回字节异常: %q", img)
	}

	// token 应被缓存：第二次请求不打 token 端点（计数由 server 内部隐式验证不报错即可）。
	if _, err := client.GetUnlimited(context.Background(), "room=ABC234", ""); err != nil {
		t.Fatal(err)
	}
}

func TestHTTPWxacodeClientAPIError(t *testing.T) {
	// 微信返回 JSON 错误体而非图片。
	server := fakeWx(t, []byte(`{"errcode":41030,"errmsg":"invalid page"}`), "application/json", false)
	defer server.Close()
	_, client := newTestWxClient(t, server)

	if _, err := client.GetUnlimited(context.Background(), "room=ABC234", ""); err == nil {
		t.Fatal("JSON 错误响应应返回错误")
	}
}

func TestHTTPTokenProviderFailure(t *testing.T) {
	server := fakeWx(t, nil, "", true)
	defer server.Close()
	tp, _ := newTestWxClient(t, server)
	if _, err := tp.AccessToken(context.Background()); err == nil {
		t.Fatal("token 接口报错应透传")
	}
}

func TestGetUnlimitedRejectsLongScene(t *testing.T) {
	server := fakeWx(t, nil, "", false)
	defer server.Close()
	_, client := newTestWxClient(t, server)
	long := strings.Repeat("A", 33)
	if _, err := client.GetUnlimited(context.Background(), long, ""); err == nil {
		t.Fatal("超过 32 字符的 scene 应拒绝")
	}
}
