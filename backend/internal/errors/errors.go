package errors

import "net/http"

type AppError struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
}

func (e *AppError) Error() string { return e.Message }

var (
	ErrNotFound       = &AppError{Code: http.StatusNotFound, Message: "resource not found"}
	ErrUnauthorized   = &AppError{Code: http.StatusUnauthorized, Message: "unauthorized"}
	ErrForbidden      = &AppError{Code: http.StatusForbidden, Message: "forbidden"}
	ErrConflict       = &AppError{Code: http.StatusConflict, Message: "resource already exists"}
	ErrBadRequest     = &AppError{Code: http.StatusBadRequest, Message: "bad request"}
	ErrTooManyReqs    = &AppError{Code: http.StatusTooManyRequests, Message: "too many requests"}
	ErrInternal       = &AppError{Code: http.StatusInternalServerError, Message: "internal server error"}
)

func NewBadRequest(msg string) *AppError {
	return &AppError{Code: http.StatusBadRequest, Message: msg}
}
