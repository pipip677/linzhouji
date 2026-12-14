package drink

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"github.com/pipip677/linzhouji/internal/apperr"
	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
	"github.com/pipip677/linzhouji/internal/platform"
)

// Server drink 模块 HTTP 层：路由、请求解析、统一错误响应，不写业务规则与 SQL。
type Server struct {
	svc *Service
}

func NewServer(svc *Service) *Server {
	return &Server{svc: svc}
}

// RegisterRoutes 挂到 /v1/rooms/{code}/drink/ 子树，由统一入口在鉴权后装配。
func (s *Server) RegisterRoutes(mux modules.Router) {
	mux.Handle("GET /v1/rooms/{code}/drink/scoreboard", s.handleScoreboard())
	mux.Handle("GET /v1/me/drink/previous", s.handlePreviousSession())
	mux.Handle("GET /v1/rooms/{code}/drink/previous", s.handlePreviousSession())
	mux.Handle("GET /v1/rooms/{code}/drink/records", s.handleListRecords())
	mux.Handle("POST /v1/rooms/{code}/drink/records", s.handleCreateRecord())
	mux.Handle("POST /v1/rooms/{code}/drink/records/{id}/revoke", s.handleRevoke())
}

type createRecordRequest struct {
	TargetUserID int64  `json:"targetUserId"`
	Delta        int32  `json:"delta"`
	Remark       string `json:"remark"`
	Kind         string `json:"kind"`
}

type recordsResponse struct {
	Records    []Record `json:"records"`
	NextCursor int64    `json:"nextCursor"`
}

func (s *Server) handlePreviousSession() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		code := ""
		if req.PathValue("code") != "" {
			code = platform.NormalizeRoomCode(req.PathValue("code"))
			if code == "" {
				apperr.Write(w, apperr.ErrBadRequest)
				return
			}
		}
		user := auth.MustCurrentUser(req.Context())
		result, err := s.svc.PreviousSession(req.Context(), code, user.ID)
		if err != nil {
			writeDrinkError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, result)
	})
}

func (s *Server) handleCreateRecord() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := platform.NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		var in createRecordRequest
		if err := decodeBody(w, req, &in); err != nil {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "请求体不是合法 JSON"})
			return
		}
		if in.TargetUserID == 0 {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "缺少 targetUserId"})
			return
		}
		record, err := s.svc.CreateRecord(req.Context(), code, user.ID, CreateRecordInput{
			Kind:         in.Kind,
			TargetUserID: in.TargetUserID,
			Delta:        in.Delta,
			Remark:       in.Remark,
		})
		if err != nil {
			writeDrinkError(w, err)
			return
		}
		writeJSON(w, http.StatusCreated, record)
	})
}

func (s *Server) handleRevoke() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := platform.NormalizeRoomCode(req.PathValue("code"))
		id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
		if code == "" || err != nil || id <= 0 {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号或流水 id 非法"})
			return
		}
		if err := s.svc.RevokeRecord(req.Context(), code, user.ID, id); err != nil {
			writeDrinkError(w, err)
			return
		}
		w.WriteHeader(http.StatusNoContent)
	})
}

func (s *Server) handleScoreboard() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := platform.NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		view, err := s.svc.ScoreBoard(req.Context(), code, user.ID)
		if err != nil {
			writeDrinkError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, view)
	})
}

func (s *Server) handleListRecords() http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, req *http.Request) {
		user := auth.MustCurrentUser(req.Context())
		code := platform.NormalizeRoomCode(req.PathValue("code"))
		if code == "" {
			apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: "房间号格式非法"})
			return
		}
		cursor := parseInt64(req.URL.Query().Get("cursor"))
		limit := parseInt(req.URL.Query().Get("limit"))
		records, next, err := s.svc.RecordsPage(req.Context(), code, user.ID, cursor, limit)
		if err != nil {
			writeDrinkError(w, err)
			return
		}
		writeJSON(w, http.StatusOK, recordsResponse{Records: records, NextCursor: next})
	})
}

// writeDrinkError 模块错误 → 统一 apperr 信封。
func writeDrinkError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, platform.ErrRoomNotFound):
		apperr.Write(w, apperr.ErrRoomNotFound)
	case errors.Is(err, platform.ErrForbidden):
		apperr.Write(w, apperr.ErrForbidden)
	case errors.Is(err, platform.ErrNotMember):
		apperr.Write(w, apperr.ErrMemberNotFound)
	case errors.Is(err, ErrInvalidDelta):
		apperr.Write(w, apperr.ErrInvalidDelta)
	case errors.Is(err, ErrDebtNotAllowed):
		apperr.Write(w, apperr.ErrDebtNotAllowed)
	case errors.Is(err, ErrRecordNotFound):
		apperr.Write(w, apperr.ErrNotFound)
	case errors.Is(err, ErrRecordRevoked):
		apperr.Write(w, &apperr.Error{Code: "RECORD_REVOKED", Message: "流水已撤销"})
	default:
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	}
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
