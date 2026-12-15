package wheel

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/pipip677/linzhouji/internal/apperr"
	"github.com/pipip677/linzhouji/internal/auth"
	"github.com/pipip677/linzhouji/internal/modules"
)

type server struct {
	service *service
}

type itemsResponse struct {
	Items []item `json:"items"`
}

type addItemRequest struct {
	Label string `json:"label"`
}

type addItemResponse struct {
	Item item `json:"item"`
}

func (s *server) registerRoutes(r modules.Router) {
	r.Handle("GET /v1/wheel/items", http.HandlerFunc(s.list))
	r.Handle("POST /v1/wheel/items", http.HandlerFunc(s.add))
	r.Handle("DELETE /v1/wheel/items/{id}", http.HandlerFunc(s.remove))
	r.Handle("POST /v1/wheel/items/reset", http.HandlerFunc(s.reset))
}

func (s *server) list(w http.ResponseWriter, req *http.Request) {
	w.Header().Set("Cache-Control", "no-store")
	items, err := s.service.list(req.Context(), auth.MustCurrentUser(req.Context()).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, itemsResponse{Items: items})
}

func (s *server) add(w http.ResponseWriter, req *http.Request) {
	var in addItemRequest
	decoder := json.NewDecoder(http.MaxBytesReader(w, req.Body, 4096))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&in); err != nil {
		apperr.Write(w, apperr.ErrBadRequest)
		return
	}
	if err := decoder.Decode(new(any)); err != io.EOF {
		apperr.Write(w, apperr.ErrBadRequest)
		return
	}
	item, err := s.service.add(req.Context(), auth.MustCurrentUser(req.Context()).ID, in.Label)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, addItemResponse{Item: item})
}

func (s *server) remove(w http.ResponseWriter, req *http.Request) {
	id, err := strconv.ParseInt(req.PathValue("id"), 10, 64)
	if err != nil || id < 1 {
		apperr.Write(w, apperr.ErrBadRequest)
		return
	}
	if err := s.service.remove(req.Context(), auth.MustCurrentUser(req.Context()).ID, id); err != nil {
		writeError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

func (s *server) reset(w http.ResponseWriter, req *http.Request) {
	items, err := s.service.reset(req.Context(), auth.MustCurrentUser(req.Context()).ID)
	if err != nil {
		writeError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, itemsResponse{Items: items})
}

func writeJSON(w http.ResponseWriter, status int, body any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(body)
}

func writeError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, errInvalidLabel), errors.Is(err, errDuplicateLabel), errors.Is(err, errItemLimit):
		apperr.Write(w, &apperr.Error{Code: "BAD_REQUEST", Message: err.Error()})
	case errors.Is(err, errItemNotFound):
		apperr.Write(w, &apperr.Error{Code: "NOT_FOUND", Message: err.Error()})
	default:
		apperr.Write(w, err)
	}
}
