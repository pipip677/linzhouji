package drink

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/platform"
	"github.com/pipip677/linzhouji/internal/storage"
)

type httpFixture struct {
	mux        *http.ServeMux
	ownerToken string
	userToken  string
	code       string
	memberID   int64
}

func newHTTPFixture(t *testing.T) httpFixture {
	t.Helper()
	ctx := context.Background()
	db, err := storage.Open(ctx, ":memory:")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = db.Close() })

	platformStore := platform.NewStore(db)
	mods := []modules.Module{New(db, platformStore)}
	if err := storage.Migrate(ctx, db, mods); err != nil {
		t.Fatal(err)
	}

	authSvc := auth.NewService(auth.NewStore(db), &httpStubWx{}, "secret", time.Hour, true)
	authSrv := auth.NewServer(authSvc)
	roomSvc := platform.NewService(platformStore, 50)
	drinkSvc := NewService(db, NewStore(db), platformStore)

	owner, err := authSvc.DevLogin(ctx, "房主")
	if err != nil {
		t.Fatal(err)
	}
	member, err := authSvc.DevLogin(ctx, "酒友")
	if err != nil {
		t.Fatal(err)
	}
	snap, err := roomSvc.CreateRoom(ctx, owner.User.ID, platform.CreateRoomParams{
		Settings: platform.RoomSettings{BottleSize: 20, UnitName: "个", AllowDebt: true},
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := roomSvc.Join(ctx, snap.Room.Code, member.User.ID); err != nil {
		t.Fatal(err)
	}

	protected := http.NewServeMux()
	NewServer(drinkSvc).RegisterRoutes(protected)

	mux := http.NewServeMux()
	authSrv.RegisterRoutes(mux)
	guarded := authSrv.Middleware(protected)
	mux.Handle("/v1/rooms/", guarded)
	mux.Handle("/v1/me/", guarded)

	return httpFixture{
		mux: mux, ownerToken: owner.Token, userToken: member.Token,
		code: snap.Room.Code, memberID: member.User.ID,
	}
}

type httpStubWx struct{}

func (httpStubWx) Code2Session(context.Context, string) (auth.WxSession, error) {
	return auth.WxSession{OpenID: "http-drink-openid"}, nil
}

func req(t *testing.T, env httpFixture, method, path, token, body string) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		r.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	env.mux.ServeHTTP(rec, r)
	return rec
}

func TestHTTPScoreByOwner(t *testing.T) {
	env := newHTTPFixture(t)
	body := `{"targetUserId":` + strconv.FormatInt(env.memberID, 10) + `,"delta":23,"remark":"开场"}`
	rec := req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records", env.ownerToken, body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("记分应 201，实际 %d: %s", rec.Code, rec.Body.String())
	}
	var record Record
	_ = json.Unmarshal(rec.Body.Bytes(), &record)
	if record.Delta != 23 || record.TargetNickname != "酒友" {
		t.Fatalf("流水响应异常: %+v", record)
	}

	// 记分板。
	rec = req(t, env, http.MethodGet, "/v1/rooms/"+env.code+"/drink/scoreboard", env.userToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("记分板应 200，实际 %d", rec.Code)
	}
	var view ScoreView
	_ = json.Unmarshal(rec.Body.Bytes(), &view)
	if len(view.Members) != 2 {
		t.Fatalf("应含 2 名成员，实际 %d", len(view.Members))
	}
}

func TestHTTPMemberForbidden(t *testing.T) {
	env := newHTTPFixture(t)
	body := `{"targetUserId":` + strconv.FormatInt(env.memberID, 10) + `,"delta":1}`
	rec := req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records", env.userToken, body)
	if rec.Code != http.StatusForbidden {
		t.Fatalf("成员记分录应 403，实际 %d", rec.Code)
	}
}

func TestHTTPBadDelta(t *testing.T) {
	env := newHTTPFixture(t)
	body := `{"targetUserId":` + strconv.FormatInt(env.memberID, 10) + `,"delta":0}`
	rec := req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records", env.ownerToken, body)
	if rec.Code != http.StatusUnprocessableEntity {
		t.Fatalf("delta=0 应 422，实际 %d", rec.Code)
	}
}

func TestHTTPUnauthorized(t *testing.T) {
	env := newHTTPFixture(t)
	rec := req(t, env, http.MethodGet, "/v1/rooms/"+env.code+"/drink/scoreboard", "", "")
	if rec.Code != http.StatusUnauthorized {
		t.Fatalf("无 token 应 401，实际 %d", rec.Code)
	}
}

func TestHTTPRevokeFlow(t *testing.T) {
	env := newHTTPFixture(t)
	// 先记一笔。
	body := `{"targetUserId":` + strconv.FormatInt(env.memberID, 10) + `,"delta":10}`
	rec := req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records", env.ownerToken, body)
	var record Record
	_ = json.Unmarshal(rec.Body.Bytes(), &record)

	// 成员撤销被拒。
	rec = req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records/"+strconv.FormatInt(record.ID, 10)+"/revoke", env.userToken, "")
	if rec.Code != http.StatusForbidden {
		t.Fatalf("成员撤销应 403，实际 %d", rec.Code)
	}
	// 房主撤销成功 204。
	rec = req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records/"+strconv.FormatInt(record.ID, 10)+"/revoke", env.ownerToken, "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("房主撤销应 204，实际 %d: %s", rec.Code, rec.Body.String())
	}
	// 重复撤销报错。
	rec = req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records/"+strconv.FormatInt(record.ID, 10)+"/revoke", env.ownerToken, "")
	if rec.Code < 400 {
		t.Fatalf("重复撤销应失败，实际 %d", rec.Code)
	}
}

func TestHTTPRecordsPagination(t *testing.T) {
	env := newHTTPFixture(t)
	for i := 0; i < 3; i++ {
		body := `{"targetUserId":` + strconv.FormatInt(env.memberID, 10) + `,"delta":1}`
		if rec := req(t, env, http.MethodPost, "/v1/rooms/"+env.code+"/drink/records", env.ownerToken, body); rec.Code != http.StatusCreated {
			t.Fatalf("记分失败: %d", rec.Code)
		}
	}
	rec := req(t, env, http.MethodGet, "/v1/rooms/"+env.code+"/drink/records?limit=2", env.userToken, "")
	if rec.Code != http.StatusOK {
		t.Fatalf("流水列表应 200，实际 %d", rec.Code)
	}
	var resp recordsResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &resp)
	if len(resp.Records) != 2 || resp.NextCursor == 0 {
		t.Fatalf("分页异常: %d 条 cursor=%d", len(resp.Records), resp.NextCursor)
	}
}
