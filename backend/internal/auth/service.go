package auth

import (
	"context"
	"errors"
	"strings"
	"time"
)

// Service 鉴权用例层：编排微信 client、store 与 JWT，
// 入参出参都是普通结构体，不出现 HTTP 类型，可脱离网络单测。
type Service struct {
	store    *Store
	wx       WxClient
	secret   string
	ttl      time.Duration
	devLogin bool
	avatars  *AvatarStore
}

func NewService(store *Store, wx WxClient, secret string, ttl time.Duration, devLogin bool) *Service {
	return &Service{store: store, wx: wx, secret: secret, ttl: ttl, devLogin: devLogin}
}

// LoginResult 对应 proto WxLoginResponse。
type LoginResult struct {
	Token     string `json:"token"`
	User      User   `json:"user"`
	IsNewUser bool   `json:"isNewUser"`
}

var ErrEmptyCode = errors.New("code 不能为空")

// LoginByCode wx.login 的 code 换 openid 并 upsert 用户、签发 JWT。
func (s *Service) LoginByCode(ctx context.Context, code, nickname, avatarURL string) (LoginResult, error) {
	code = strings.TrimSpace(code)
	if code == "" {
		return LoginResult{}, ErrEmptyCode
	}
	nickname = strings.TrimSpace(nickname)
	if nickname != "" {
		if err := validateNickname(nickname); err != nil {
			return LoginResult{}, err
		}
	}
	session, err := s.wx.Code2Session(ctx, code)
	if err != nil {
		return LoginResult{}, err
	}
	// 旧 avatarUrl 字段仅保留协议兼容；临时路径不能写入用户表。
	user, isNew, err := s.store.UpsertByOpenID(ctx, session.OpenID, nickname, "")
	if err != nil {
		return LoginResult{}, err
	}
	token, err := Sign(s.secret, user.ID, s.ttl, time.Now())
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, User: user, IsNewUser: isNew}, nil
}

// DevLogin 开发/测试期免微信登录，仅在配置 LINZHOUJI_DEV_LOGIN=1 时由 server 暴露。
func (s *Service) DevLogin(ctx context.Context, nickname string) (LoginResult, error) {
	if !s.devLogin {
		return LoginResult{}, errors.New("dev login 未开启")
	}
	user, err := s.store.CreateTemp(ctx, nickname)
	if err != nil {
		return LoginResult{}, err
	}
	token, err := Sign(s.secret, user.ID, s.ttl, time.Now())
	if err != nil {
		return LoginResult{}, err
	}
	return LoginResult{Token: token, User: user, IsNewUser: true}, nil
}

// Authenticate 中间件调用：解析 JWT 并回查用户，保证撤号/删人立即失效。
func (s *Service) Authenticate(ctx context.Context, token string) (User, error) {
	claims, err := Parse(s.secret, token, time.Now())
	if err != nil {
		return User{}, err
	}
	id, err := parseUserID(claims.Subject)
	if err != nil {
		return User{}, ErrMalformedToken
	}
	return s.store.GetByID(ctx, id)
}
