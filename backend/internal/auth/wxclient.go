package auth

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"github.com/pipip677/linzhouji/internal/apperr"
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
	if c.appID == "" || c.appSecret == "" {
		return WxSession{}, &apperr.Error{Code: "WX_LOGIN_FAILED", Message: "微信登录暂未配置，请联系管理员"}
	}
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
		return WxSession{}, &apperr.Error{Code: "WX_LOGIN_FAILED", Message: "微信登录服务暂不可用，请重试"}
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return WxSession{}, apperr.ErrWxLoginFailed
	}

	var out wxResponse
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return WxSession{}, apperr.ErrWxLoginFailed
	}
	if out.ErrCode != 0 {
		return WxSession{}, &apperr.Error{Code: "WX_LOGIN_FAILED", Message: fmt.Sprintf("微信登录失败（%d），请重试或联系管理员", out.ErrCode)}
	}
	if out.OpenID == "" {
		return WxSession{}, apperr.ErrWxLoginFailed
	}
	return WxSession{OpenID: out.OpenID, UnionID: out.UnionID, SessionKey: out.SessionKey}, nil
}
