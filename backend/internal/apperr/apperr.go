// Package apperr 定义统一业务错误码与 JSON 错误信封（对应 docs/API.md 第 5 节）。
package apperr

import (
	"encoding/json"
	"net/http"
)

type Error struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func (e *Error) Error() string { return e.Code + ": " + e.Message }

// 预置错误码，新增时同步更新 docs/API.md 错误码表。
var (
	ErrBadRequest     = &Error{"BAD_REQUEST", http.StatusText(http.StatusBadRequest)}
	ErrUnauthorized   = &Error{"UNAUTHORIZED", http.StatusText(http.StatusUnauthorized)}
	ErrForbidden      = &Error{"FORBIDDEN", http.StatusText(http.StatusForbidden)}
	ErrNotFound       = &Error{"NOT_FOUND", http.StatusText(http.StatusNotFound)}
	ErrRoomNotFound   = &Error{"ROOM_NOT_FOUND", "房间不存在或已关房"}
	ErrMemberNotFound = &Error{"MEMBER_NOT_FOUND", "目标用户不在房间内"}
	ErrDebtNotAllowed = &Error{"DEBT_NOT_ALLOWED", "本房间不允许欠酒"}
	ErrInvalidDelta   = &Error{"INVALID_DELTA", "记分变化量非法"}
	ErrRoomFull       = &Error{"ROOM_FULL", "房间人数已达上限"}
	ErrRateLimited    = &Error{"RATE_LIMITED", "操作太快了，稍后再试"}
	ErrWxLoginFailed  = &Error{"WX_LOGIN_FAILED", "微信登录失败"}
	ErrQRUnavailable  = &Error{"QR_UNAVAILABLE", "小程序码服务未配置"}
	ErrInternal       = &Error{"INTERNAL", http.StatusText(http.StatusInternalServerError)}
)

var httpStatus = map[string]int{
	"BAD_REQUEST":        http.StatusBadRequest,
	"UNAUTHORIZED":       http.StatusUnauthorized,
	"FORBIDDEN":          http.StatusForbidden,
	"NOT_FOUND":          http.StatusNotFound,
	"ROOM_NOT_FOUND":     http.StatusNotFound,
	"MEMBER_NOT_FOUND":   http.StatusNotFound,
	"DEBT_NOT_ALLOWED":   http.StatusUnprocessableEntity,
	"INVALID_DELTA":      http.StatusUnprocessableEntity,
	"ROOM_FULL":          http.StatusUnprocessableEntity,
	"RATE_LIMITED":       http.StatusTooManyRequests,
	"WX_LOGIN_FAILED":    http.StatusUnauthorized,
	"QR_UNAVAILABLE":     http.StatusServiceUnavailable,
	"INTERNAL":           http.StatusInternalServerError,
}

// Write 把业务错误写成统一信封；未知错误按 500 处理。
func Write(w http.ResponseWriter, err error) {
	appErr, ok := err.(*Error)
	if !ok {
		appErr = ErrInternal
	}
	status := httpStatus[appErr.Code]
	if status == 0 {
		status = http.StatusInternalServerError
	}
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]any{"error": appErr})
}
