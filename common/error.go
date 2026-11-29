package common

import (
	"fmt"
	"net/http"
)

// 业务响应码规范：0 表示成功，其余为与 HTTP 状态码前三位对应的 5 位业务码。
const (
	CodeOK              = 0
	CodeInvalidParam    = 40000
	CodeUnauthorized    = 40100
	CodeForbidden       = 40300
	CodeNotFound        = 40400
	CodeConflict        = 40900
	CodePayloadTooLarge = 41300
	CodeInternal        = 50000
)

// AppError 表示面向 HTTP API 的结构化业务或系统错误。
// Message 用于安全返回给调用方；Err 保存仅供内部日志排查的根因。
type AppError struct {
	HTTPStatus int
	Code       int
	Message    string
	Err        error
}

// Error 返回包含业务码、对外提示与可选底层根因的格式化错误文本（供日志与排查使用）。
func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

// Unwrap 暴露底层根因错误，支持标准库 errors.Is 与 errors.As 链式判断。
func (e *AppError) Unwrap() error {
	if e == nil {
		return nil
	}
	return e.Err
}

// New 构造不附带底层根因的 AppError。
func New(httpStatus, code int, msg string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    msg,
	}
}

// Wrap 构造包装底层错误的 AppError。
func Wrap(err error, httpStatus, code int, msg string) *AppError {
	return &AppError{
		HTTPStatus: httpStatus,
		Code:       code,
		Message:    msg,
		Err:        err,
	}
}

// BadRequest 构造 400 参数错误；msg 为空时使用默认提示。
func BadRequest(msg string, err error) *AppError {
	if msg == "" {
		msg = "请求参数错误"
	}
	return Wrap(err, http.StatusBadRequest, CodeInvalidParam, msg)
}

// Unauthorized 构造 401 未认证或会话失效错误；msg 为空时使用默认提示。
func Unauthorized(msg string, err error) *AppError {
	if msg == "" {
		msg = "您未登录或登录已过期"
	}
	return Wrap(err, http.StatusUnauthorized, CodeUnauthorized, msg)
}

// Forbidden 构造 403 权限不足错误；msg 为空时使用默认提示。
func Forbidden(msg string, err error) *AppError {
	if msg == "" {
		msg = "权限不足"
	}
	return Wrap(err, http.StatusForbidden, CodeForbidden, msg)
}

// NotFound 构造 404 资源不存在错误；msg 为空时使用默认提示。
func NotFound(msg string, err error) *AppError {
	if msg == "" {
		msg = "资源不存在"
	}
	return Wrap(err, http.StatusNotFound, CodeNotFound, msg)
}

// Conflict 构造 409 资源冲突错误；msg 为空时使用默认提示。
func Conflict(msg string, err error) *AppError {
	if msg == "" {
		msg = "资源冲突"
	}
	return Wrap(err, http.StatusConflict, CodeConflict, msg)
}

// PayloadTooLarge 构造 413 请求体超限错误；msg 为空时使用默认提示。
func PayloadTooLarge(msg string, err error) *AppError {
	if msg == "" {
		msg = "请求体过大"
	}
	return Wrap(err, http.StatusRequestEntityTooLarge, CodePayloadTooLarge, msg)
}

// Internal 包装内部异常，对外固定返回脱敏提示。
func Internal(err error) *AppError {
	return Wrap(err, http.StatusInternalServerError, CodeInternal, "内部服务器错误")
}
