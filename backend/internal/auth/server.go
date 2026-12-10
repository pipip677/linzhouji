package auth

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"github.com/pipip677/linzhouji/internal/apperr"
)

// Server auth 模块 HTTP 层：只做请求解析、调 service、统一响应，
// 不写业务规则与 SQL（WORKFLOW 第 4 节分层约束）。
type Server struct {
	svc *Service
}

func NewServer(svc *Service) *Server {
	return &Server{svc: svc}
}

type ctxKey string

const currentUserKey ctxKey = "auth.current_user"

// RegisterRoutes 在统一入口（cmd/linzhouji/main.go）调用，本包不自建 mux/端口。
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/auth/wx-login", s.handleWxLogin())
	mux.Handle("POST /v1/auth/dev-login", s.handleDevLogin())
}

type wxLoginRequest struct {
	Code      string `json:"code"`
	Nickname  string `json:"nickname"`
	AvatarURL string `json:"avatarUrl"`
}

type devLoginRequest struct {
	Nickname string `json:"nickname"`
}

func (s *Server) handleWxLogin() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in wxLoginRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		if strings.TrimSpace(in.Code) == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "code 不能为空"})
			return
		}
		result, err := s.svc.LoginByCode(req.Context(), in.Code, in.Nickname, in.AvatarURL)
		if err != nil {
			if errors.Is(err, ErrEmptyCode) {
				apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
				return
			}
			// 微信侧失败（code 失效/配置错误等）对客户端返回 401 语义。
			apperr.Write(w, &apperr.Error{
				Code: "WX_LOGIN_FAILED",
				Message: apperr.ErrWxLoginFailed.Message + "：" + err.Error(),
			})
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
}

func (s *Server) handleDevLogin() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in devLoginRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		result, err := s.svc.DevLogin(req.Context(), in.Nickname)
		if err != nil {
			// 未开启 dev login 时隐藏端点语义，返回 404。
			apperr.Write(w, apperr.ErrNotFound)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
}

// Middleware 校验 Authorization: Bearer <token>，把 User 注入 context。
func (s *Server) Middleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		token := bearerToken(req.Header.Get("Authorization"))
		if token == "" {
			apperr.Write(w, apperr.ErrUnauthorized)
			return
		}
		user, err := s.svc.Authenticate(req.Context(), token)
		if err != nil {
			apperr.Write(w, apperr.ErrUnauthorized)
			return
		}
		ctx := context.WithValue(req.Context(), currentUserKey, user)
		next.ServeHTTP(w, req.WithContext(ctx))
	})
}

// CurrentUser 从请求 context 取登录用户，未经过中间件时 ok=false。
func CurrentUser(ctx context.Context) (User, bool) {
	u, ok := ctx.Value(currentUserKey).(User)
	return u, ok
}

// MustCurrentUser 供已挂中间件的路由使用，取不到直接给零值（中间件已拦未登录）。
func MustCurrentUser(ctx context.Context) User {
	u, _ := CurrentUser(ctx)
	return u
}

func bearerToken(header string) string {
	const prefix = "Bearer "
	if len(header) <= len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return ""
	}
	return strings.TrimSpace(header[len(prefix):])
}

func decodeBody(w http.ResponseWriter, req *http.Request, dst any) error {
	defer req.Body.Close()
	dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<16))
	return dec.Decode(dst)
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}
