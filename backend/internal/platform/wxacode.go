package platform

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"
)

// 微信小程序码（getwxacodeunlimit）与 access_token 管理。
// 文档：https://developers.weixin.qq.com/miniprogram/dev/OpenApiDoc/qrcode-link/qr-code/getUnlimitedQRCode.html

// WxacodeClient 抽象小程序码生成，service 依赖接口便于单测桩替换。
type WxacodeClient interface {
	// GetUnlimited 生成无数量限制小程序码，scene 上限 32 字符，page 为小程序页面路径。
	GetUnlimited(ctx context.Context, scene, page string) ([]byte, error)
}

// TokenProvider access_token 供给，HTTP 实现带本地缓存与自动续期。
type TokenProvider interface {
	AccessToken(ctx context.Context) (string, error)
}

// HTTPTokenProvider 调 cgi-bin/token 获取并缓存 access_token。
type HTTPTokenProvider struct {
	appID     string
	appSecret string
	http      *http.Client
	baseURL   string

	mu       sync.Mutex
	cached   string
	expireAt time.Time
}

func NewHTTPTokenProvider(appID, appSecret string) *HTTPTokenProvider {
	return &HTTPTokenProvider{
		appID:     appID,
		appSecret: appSecret,
		http:      &http.Client{Timeout: 5 * time.Second},
		baseURL:   "https://api.weixin.qq.com",
	}
}

func (p *HTTPTokenProvider) AccessToken(ctx context.Context) (string, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.cached != "" && time.Now().Before(p.expireAt) {
		return p.cached, nil
	}
	q := url.Values{}
	q.Set("grant_type", "client_credential")
	q.Set("appid", p.appID)
	q.Set("secret", p.appSecret)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet,
		p.baseURL+"/cgi-bin/token?"+q.Encode(), nil)
	if err != nil {
		return "", err
	}
	resp, err := p.http.Do(req)
	if err != nil {
		return "", fmt.Errorf("请求 access_token: %w", err)
	}
	defer resp.Body.Close()

	var out struct {
		AccessToken string `json:"access_token"`
		ExpiresIn   int64  `json:"expires_in"`
		ErrCode     int    `json:"errcode"`
		ErrMsg      string `json:"errmsg"`
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return "", fmt.Errorf("解析 token 响应: %w", err)
	}
	if out.ErrCode != 0 || out.AccessToken == "" {
		return "", fmt.Errorf("获取 access_token 失败: code=%d msg=%s", out.ErrCode, out.ErrMsg)
	}
	p.cached = out.AccessToken
	// 提前 5 分钟过期，避免临界点用到失效 token。
	p.expireAt = time.Now().Add(time.Duration(out.ExpiresIn-300) * time.Second)
	return p.cached, nil
}

// HTTPWxacodeClient 生产实现。
type HTTPWxacodeClient struct {
	token   TokenProvider
	page    string // 默认小程序页面路径
	http    *http.Client
	baseURL string
}

func NewHTTPWxacodeClient(token TokenProvider, defaultPage string) *HTTPWxacodeClient {
	return &HTTPWxacodeClient{
		token:     token,
		page:      defaultPage,
		http:      &http.Client{Timeout: 8 * time.Second},
		baseURL:   "https://api.weixin.qq.com",
	}
}

type wxacodeReq struct {
	Scene      string `json:"scene"`
	Page       string `json:"page"`
	CheckPath  bool   `json:"check_path"`
	EnvVersion string `json:"env_version"`
}

func (c *HTTPWxacodeClient) GetUnlimited(ctx context.Context, scene, page string) ([]byte, error) {
	if len(scene) > 32 {
		return nil, errors.New("scene 超过 32 字符上限")
	}
	if page == "" {
		page = c.page
	}
	token, err := c.token.AccessToken(ctx)
	if err != nil {
		return nil, err
	}
	body, err := json.Marshal(wxacodeReq{
		Scene: scene, Page: page,
		CheckPath:  false, // 体验版/开发版页面可能未发布，关闭强校验
		EnvVersion: "release",
	})
	if err != nil {
		return nil, err
	}
	endpoint := c.baseURL + "/wxa/getwxacodeunlimit?access_token=" + url.QueryEscape(token)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(body))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := c.http.Do(req)
	if err != nil {
		return nil, fmt.Errorf("请求小程序码: %w", err)
	}
	defer resp.Body.Close()

	raw, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	// 成功时 Content-Type 为 image/jpeg；失败时返回 JSON 错误体。
	ct := resp.Header.Get("Content-Type")
	if strings.HasPrefix(ct, "image/") {
		return raw, nil
	}
	var apiErr struct {
		ErrCode int    `json:"errcode"`
		ErrMsg  string `json:"errmsg"`
	}
	_ = json.Unmarshal(raw, &apiErr)
	return nil, fmt.Errorf("微信小程序码生成失败: code=%d msg=%s", apiErr.ErrCode, apiErr.ErrMsg)
}

// ParseScanScene 解析扫码进入的 scene（形如 "room=ABC234"），
// 返回规范化房号；非法时返回空串。纯函数，前后端规则保持一致。
func ParseScanScene(scene string) string {
	// scene 可能被微信做 urlencode，先解一层。
	if decoded, err := url.QueryUnescape(scene); err == nil {
		scene = decoded
	}
	for _, part := range strings.FieldsFunc(scene, func(r rune) bool {
		return r == '&' || r == '?'
	}) {
		k, v, ok := strings.Cut(part, "=")
		if ok && strings.TrimSpace(k) == "room" {
			return NormalizeRoomCode(strings.TrimSpace(v))
		}
	}
	return ""
}
