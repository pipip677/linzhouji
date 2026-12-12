package mahjong

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/pipip677/linzhouji/internal/apperr"
	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
)

// Server mahjong 模块 HTTP 层，挂在鉴权中间件之后。
type Server struct {
	svc   *Service
	users UserProvider
}

func NewServer(svc *Service, users UserProvider) *Server {
	return &Server{svc: svc, users: users}
}

// RegisterRoutes 统一在 /v1/mahjong 子树。
func (s *Server) RegisterRoutes(mux modules.Router) {
	mux.Handle("POST /v1/mahjong/rooms", s.handleCreate())
	mux.Handle("GET /v1/mahjong/rooms", s.handleMyRooms())
	mux.Handle("GET /v1/mahjong/rooms/{code}", s.handleGet())
	mux.Handle("POST /v1/mahjong/rooms/{code}/join", s.handleJoin())
	mux.Handle("POST /v1/mahjong/rooms/{code}/start", s.handleStart())
	mux.Handle("POST /v1/mahjong/rooms/{code}/transfers", s.handleGive())
	mux.Handle("POST /v1/mahjong/rooms/{code}/transfers/{id}/confirm", s.handleConfirm())
	mux.Handle("POST /v1/mahjong/rooms/{code}/transfers/{id}/reject", s.handleReject())
	mux.Handle("GET /v1/mahjong/rooms/{code}/transfers/pending", s.handlePending())
	mux.Handle("POST /v1/mahjong/rooms/{code}/transfers/{id}/reverse", s.handleReverse())
	mux.Handle("PUT /v1/mahjong/rooms/{code}/start-score", s.handleUpdateStart())
	mux.Handle("PUT /v1/mahjong/rooms/{code}/players/{uid}/nickname", s.handleRename())
	mux.Handle("DELETE /v1/mahjong/rooms/{code}/players/{uid}", s.handleKick())
	mux.Handle("POST /v1/mahjong/rooms/{code}/settlement/request", s.handleSettleRequest())
	mux.Handle("POST /v1/mahjong/rooms/{code}/settlement/confirm", s.handleSettleConfirm())
	mux.Handle("POST /v1/mahjong/rooms/{code}/settlement/cancel", s.handleSettleCancel())
	mux.Handle("POST /v1/mahjong/rooms/{code}/restart", s.handleRestart())
	mux.Handle("POST /v1/mahjong/rooms/{code}/leave", s.handleLeave())
	mux.Handle("GET /v1/mahjong/rooms/{code}/records", s.handleRecords())
}

type roomHistoryResponse struct {
	Rooms      []RoomHistory `json:"rooms"`
	NextCursor int64         `json:"nextCursor"`
}

func (s *Server) currentUser(req *http.Request) (UserInfo, error) {
	u := auth.MustCurrentUser(req.Context())
	return s.users.MahjongUser(req.Context(), u.ID)
}

type createRoomRequest struct {
	Capacity   int   `json:"capacity"`
	StartScore int64 `json:"startScore"`
}

func (s *Server) handleCreate() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me, err := s.currentUser(req)
		if err != nil {
			writeError(w, err)
			return
		}
		var in createRoomRequest
		if req.ContentLength > 0 {
			if err := decodeBody(w, req, &in); err != nil {
				apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
				return
			}
		}
		room, err := s.svc.CreateRoom(req.Context(), me, in.Capacity, in.StartScore)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, room)
	})
}

func (s *Server) handleMyRooms() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		cursor := parseInt64(req.URL.Query().Get("cursor"))
		limit := parseInt(req.URL.Query().Get("limit"))
		rooms, next, err := s.svc.ListMyRooms(req.Context(), me.ID, cursor, limit)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, roomHistoryResponse{Rooms: rooms, NextCursor: next})
	})
}

func (s *Server) handleJoin() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me, err := s.currentUser(req)
		if err != nil {
			writeError(w, err)
			return
		}
		code := req.PathValue("code")
		if !validCode(code) {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房号格式非法"})
			return
		}
		room, err := s.svc.Join(req.Context(), code, me)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleGet() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		code := req.PathValue("code")
		if !validCode(code) {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房号格式非法"})
			return
		}
		room, err := s.svc.Get(req.Context(), code, me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleStart() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		room, err := s.svc.Start(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

type giveRequest struct {
	FromUserID int64  `json:"fromUserId"`
	ToUserID   int64  `json:"toUserId"`
	Amount     int64  `json:"amount"`
	Type       string `json:"type"`
}

func (s *Server) handleGive() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		var in giveRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		me := auth.MustCurrentUser(req.Context())
		// 转分人只能是当前登录用户，客户端传的 fromUserId 不可信，防止替别人转分。
		if in.FromUserID != 0 && in.FromUserID != me.ID {
			apperr.Write(w, &apperr.Error{Code: "FORBIDDEN", Message: "只能用自己的分转给别人"})
			return
		}
		room, tr, err := s.svc.Give(req.Context(), req.PathValue("code"),
			me.ID, in.ToUserID, in.Amount, in.Type)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, map[string]any{"room": room, "transfer": tr})
	})
}

func (s *Server) handleReverse() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
		if err != nil || id <= 0 {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "流水 id 非法"})
			return
		}
		room, err := s.svc.Reverse(req.Context(), req.PathValue("code"), me.ID, id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

// parseTransferID 统一解析路径里的流水 id。
func parseTransferID(req *http.Request) (int64, bool) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		return 0, false
	}
	return id, true
}

func (s *Server) handleConfirm() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		id, ok := parseTransferID(req)
		if !ok {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "流水 id 非法"})
			return
		}
		room, tr, err := s.svc.Confirm(req.Context(), req.PathValue("code"), me.ID, id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"room": room, "transfer": tr})
	})
}

func (s *Server) handleReject() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		id, ok := parseTransferID(req)
		if !ok {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "流水 id 非法"})
			return
		}
		room, err := s.svc.Reject(req.Context(), req.PathValue("code"), me.ID, id)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handlePending() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		list, err := s.svc.ListPending(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"pending": list})
	})
}

type startScoreRequest struct {
	StartScore int64 `json:"startScore"`
}

func (s *Server) handleUpdateStart() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		var in startScoreRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		room, err := s.svc.UpdateStartScore(req.Context(), req.PathValue("code"), me.ID, in.StartScore)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

type renameRequest struct {
	Nickname string `json:"nickname"`
}

func (s *Server) handleRename() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		target, err := strconv.ParseInt(req.PathValue("uid"), 10, 64)
		if err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "用户 id 非法"})
			return
		}
		var in renameRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		room, err := s.svc.Rename(req.Context(), req.PathValue("code"), me.ID, target, in.Nickname)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleKick() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		target, err := strconv.ParseInt(req.PathValue("uid"), 10, 64)
		if err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "用户 id 非法"})
			return
		}
		room, err := s.svc.Kick(req.Context(), req.PathValue("code"), me.ID, target)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleSettleRequest() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		room, err := s.svc.RequestSettle(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleSettleConfirm() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		room, st, err := s.svc.ConfirmSettle(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"room": room, "settlement": st})
	})
}

func (s *Server) handleSettleCancel() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		room, err := s.svc.CancelSettle(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleRestart() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		room, err := s.svc.Restart(req.Context(), req.PathValue("code"), me.ID)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, room)
	})
}

func (s *Server) handleLeave() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		if _, err := s.svc.Leave(req.Context(), req.PathValue("code"), me.ID); err != nil {
			writeError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Server) handleRecords() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		me := auth.MustCurrentUser(req.Context())
		code := req.PathValue("code")
		limit := parseInt(req.URL.Query().Get("limit"))
		cursor := parseInt64(req.URL.Query().Get("cursor"))
		records, next, err := s.svc.ListRecords(req.Context(), code, me.ID, cursor, limit)
		if err != nil {
			writeError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, map[string]any{"records": records, "nextCursor": next})
	})
}

// validCode 麻将房号：4 位去易混字符。
func validCode(code string) bool {
	if len(code) != CodeLength {
		return false
	}
	for _, c := range code {
		if !containsRune(codeAlphabet, c) {
			return false
		}
	}
	return true
}

func containsRune(s string, r rune) bool {
	for _, c := range s {
		if c == r {
			return true
		}
	}
	return false
}

func parseInt(raw string) int {
	if raw == "" {
		return 20
	}
	n, _ := strconv.Atoi(raw)
	if n <= 0 {
		return 20
	}
	if n > 100 {
		return 100
	}
	return n
}

func parseInt64(raw string) int64 {
	if raw == "" {
		return 0
	}
	n, _ := strconv.ParseInt(raw, 10, 64)
	if n < 0 {
		return 0
	}
	return n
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

// writeError 模块错误 → 统一 apperr 信封。
func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, ErrNotFound):
		apperr.Write(w, apperr.ErrRoomNotFound)
	case errors.Is(err, ErrNotPlayer):
		apperr.Write(w, apperr.ErrForbidden)
	case errors.Is(err, ErrHostOnly), errors.Is(err, ErrOnlyPayeeReverse),
		errors.Is(err, ErrNeedOtherConfirm), errors.Is(err, ErrOnlyPayeeConfirm):
		apperr.Write(w, apperr.ErrForbidden)
	case errors.Is(err, ErrTransferState), errors.Is(err, ErrNoPendingTransfer):
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	case errors.Is(err, ErrRoomFull):
		apperr.Write(w, apperr.ErrRoomFull)
	case errors.Is(err, ErrAmountRange):
		apperr.Write(w, apperr.ErrInvalidDelta)
	case errors.Is(err, ErrStartScoreRange):
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	default:
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	}
}
