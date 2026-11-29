package common

import (
	"fmt"
	"net/http"

	"github.com/gin-gonic/gin"
)

// ErrNew 使用的错误类别，与现有接口的错误码一致。
const (
	ParamErr gin.ErrorType = iota + 3
	SysErr
	OpErr
	AuthErr
	LevelErr
)

var ErrorMapper = map[uint64]string{
	1: "内部错误",
	2: "公开错误",
	3: "参数错误",
	4: "系统错误",
	5: "操作错误",
	6: "鉴权错误",
	7: "权限错误",
}

func ErrNew(err error, category gin.ErrorType) error {
	return &gin.Error{Err: err, Type: category}
}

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

func (e *AppError) Error() string {
	if e == nil {
		return ""
	}
	if e.Err != nil {
		return fmt.Sprintf("[%d] %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("[%d] %s", e.Code, e.Message)
}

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

func BadRequest(msg string, err error) *AppError {
	if msg == "" {
		msg = "请求参数错误"
	}
	return Wrap(err, http.StatusBadRequest, CodeInvalidParam, msg)
}

func Unauthorized(msg string, err error) *AppError {
	if msg == "" {
		msg = "您未登录或登录已过期"
	}
	return Wrap(err, http.StatusUnauthorized, CodeUnauthorized, msg)
}

func Forbidden(msg string, err error) *AppError {
	if msg == "" {
		msg = "权限不足"
	}
	return Wrap(err, http.StatusForbidden, CodeForbidden, msg)
}

func NotFound(msg string, err error) *AppError {
	if msg == "" {
		msg = "资源不存在"
	}
	return Wrap(err, http.StatusNotFound, CodeNotFound, msg)
}

func Conflict(msg string, err error) *AppError {
	if msg == "" {
		msg = "资源冲突"
	}
	return Wrap(err, http.StatusConflict, CodeConflict, msg)
}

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
