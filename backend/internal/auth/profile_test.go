package auth

import (
	"bytes"
	"context"
	"encoding/json"
	"image"
	"image/jpeg"
	"image/png"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"sync"
	"testing"
)

func profileMux(t *testing.T) (*http.ServeMux, *Service) {
	t.Helper()
	srv, svc := newTestServer(t, true)
	avatars, err := NewAvatarStore(t.TempDir(), "https://example.com/api")
	if err != nil {
		t.Fatal(err)
	}
	svc.WithAvatars(avatars)
	mux, protected := http.NewServeMux(), http.NewServeMux()
	srv.RegisterRoutes(mux)
	srv.RegisterProfileRoutes(protected)
	mux.Handle("/v1/me", srv.Middleware(protected))
	mux.Handle("/v1/me/", srv.Middleware(protected))
	return mux, svc
}

func avatarRequest(t *testing.T, data []byte, token string) *http.Request {
	t.Helper()
	var body bytes.Buffer
	writer := multipart.NewWriter(&body)
	file, err := writer.CreateFormFile("file", "untrusted.gif")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := file.Write(data); err != nil {
		t.Fatal(err)
	}
	if err := writer.Close(); err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodPost, "/v1/me/avatar", &body)
	req.Header.Set("Content-Type", writer.FormDataContentType())
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	return req
}

// TestProfile_PersistentAvatar 测试目的：验证 code 登录、头像落盘、资料保存与再次登录共用同一身份
// 基本验证逻辑：用本地 SQLite 和临时目录完成 HTTP 上传，并重建文件存储验证公开图片仍能读取
func TestProfile_PersistentAvatar(t *testing.T) {
	ctx := context.Background()
	mux, svc := profileMux(t)
	first, err := svc.LoginByCode(ctx, "first-code", "", "wxfile://temporary")
	if err != nil {
		t.Fatal(err)
	}
	if first.User.AvatarURL != "" {
		t.Fatal("不得保存旧登录字段里的临时路径")
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	// 上传只保存文件，不提前改变 users 里的头像
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, avatarRequest(t, pngData.Bytes(), first.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("上传失败 %d: %s", rec.Code, rec.Body.String())
	}
	var uploaded struct {
		AvatarURL string `json:"avatarUrl"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(uploaded.AvatarURL, "https://example.com/api/v1/avatars/") {
		t.Fatal(uploaded.AvatarURL)
	}
	unchanged, err := svc.Authenticate(ctx, first.Token)
	if err != nil || unchanged.AvatarURL != "" {
		t.Fatalf("上传不应提前写资料: %+v %v", unchanged, err)
	}
	body, _ := json.Marshal(map[string]any{"nickname": "  神木好友  ", "avatarUrl": uploaded.AvatarURL, "userId": 999})
	req := httptest.NewRequest(http.MethodPut, "/v1/me", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+first.Token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("资料保存失败: %s", rec.Body.String())
	}
	// 不传资料的重复微信登录必须保留昵称、头像和用户 ID
	second, err := svc.LoginByCode(ctx, "second-code", "", "")
	if err != nil || second.IsNewUser || second.User.ID != first.User.ID || second.User.Nickname != "神木好友" || second.User.AvatarURL != uploaded.AvatarURL {
		t.Fatalf("重复登录覆盖资料或身份: %+v %v", second, err)
	}
	if strings.Contains(rec.Body.String(), "openid") || strings.Contains(rec.Body.String(), "session_key") {
		t.Fatal("不得向前端下发微信身份凭证")
	}
	// 重建存储实例模拟服务重启；公开图片读取无需 JWT
	reopened, err := NewAvatarStore(svc.avatars.dir, "https://example.com/api")
	if err != nil {
		t.Fatal(err)
	}
	svc.WithAvatars(reopened)
	u, _ := url.Parse(uploaded.AvatarURL)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, strings.TrimPrefix(u.Path, "/api"), nil))
	if rec.Code != http.StatusOK || rec.Header().Get("Content-Type") != "image/png" {
		t.Fatalf("持久头像读取失败: %d %s", rec.Code, rec.Body.String())
	}
	if _, err := png.Decode(rec.Body); err != nil {
		t.Fatal(err)
	}
	// 仅改名保留头像；显式空字符串可以移除头像
	if user, err := svc.UpdateProfile(ctx, first.User.ID, "新昵称", nil); err != nil || user.AvatarURL != uploaded.AvatarURL {
		t.Fatalf("改名未保留头像: %+v %v", user, err)
	}
	empty := ""
	if user, err := svc.UpdateProfile(ctx, first.User.ID, "新昵称", &empty); err != nil || user.AvatarURL != "" {
		t.Fatalf("清除头像失败: %+v %v", user, err)
	}
}

// TestProfileCompleted 测试目的：锁定资料完善度的唯一判定规则
// 基本验证逻辑：头像与自定义昵称缺一不可，系统默认昵称「成员」不算用户资料
func TestProfileCompleted(t *testing.T) {
	for _, tc := range []struct {
		name     string
		nickname string
		avatar   string
		want     bool
	}{
		{"全新微信用户", "成员", "", false},
		{"只有自定义昵称", "神木好友", "", false},
		{"只有头像", "成员", "https://example.com/a.png", false},
		{"昵称头像齐全", "神木好友", "https://example.com/a.png", true},
		{"自定义昵称撞默认值", "成员", "https://example.com/a.png", false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			if got := profileCompleted(tc.nickname, tc.avatar); got != tc.want {
				t.Fatalf("profileCompleted(%q, %q) = %v，want %v", tc.nickname, tc.avatar, got, tc.want)
			}
		})
	}
}

// TestProfile_CompletionFlag 测试目的：验证 profileCompleted 派生标记随资料完善状态翻转并随 JSON 下发
// 基本验证逻辑：新用户默认未完善，补齐头像与自定义昵称后为 true，清除头像或临时账号均回落 false
func TestProfile_CompletionFlag(t *testing.T) {
	ctx := context.Background()
	mux, svc := profileMux(t)

	login, err := svc.LoginByCode(ctx, "completion-code", "", "")
	if err != nil {
		t.Fatal(err)
	}
	if login.User.ProfileCompleted {
		t.Fatal("微信新用户只有默认昵称，不应判定为资料已完善")
	}

	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewNRGBA(image.Rect(0, 0, 4, 4))); err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	mux.ServeHTTP(rec, avatarRequest(t, pngData.Bytes(), login.Token))
	if rec.Code != http.StatusOK {
		t.Fatalf("上传失败 %d: %s", rec.Code, rec.Body.String())
	}
	var uploaded struct {
		AvatarURL string `json:"avatarUrl"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &uploaded); err != nil {
		t.Fatal(err)
	}

	body, _ := json.Marshal(map[string]any{"nickname": "神木好友", "avatarUrl": uploaded.AvatarURL})
	req := httptest.NewRequest(http.MethodPut, "/v1/me", bytes.NewReader(body))
	req.Header.Set("Authorization", "Bearer "+login.Token)
	rec = httptest.NewRecorder()
	mux.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("资料保存失败: %s", rec.Body.String())
	}
	var saved struct {
		ProfileCompleted bool   `json:"profileCompleted"`
		Nickname         string `json:"nickname"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &saved); err != nil {
		t.Fatal(err)
	}
	if !saved.ProfileCompleted || saved.Nickname != "神木好友" {
		t.Fatalf("资料完善标记错误: %+v", saved)
	}

	empty := ""
	user, err := svc.UpdateProfile(ctx, login.User.ID, "神木好友", &empty)
	if err != nil || user.ProfileCompleted {
		t.Fatalf("清除头像后应回落未完善: %+v %v", user, err)
	}

	temp, err := svc.DevLogin(ctx, "临时来客")
	if err != nil || temp.User.ProfileCompleted {
		t.Fatalf("H5 临时账号有昵称无头像，不应判定已完善: %+v %v", temp, err)
	}
}

// TestProfile_RejectInvalidAndForeignData 测试目的：验证上传和资料修改受身份、图片格式、大小与所有权约束
// 基本验证逻辑：逐个发送非法请求并确认原用户资料没有被改写
func TestProfile_RejectInvalidAndForeignData(t *testing.T) {
	mux, svc := profileMux(t)
	ctx := context.Background()
	owner, err := svc.DevLogin(ctx, "原资料")
	if err != nil {
		t.Fatal(err)
	}
	other, err := svc.DevLogin(ctx, "另一个用户")
	if err != nil {
		t.Fatal(err)
	}
	var pngData bytes.Buffer
	if err := png.Encode(&pngData, image.NewNRGBA(image.Rect(0, 0, 2, 2))); err != nil {
		t.Fatal(err)
	}
	foreignURL, err := svc.UploadAvatar(ctx, other.User.ID, &pngData)
	if err != nil {
		t.Fatal(err)
	}
	// 无登录、伪图片、文件超限和超大画布均应拒绝
	var tooWide bytes.Buffer
	if err := png.Encode(&tooWide, image.NewNRGBA(image.Rect(0, 0, 4097, 1))); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		name   string
		data   []byte
		token  string
		status int
	}{
		{"unauthorized", []byte("x"), "", 401},
		{"fake-image", []byte("<svg>unsafe</svg>"), owner.Token, 400},
		{"oversize", bytes.Repeat([]byte("x"), MaxAvatarBytes+1), owner.Token, 400},
		{"dimensions", tooWide.Bytes(), owner.Token, 400},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := httptest.NewRecorder()
			mux.ServeHTTP(rec, avatarRequest(t, tc.data, tc.token))
			if rec.Code != tc.status {
				t.Fatalf("状态码=%d body=%s", rec.Code, rec.Body.String())
			}
		})
	}
	// 临时路径、外部 URL、其他用户的文件、空白或超长昵称不得入库
	for _, body := range []string{
		`{"nickname":"改名","avatarUrl":"wxfile://tmp/a"}`,
		`{"nickname":"改名","avatarUrl":"https://external.example/avatar.jpg"}`,
		`{"nickname":"改名","avatarUrl":"` + foreignURL + `"}`,
		`{"nickname":"  "}`,
		`{"nickname":"` + strings.Repeat("字", 25) + `"}`,
	} {
		req := httptest.NewRequest(http.MethodPut, "/v1/me", strings.NewReader(body))
		req.Header.Set("Authorization", "Bearer "+owner.Token)
		rec := httptest.NewRecorder()
		mux.ServeHTTP(rec, req)
		if rec.Code != 400 {
			t.Fatalf("非法资料未拒绝: %d %s", rec.Code, rec.Body.String())
		}
	}
	user, err := svc.Authenticate(ctx, owner.Token)
	if err != nil || user.Nickname != "原资料" || user.AvatarURL != "" {
		t.Fatalf("失败请求污染资料: %+v %v", user, err)
	}
}

// TestAvatarStore_JPEGAndPaths 测试目的：验证真实 JPEG 可上传且文件路径不能越界
// 基本验证逻辑：重新编码 JPEG 后验证所有权，并拒绝非法文件名与公开 URL 配置
func TestAvatarStore_JPEGAndPaths(t *testing.T) {
	store, err := NewAvatarStore(t.TempDir(), "https://example.com/api/")
	if err != nil {
		t.Fatal(err)
	}
	var data bytes.Buffer
	if err := jpeg.Encode(&data, image.NewRGBA(image.Rect(0, 0, 2, 2)), nil); err != nil {
		t.Fatal(err)
	}
	avatarURL, err := store.Save(12, &data)
	if err != nil || !strings.HasSuffix(avatarURL, ".jpg") || !store.Owns(12, avatarURL) || store.Owns(1, avatarURL) {
		t.Fatalf("JPEG/归属错误: %s %v", avatarURL, err)
	}
	// 非法路径不能被解析成磁盘路径
	for _, name := range []string{"../app.db", "app.db", "1-a.png", "/etc/passwd"} {
		if _, ok := store.Path(name); ok {
			t.Fatalf("允许非法路径: %s", name)
		}
	}
	for _, publicURL := range []string{"/api", "file:///tmp", "https://example.com/api?q=1"} {
		if _, err := NewAvatarStore(t.TempDir(), publicURL); err == nil {
			t.Fatalf("接受非法公开地址: %s", publicURL)
		}
	}
}

// TestStore_ConcurrentWechatIdentity 测试目的：验证并发首次登录不会生成重复身份或唯一键错误
// 基本验证逻辑：同时按同一 openid 建号，所有调用都必须返回同一用户
func TestStore_ConcurrentWechatIdentity(t *testing.T) {
	svc, _ := newTestService(t, false)
	var wg sync.WaitGroup
	ids := make(chan int64, 8)
	errs := make(chan error, 8)
	// 直接覆盖 SQL 并发语义，避免测试桩记录 code 的字段发生竞争
	for i := 0; i < 8; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			u, _, err := svc.store.UpsertByOpenID(context.Background(), "same-openid", "", "")
			if err != nil {
				errs <- err
				return
			}
			ids <- u.ID
		}()
	}
	wg.Wait()
	close(ids)
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	var first int64
	for id := range ids {
		if first == 0 {
			first = id
		}
		if id != first {
			t.Fatalf("并发生成不同身份: %d/%d", first, id)
		}
	}
}
