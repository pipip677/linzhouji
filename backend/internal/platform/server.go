package platform

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/pipip677/linzhouji/internal/apperr"
	"github.com/pipip677/linzhouji/internal/auth"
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
	mux.Handle("POST /v1/rooms/{code}/close", s.handleClose())
	mux.Handle("POST /v1/rooms/{code}/next", s.handleNextRoom())
	mux.Handle("GET /v1/me/rooms", s.handleMyRooms())
	mux.Handle("GET /v1/rooms/{code}", s.handleSnapshot())
	mux.Handle("POST /v1/rooms/{code}/join", s.handleJoin())
	mux.Handle("POST /v1/rooms/{code}/guests", s.handleAddGuest())
	mux.Handle("POST /v1/rooms/{code}/leave", s.handleLeave())
	mux.Handle("GET /v1/rooms/{code}/qrcode", s.handleQRCode())
	mux.Handle("PUT /v1/rooms/{code}/location", s.handleUpdateLocation())
	mux.Handle("PUT /v1/rooms/{code}/settings", s.handleUpdateSettings())
	mux.Handle("GET /v1/rooms/{code}/share", s.handleShare())
}

type createRoomRequest struct {
	Settings         RoomSettings `json:"settings"`
	Location         Location     `json:"location"`
	PreviousRoomCode string       `json:"previousRoomCode"`
}

type addGuestRequest struct {
	Nickname string `json:"nickname"`
}

type updateLocationRequest struct {
	Location Location `json:"location"`
}

type myRoomsResponse struct {
	Rooms      []RoomSummary `json:"rooms"`
	NextCursor int64         `json:"nextCursor"`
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
		snap, err := s.svc.CreateRoom(req.Context(), user.ID, CreateRoomParams{
			PreviousRoomCode: in.PreviousRoomCode,
			Settings:         in.Settings,
			Location:         in.Location,
		})
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, snap)
	})
}

func (s *Server) handleClose() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, apperr.ErrBadRequest)
			return
		}
		user := auth.MustCurrentUser(req.Context())
		err := s.svc.Close(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Server) handleNextRoom() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, apperr.ErrBadRequest)
			return
		}
		user := auth.MustCurrentUser(req.Context())
		snapshot, err := s.svc.NextRoom(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, snapshot)
	})
}

func (s *Server) handleAddGuest() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		var in addGuestRequest
		err := decodeBody(w, req, &in)
		if err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		member, err := s.svc.AddGuest(req.Context(), code, user.ID, in.Nickname)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, member)
	})
}

func (s *Server) handleMyRooms() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		status := req.URL.Query().Get("status")
		cursor := parseCursor(req.URL.Query().Get("cursor"))
		limit := parseLimit(req.URL.Query().Get("limit"))
		rooms, next, err := s.svc.ListMyRooms(req.Context(), user.ID, status, cursor, limit)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, myRoomsResponse{Rooms: rooms, NextCursor: next})
	})
}

func (s *Server) handleUpdateSettings() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, apperr.ErrBadRequest)
			return
		}
		var in struct {
			Settings SettingsPatch `json:"settings"`
		}
		defer req.Body.Close()
		dec := json.NewDecoder(http.MaxBytesReader(w, req.Body, 1<<16))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请提交合法的房间设置"})
			return
		}
		if err := dec.Decode(&struct{}{}); err != io.EOF {
			apperr.Write(w, apperr.ErrBadRequest)
			return
		}
		snap, err := s.svc.UpdateSettings(req.Context(), code, auth.MustCurrentUser(req.Context()).ID, in.Settings)
		if err != nil {
			switch {
			case errors.Is(err, ErrInvalidSettings):
				apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
			case errors.Is(err, ErrRoomNotFound), errors.Is(err, ErrForbidden), errors.Is(err, ErrNotMember):
				writeServiceError(w, err)
			default:
				apperr.Write(w, apperr.ErrInternal)
			}
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})
}

func (s *Server) handleUpdateLocation() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		var in updateLocationRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		snap, err := s.svc.UpdateLocation(req.Context(), code, user.ID, in.Location)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, snap)
	})
}

func (s *Server) handleShare() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		info, err := s.svc.ShareInfo(req.Context(), code, user.ID)
		if err != nil {
			writeServiceError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, info)
	})
}

func parseCursor(raw string) int64 {
	var n int64
	if raw != "" {
		n, _ = strconv.ParseInt(raw, 10, 64)
	}
	if n < 0 {
		return 0
	}
	return n
}

func parseLimit(raw string) int {
	var n int
	if raw != "" {
		n, _ = strconv.Atoi(raw)
	}
	if n <= 0 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return n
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
	case errors.Is(err, ErrForbidden):
		apperr.Write(w, apperr.ErrForbidden)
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
