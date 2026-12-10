package platform

import (
	"context"
	"errors"
	"testing"
)

// stubQr 记录调用次数，验证 service 层缓存是否生效。
type stubQr struct {
	calls   int
	lastScene string
	img     []byte
	err     error
}

func (s *stubQr) GetUnlimited(_ context.Context, scene, _ string) ([]byte, error) {
	s.calls++
	s.lastScene = scene
	return s.img, s.err
}

func TestRoomQRCodeCachingAndPermission(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, memberID := setup(t, 50)
	qr := &stubQr{img: []byte("FAKE-JPEG-BYTES")}
	svc.WithWxacode(qr, "pages/room/join")

	snap, err := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if err != nil {
		t.Fatal(err)
	}
	code := snap.Room.Code
	if _, err := svc.Join(ctx, code, memberID); err != nil {
		t.Fatal(err)
	}

	// 成员首次请求：调微信生成，scene 带房号。
	img, err := svc.RoomQRCode(ctx, code, memberID)
	if err != nil {
		t.Fatal(err)
	}
	if string(img) != "FAKE-JPEG-BYTES" || qr.calls != 1 || qr.lastScene != "room="+code {
		t.Fatalf("首次生成异常: img=%q calls=%d scene=%q", img, qr.calls, qr.lastScene)
	}

	// 第二次：命中缓存，client 不应再被调用。
	if _, err := svc.RoomQRCode(ctx, code, ownerID); err != nil {
		t.Fatal(err)
	}
	if qr.calls != 1 {
		t.Fatalf("二次请求应命中缓存，client 实际调用 %d 次", qr.calls)
	}
}

func TestRoomQRCodeRejectsOutsiderAndClosedRoom(t *testing.T) {
	ctx := context.Background()
	svc, authStore, ownerID, _ := setup(t, 50)
	svc.WithWxacode(&stubQr{img: []byte("x")}, "pages/room/join")

	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	code := snap.Room.Code

	outsider, _ := authStore.CreateTemp(ctx, "外人")
	if _, err := svc.RoomQRCode(ctx, code, outsider.ID); !errors.Is(err, ErrNotMember) {
		t.Fatalf("非成员取码应拒绝，实际 %v", err)
	}

	if err := svc.Leave(ctx, code, ownerID); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.RoomQRCode(ctx, code, ownerID); !errors.Is(err, ErrRoomNotFound) {
		t.Fatalf("关房后取码应报 ErrRoomNotFound，实际 %v", err)
	}
}

func TestRoomQRCodeUnavailableWhenNotConfigured(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if _, err := svc.RoomQRCode(ctx, snap.Room.Code, ownerID); !errors.Is(err, ErrQRUnavailable) {
		t.Fatalf("未配置 client 应报 ErrQRUnavailable，实际 %v", err)
	}
}

func TestRoomQRCodePropagatesClientError(t *testing.T) {
	ctx := context.Background()
	svc, _, ownerID, _ := setup(t, 50)
	wantErr := errors.New("微信限流")
	svc.WithWxacode(&stubQr{err: wantErr}, "pages/room/join")
	snap, _ := svc.CreateRoom(ctx, ownerID, CreateRoomParams{Settings: RoomSettings{}})
	if _, err := svc.RoomQRCode(ctx, snap.Room.Code, ownerID); !errors.Is(err, wantErr) {
		t.Fatalf("client 错误应透传，实际 %v", err)
	}
}
