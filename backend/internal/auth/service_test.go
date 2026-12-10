package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/pipip677/shenmu-jiuju/internal/storage"
)

// stubWxClient 测试桩，不发真实网络请求。
type stubWxClient struct {
	session WxSession
	err     error
	gotCode string
}

func (s *stubWxClient) Code2Session(_ context.Context, code string) (WxSession, error) {
	s.gotCode = code
	return s.session, s.err
}

func newTestService(t *testing.T, devLogin bool) (*Service, *stubWxClient) {
	t.Helper()
	ctx := context.Background()
	// 每个测试独立内存库，平台迁移由 storage 统一执行。
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })
	if err := storage.Migrate(ctx, db, nil); err != nil {
		t.Fatal(err)
	}
	stub := &stubWxClient{session: WxSession{OpenID: "openid-test-1"}}
	svc := NewService(NewStore(db), stub, "test-secret", time.Hour, devLogin)
	return svc, stub
}

func TestLoginByCodeCreatesThenReusesUser(t *testing.T) {
	ctx := context.Background()
	svc, stub := newTestService(t, false)

	first, err := svc.LoginByCode(ctx, "code-1", "张三", "https://example.com/a.png")
	if err != nil {
		t.Fatal(err)
	}
	if !first.IsNewUser || first.User.OpenID != "openid-test-1" || first.Token == "" {
		t.Fatalf("首次登录结果异常: %+v", first)
	}
	if stub.gotCode != "code-1" {
		t.Fatalf("微信 client 收到的 code 错误: %s", stub.gotCode)
	}

	// 同 openid 再次登录：复用用户、非新建、昵称更新。
	second, err := svc.LoginByCode(ctx, "code-2", "张三改名", "")
	if err != nil {
		t.Fatal(err)
	}
	if second.IsNewUser {
		t.Fatal("同 openid 第二次登录不应是新用户")
	}
	if second.User.ID != first.User.ID {
		t.Fatalf("用户 ID 应复用，first=%d second=%d", first.User.ID, second.User.ID)
	}
	if second.User.Nickname != "张三改名" {
		t.Fatalf("昵称未更新: %s", second.User.Nickname)
	}
}

func TestLoginByCodeEmptyCode(t *testing.T) {
	svc, _ := newTestService(t, false)
	if _, err := svc.LoginByCode(context.Background(), "  ", "", ""); !errors.Is(err, ErrEmptyCode) {
		t.Fatalf("空 code 应报 ErrEmptyCode，实际 %v", err)
	}
}

func TestLoginByCodeWxFailure(t *testing.T) {
	svc, _ := newTestService(t, false)
	svc.wx = &stubWxClient{err: errors.New("微信超时")}
	if _, err := svc.LoginByCode(context.Background(), "code", "", ""); err == nil {
		t.Fatal("微信失败应透传错误")
	}
}

func TestDefaultNickname(t *testing.T) {
	ctx := context.Background()
	svc, _ := newTestService(t, false)
	res, err := svc.LoginByCode(ctx, "code", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if res.User.Nickname != "酒友" {
		t.Fatalf("空昵称应给默认值，实际 %q", res.User.Nickname)
	}
}

func TestDevLogin(t *testing.T) {
	ctx := context.Background()

	// 未开启：拒绝。
	closed, _ := newTestService(t, false)
	if _, err := closed.DevLogin(ctx, "临时"); err == nil {
		t.Fatal("dev login 未开启时应拒绝")
	}

	// 开启：创建临时用户并签发 token。
	svc, _ := newTestService(t, true)
	res, err := svc.DevLogin(ctx, "李四")
	if err != nil {
		t.Fatal(err)
	}
	if !res.User.IsTemp || res.Token == "" {
		t.Fatalf("临时账号结果异常: %+v", res)
	}

	// token 能通过鉴权并回查到同一用户。
	user, err := svc.Authenticate(ctx, res.Token)
	if err != nil {
		t.Fatalf("临时账号 token 鉴权失败: %v", err)
	}
	if user.ID != res.User.ID {
		t.Fatal("鉴权回查用户不一致")
	}
}

func TestAuthenticateRejectsBadToken(t *testing.T) {
	svc, _ := newTestService(t, true)
	if _, err := svc.Authenticate(context.Background(), "garbage"); err == nil {
		t.Fatal("非法 token 应鉴权失败")
	}
}
