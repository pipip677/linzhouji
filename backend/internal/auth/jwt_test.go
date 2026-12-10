package auth

import (
	"strings"
	"testing"
	"time"
)

func TestSignAndParse(t *testing.T) {
	now := time.Date(2026, 12, 10, 12, 0, 0, 0, time.UTC)
	token, err := Sign("secret-123", 42, time.Hour, now)
	if err != nil {
		t.Fatal(err)
	}
	if len(strings.Split(token, ".")) != 3 {
		t.Fatalf("token 应为三段式，实际 %s", token)
	}

	claims, err := Parse("secret-123", token, now.Add(time.Minute))
	if err != nil {
		t.Fatalf("合法 token 解析失败: %v", err)
	}
	if claims.Subject != "42" {
		t.Fatalf("sub 应为 42，实际 %s", claims.Subject)
	}
	if claims.ExpiresAt != now.Add(time.Hour).Unix() {
		t.Fatal("过期时间不匹配")
	}
}

func TestParseRejectsBadSignature(t *testing.T) {
	now := time.Now()
	token, _ := Sign("right-secret", 1, time.Hour, now)
	if _, err := Parse("wrong-secret", token, now); err != ErrBadSignature {
		t.Fatalf("错误密钥应返回 ErrBadSignature，实际 %v", err)
	}
}

func TestParseRejectsExpired(t *testing.T) {
	now := time.Now()
	token, _ := Sign("s", 1, time.Minute, now)
	if _, err := Parse("s", token, now.Add(2*time.Minute)); err != ErrTokenExpired {
		t.Fatalf("过期 token 应返回 ErrTokenExpired，实际 %v", err)
	}
}

func TestParseRejectsMalformed(t *testing.T) {
	for _, token := range []string{"", "abc", "a.b", "a.b.c.d", "not-a-jwt"} {
		if _, err := Parse("s", token, time.Now()); err != ErrMalformedToken {
			t.Fatalf("非法 token %q 应返回 ErrMalformedToken，实际 %v", token, err)
		}
	}
}

func TestSignRejectsEmptySecret(t *testing.T) {
	if _, err := Sign("", 1, time.Hour, time.Now()); err == nil {
		t.Fatal("空 secret 应报错")
	}
}
