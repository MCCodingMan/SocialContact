package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type AppError struct {
    Status int
    Code   string
    Msg    string
    Err    error
}

func (e *AppError) Error() string { return e.Msg }
func (e *AppError) Unwrap() error { return e.Err }

const (
    CodeInvalidParam = "invalid_param"
    CodeNotFound     = "not_found"
    CodeUnauthorized = "unauthorized"
    CodeConflict     = "conflict"
    CodeInternal     = "internal"
    CodeBusiness     = "business"
    CodeRateLimited  = "rate_limited"
)

func InvalidParam(msg string) *AppError {
    return &AppError{Status: http.StatusBadRequest, Code: CodeInvalidParam, Msg: msg}
}

func NotFound(msg string) *AppError {
    return &AppError{Status: http.StatusNotFound, Code: CodeNotFound, Msg: msg}
}

func Unauthorized(msg string) *AppError {
    return &AppError{Status: http.StatusUnauthorized, Code: CodeUnauthorized, Msg: msg}
}

func Conflict(msg string) *AppError {
    return &AppError{Status: http.StatusConflict, Code: CodeConflict, Msg: msg}
}

func Internal(msg string) *AppError {
    return &AppError{Status: http.StatusInternalServerError, Code: CodeInternal, Msg: msg}
}

func Business(msg string) *AppError {
    return &AppError{Status: http.StatusBadRequest, Code: CodeBusiness, Msg: msg}
}

func RateLimited(msg string) *AppError {
    return &AppError{Status: http.StatusTooManyRequests, Code: CodeRateLimited, Msg: msg}
}

func (e *AppError) WithErr(err error) *AppError {
    e.Err = err
    return e
}

func WriteAppError(ctx *gin.Context, e *AppError) {
    Err(ctx, e.Status, e.Msg)
}
