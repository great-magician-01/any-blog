package entity

import (
	"errors"
	"net/http"
)

// 包内共用的哨兵错误：store 返回它们，service 与 middleware 按需转换。
var (
	ErrNotFound            = errors.New("not found")
	ErrConflict            = errors.New("conflict")
	ErrInvalidDisplayName  = errors.New("invalid display name")
	ErrNewPasswordTooShort = errors.New("new password too short")
	ErrNewPasswordTooLong  = errors.New("new password too long")
)

// APIError 表示可预期的业务失败：携带 HTTP 状态、稳定的机器码与面向用户的中文提示。
// service 返回 APIError，handler 通过 httputil.Error 统一输出。
type APIError struct {
	Status  int
	Code    string
	Message string
}

func (e *APIError) Error() string { return e.Message }

func NewAPIError(status int, code, message string) *APIError {
	return &APIError{Status: status, Code: code, Message: message}
}

func BadRequest(code, message string) *APIError {
	return NewAPIError(http.StatusBadRequest, code, message)
}

func Unauthorized(message string) *APIError {
	return NewAPIError(http.StatusUnauthorized, "unauthorized", message)
}

func NotFound(message string) *APIError {
	return NewAPIError(http.StatusNotFound, "not_found", message)
}

func UnsupportedMedia(code, message string) *APIError {
	return NewAPIError(http.StatusUnsupportedMediaType, code, message)
}

func PayloadTooLarge(message string) *APIError {
	return NewAPIError(http.StatusRequestEntityTooLarge, "payload_too_large", message)
}
