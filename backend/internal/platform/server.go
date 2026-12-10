package platform

import (
	"encoding/json"
	"errors"
	"net/http"

	"github.com/pipip677/shenmu-jiuju/internal/apperr"
	"github.com/pipip677/shenmu-jiuju/internal/auth"
)

// Server platform 房间生命周期 HTTP 层。
type Server struct {
	svc *Service
}

func NewServer(svc *Service) *Server {
	return &Server{svc: svc}
}

// RegisterRoutes 由统一入口 main.go 调用，挂在鉴权中间件之后。
func (s *Server) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("POST /v1/rooms", s.handleCreate())
	mux.Handle("GET /v1/rooms/{code}", s.handleSnapshot())
	mux.Handle("POST /v1/rooms/{code}/join", s.handleJoin())
	mux.Handle("POST /v1/rooms/{code}/leave", s.handleLeave())
	mux.Handle("GET /v1/rooms/{code}/qrcode", s.handleQRCode())
}

type createRoomRequest struct {
	Settings RoomSettings `json:"settings"`
}

func (s *Server) handleCreate() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		var in createRoomRequest
		// 开房允许空 body（全默认设置），空 body 不视为错误。
		if req.ContentLength > 0 {
			if err := decodeBody(w, req, &in); err != nil {
				apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
				return
			}
		}
		snap, err := s.svc.CreateRoom(req.Context(), user.ID, in.Settings)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, snap)
	})
}

func (s *Server) handleSnapshot() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		snap, err := s.svc.SnapshotOf(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})
}

func (s *Server) handleJoin() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		snap, err := s.svc.Join(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})
}

func (s *Server) handleLeave() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		if err := s.svc.Leave(req.Context(), code, user.ID); err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrRoomNotFound):
		apperr.Write(w, apperr.ErrRoomNotFound)
	case errors.Is(err, ErrNotMember):
		apperr.Write(w, apperr.ErrForbidden)
	case errors.Is(err, ErrRoomFull):
		apperr.Write(w, apperr.ErrRoomFull)
	case errors.Is(err, ErrQRUnavailable):
		apperr.Write(w, &apperr.Error{Code: "QR_UNAVAILABLE", Message: "小程序码服务未配置"})
	default:
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	}
}

func (s *Server) handleQRCode() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		img, err := s.svc.RoomQRCode(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		// 微信 getwxacodeunlimit 固定返回 JPEG。
		w.Header().Set("Content-Type", "image/jpeg")
		w.Header().Set("Cache-Control", "private, max-age=86400")
		_, _ = w.Write(img)
	})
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
