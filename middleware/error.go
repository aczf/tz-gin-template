package middleware

import (
	"encoding/json"
	"encoding/xml"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"template/common"
	vl "template/service/validator"

	"github.com/gin-gonic/gin"
	"github.com/go-playground/validator/v10"
)

// Error 统一处理 handler/middleware 写入 c.Errors 的错误并输出规范响应。
func Error(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 {
			return
		}

		targetLogger := l
		if targetLogger == nil {
			targetLogger = slog.Default()
		}

		reqID := GetRequestID(c)
		last := c.Errors.Last()
		err := last.Err

		status, code, msg, internalErr := classifyError(err)
		// Gin 在空请求体或截断请求体绑定失败时可能直接返回 io.EOF/ErrUnexpectedEOF，归类为 400 参数错误（但不覆盖 413 超限错误）
		if status != http.StatusRequestEntityTooLarge && last.IsType(gin.ErrorTypeBind) &&
			(errors.Is(err, io.EOF) || errors.Is(err, io.ErrUnexpectedEOF)) {
			status, code, msg, internalErr = http.StatusBadRequest, common.CodeInvalidParam, "请求体为空或不完整", nil
		}
		// 仅在携带内部根因或属于 5xx 服务端异常时记录详细错误日志，客户端收到脱敏文案
		if internalErr != nil || status >= http.StatusInternalServerError {
			logErr := internalErr
			if logErr == nil {
				logErr = err
			}
			targetLogger.ErrorContext(c.Request.Context(), "request failed",
				"request_id", reqID,
				"status", status,
				"code", code,
				"err", logErr,
			)
		}

		// 若上游 Handler 已写过响应则不再重复输出 JSON，避免破坏已发送内容
		if c.Writer.Written() {
			return
		}
		c.AbortWithStatusJSON(status, common.Fail(code, msg, reqID))
	}
}

// hasErrType 判断 err 错误链中是否包含指定具体类型的错误。
func hasErrType[E error](err error) bool {
	_, ok := errors.AsType[E](err)
	return ok
}

// classifyError 按优先级将任意 error 归类为 HTTP 状态码、业务码、对外提示与内部根因：
// 1. 请求体超限 (*http.MaxBytesError) -> 413
// 2. 结构化业务错误 (*common.AppError) -> 按定义映射（非法状态码兜底为 500）
// 3. 参数校验或反序列化类型/语法错误 -> 400
// 4. 其余未识别错误 -> 500 内部错误（脱敏并保留原错误作日志排查）
func classifyError(err error) (status int, code int, msg string, internalErr error) {
	if hasErrType[*http.MaxBytesError](err) {
		return http.StatusRequestEntityTooLarge, common.CodePayloadTooLarge, "请求体过大", nil
	}

	if appErr, ok := errors.AsType[*common.AppError](err); ok {
		if appErr == nil || appErr.HTTPStatus < http.StatusBadRequest || appErr.HTTPStatus > 599 {
			internal := common.Internal(err)
			return internal.HTTPStatus, internal.Code, internal.Message, internal.Err
		}
		status = appErr.HTTPStatus
		code = appErr.Code
		if code == 0 {
			code = common.CodeInternal
		}
		msg = appErr.Message
		if msg == "" {
			msg = http.StatusText(status)
		}
		return status, code, msg, appErr.Err
	}

	if valErrs, ok := errors.AsType[validator.ValidationErrors](err); ok {
		return http.StatusBadRequest, common.CodeInvalidParam, formatValidationErrors(valErrs), nil
	}

	if hasErrType[*strconv.NumError](err) ||
		hasErrType[*json.UnmarshalTypeError](err) ||
		hasErrType[*json.SyntaxError](err) ||
		hasErrType[*time.ParseError](err) ||
		hasErrType[*xml.SyntaxError](err) {
		return http.StatusBadRequest, common.CodeInvalidParam, "错误或非法的传入参数", nil
	}

	return http.StatusInternalServerError, common.CodeInternal, "内部服务器错误", err
}

// formatValidationErrors 使用已初始化的翻译器将字段校验错误拼接为可读文本。
func formatValidationErrors(valErrs validator.ValidationErrors) string {
	parts := make([]string, 0, len(valErrs))
	for _, fe := range valErrs {
		if vl.Trans != nil {
			parts = append(parts, fe.Translate(vl.Trans))
		} else {
			parts = append(parts, fe.Error())
		}
	}
	return strings.Join(parts, ", ")
}
