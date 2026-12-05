package middleware

import (
	"errors"
	"log/slog"
	"net"
	"net/http"
	"os"
	"runtime/debug"
	"strings"
	"template/common"
	"time"

	"github.com/gin-gonic/gin"
)

// resolveLogger 在未传入自定义 logger 时回退到全局 slog.Default()。
func resolveLogger(l *slog.Logger) *slog.Logger {
	if l == nil {
		return slog.Default()
	}
	return l
}

// AccessLog 同步记录结构化 HTTP 访问日志，不缓存或输出敏感请求头/查询串/请求体。
func AccessLog(l *slog.Logger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		// 同步等待后续中间件与 Handler 执行完，确保拿到的状态码与响应字节数已最终确定
		c.Next()

		targetLogger := resolveLogger(l)

		status := c.Writer.Status()
		bytesOut := c.Writer.Size()
		if bytesOut < 0 {
			bytesOut = 0
		}

		// 按 HTTP 状态码区间映射日志级别：5xx 记 Error，4xx 记 Warn，其余记 Info
		lvl := slog.LevelInfo
		switch {
		case status >= http.StatusInternalServerError:
			lvl = slog.LevelError
		case status >= http.StatusBadRequest:
			lvl = slog.LevelWarn
		}

		targetLogger.LogAttrs(c.Request.Context(), lvl, "http request",
			slog.String("request_id", GetRequestID(c)),
			slog.String("method", c.Request.Method),
			slog.String("route", c.FullPath()),
			slog.Int("status", status),
			slog.Int64("latency_ms", time.Since(start).Milliseconds()),
			slog.String("client_ip", c.ClientIP()),
			slog.Int("bytes_out", bytesOut),
		)
	}
}

// Recovery 捕获 handler panic 并记录结构化日志，确保最多写一次响应。
func Recovery(l *slog.Logger, stack bool) gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			rec := recover()
			if rec == nil {
				return
			}

			targetLogger := resolveLogger(l)

			brokenPipe := isBrokenPipe(rec)
			attrs := []slog.Attr{
				slog.String("request_id", GetRequestID(c)),
				slog.String("method", c.Request.Method),
				slog.String("route", c.FullPath()),
				slog.Any("panic", rec),
			}
			// 客户端主动断连（broken pipe）时跳过堆栈采样，避免刷屏日志
			if stack && !brokenPipe {
				attrs = append(attrs, slog.String("stack", string(debug.Stack())))
			}

			targetLogger.LogAttrs(c.Request.Context(), slog.LevelError, "panic recovered", attrs...)

			// 连接已断开时直接中止，不再尝试写入响应
			if brokenPipe {
				c.Abort()
				return
			}

			// 仅在尚未写过响应头/响应体时返回统一 500 JSON，防止二次写响应覆盖原有输出
			if !c.Writer.Written() {
				c.AbortWithStatusJSON(http.StatusInternalServerError, common.Fail(common.CodeInternal, "内部服务器错误", GetRequestID(c)))
				return
			}
			c.Abort()
		}()
		c.Next()
	}
}

// isBrokenPipe 判断 panic 错误是否源于对端提前关闭网络连接的系统调用错误。
func isBrokenPipe(rec any) bool {
	err, ok := rec.(error)
	if !ok {
		return false
	}
	// 错误链可能匹配到类型正确的 nil 指针，读取字段前也要检查指针。
	ne, ok := errors.AsType[*net.OpError](err)
	if !ok || ne == nil {
		return false
	}
	se, ok := errors.AsType[*os.SyscallError](ne.Err)
	if !ok || se == nil {
		return false
	}
	msg := strings.ToLower(se.Error())
	return strings.Contains(msg, "broken pipe") || strings.Contains(msg, "connection reset by peer")
}
