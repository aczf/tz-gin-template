package middleware

import (
	"crypto/rand"
	"encoding/hex"
	"template/logger"

	"github.com/gin-gonic/gin"
)

const (
	RequestIDHeader     = "X-Request-ID" // 透传及返回给客户端的追踪 ID HTTP 头名
	RequestIDContextKey = "request_id"   // Gin Context 中保存追踪 ID 的键名
)

// RequestID 为每个请求分配或透传安全的请求追踪 ID，写入响应头与上下文。
func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHeader)
		if !isSafeRequestID(id) {
			id = generateRequestID()
		}

		c.Set(RequestIDContextKey, id)
		c.Header(RequestIDHeader, id)
		c.Request = c.Request.WithContext(logger.WithRequestID(c.Request.Context(), id))
		c.Next()
	}
}

// GetRequestID 从 Gin 上下文读取当前请求的追踪 ID。
func GetRequestID(c *gin.Context) string {
	if c == nil {
		return ""
	}
	if id, ok := c.Get(RequestIDContextKey); ok {
		if s, ok := id.(string); ok {
			return s
		}
	}
	return logger.RequestIDFromContext(c.Request.Context())
}

// generateRequestID 生成 128 位密码学随机 ID 并编码为 32 位十六进制字符串。
func generateRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "req-fallback"
	}
	return hex.EncodeToString(b[:])
}

// isSafeRequestID 限制外部传入的 Request ID 长度与字符集，防止换行/控制字符导致响应头或日志注入。
func isSafeRequestID(id string) bool {
	if len(id) == 0 || len(id) > 128 {
		return false
	}
	for i := 0; i < len(id); i++ {
		ch := id[i]
		isAlphaNum := (ch >= 'a' && ch <= 'z') || (ch >= 'A' && ch <= 'Z') || (ch >= '0' && ch <= '9')
		if !isAlphaNum && ch != '-' && ch != '_' && ch != '.' {
			return false
		}
	}
	return true
}
