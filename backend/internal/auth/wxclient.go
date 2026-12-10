package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"
)

// WxSession 微信 code2session 返回的有效字段。
type WxSession struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
}

// WxClient 抽象微信接口，service 依赖接口而非实现，单测注入桩。
type WxClient interface {
	Code2Session(ctx context.Context, code string) (WxSession, error)
}

// HTTPWxClient 生产实现：
// https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/user-login/code2Session.html
type HTTPWxClient struct {
	appID     string
	appSecret string
	http      *http.Client
	baseURL   string
}

func NewHTTPWxClient(appID, appSecret string) *HTTPWxClient {
	return &HTTPWxClient{
		appID:     appID,
		appSecret: appSecret,
		http:      &http.Client{Timeout: 5 * time.Second},
		baseURL:   "https://api.weixin.qq.com/sns/jscode2session",
	}
}

type wxResponse struct {
	OpenID     string `json:"openid"`
	UnionID    string `json:"unionid"`
	SessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (c *HTTPWxClient) Code2Session(ctx context.Context, code string) (WxSession, error) {
	q := url.Values{}
	q.Set("appid", c.appID)
	q.Set("secret", c.appSecret)
	q.Set("js_code", code)
	q.Set("grant_type", "authorization_code")

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+"?"+q.Encode(), nil)
	if err != nil {
		return WxSession{}, err
	}
	resp, err := c.http.Do(req)
	if err != nil {
		return WxSession{}, fmt.Errorf("请求微信 code2session: %w", err)
	}
	defer resp.Body.Close()

	var out wxResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return WxSession{}, fmt.Errorf("解析微信响应: %w", err)
	}
	if out.ErrCode != 0 {
		return WxSession{}, fmt.Errorf("微信 code2session 失败: code=%d msg=%s", out.ErrCode, out.ErrMsg)
	}
	if out.OpenID == "" {
		return WxSession{}, fmt.Errorf("微信响应缺少 openid")
	}
	return WxSession{OpenID: out.OpenID, UnionID: out.UnionID, SessionKey: out.SessionKey}, nil
}
