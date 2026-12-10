// Package auth 平台鉴权层：微信 code2session 登录、JWT 签发校验、鉴权中间件。
// 分层（WORKFLOW 第 4 节）：jwt/domain 纯函数 → store → service → server。
package auth

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"errors"
	"strings"
	"time"
)

// 标准库手写 HS256 JWT，避免引入额外依赖；结构与 RFC 7519 对齐。

var (
	ErrMalformedToken = errors.New("token 格式非法")
	ErrBadSignature   = errors.New("token 签名不匹配")
	ErrTokenExpired   = errors.New("token 已过期")
)

type Claims struct {
	Subject   string `json:"sub"` // 用户 ID（字符串形式）
	IssuedAt  int64  `json:"iat"`
	ExpiresAt int64  `json:"exp"`
}

type jwtHeader struct {
	Alg string `json:"alg"`
	Typ string `json:"typ"`
}

func b64Encode(raw []byte) string {
	return base64.RawURLEncoding.EncodeToString(raw)
}

func b64Decode(s string) ([]byte, error) {
	return base64.RawURLEncoding.DecodeString(s)
}

// Sign 用 HS256 签发 token，ttl 决定过期时间，now 可注入便于测试。
func Sign(secret string, userID int64, ttl time.Duration, now time.Time) (string, error) {
	if secret == "" {
		return "", errors.New("JWT secret 不能为空")
	}
	header, err := json.Marshal(jwtHeader{Alg: "HS256", Typ: "JWT"})
	if err != nil {
		return "", err
	}
	claims, err := json.Marshal(Claims{
		Subject:   formatUserID(userID),
		IssuedAt:  now.Unix(),
		ExpiresAt: now.Add(ttl).Unix(),
	})
	if err != nil {
		return "", err
	}
	signingInput := b64Encode(header) + "." + b64Encode(claims)
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	signature := b64Encode(mac.Sum(nil))
	return signingInput + "." + signature, nil
}

// Parse 校验签名与有效期并返回 Claims；now 可注入。
func Parse(secret, token string, now time.Time) (Claims, error) {
	parts := strings.Split(token, ".")
	if len(parts) != 3 {
		return Claims{}, ErrMalformedToken
	}
	signingInput := parts[0] + "." + parts[1]
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write([]byte(signingInput))
	wantSig := b64Encode(mac.Sum(nil))
	if !hmac.Equal([]byte(wantSig), []byte(parts[2])) {
		return Claims{}, ErrBadSignature
	}
	raw, err := b64Decode(parts[1])
	if err != nil {
		return Claims{}, ErrMalformedToken
	}
	var claims Claims
	if err := json.Unmarshal(raw, &claims); err != nil {
		return Claims{}, ErrMalformedToken
	}
	if now.Unix() >= claims.ExpiresAt {
		return Claims{}, ErrTokenExpired
	}
	return claims, nil
}
