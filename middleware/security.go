package middleware

import (
	"net/http"
	"template/common"

	"github.com/gin-gonic/gin"
)

// SecurityHeaders 写入基础 HTTP 安全响应头，防护 MIME 嗅探、点击劫持与敏感来源泄漏。
func SecurityHeaders() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-Content-Type-Options", "nosniff")                  // 禁止浏览器猜测响应 MIME 类型
		c.Header("X-Frame-Options", "DENY")                            // 禁止页面被嵌入 iframe，防止点击劫持
		c.Header("Referrer-Policy", "strict-origin-when-cross-origin") // 跨域请求仅发送源站信息，隐藏完整路径
		c.Next()
	}
}

// BodyLimit 限制单次请求体最大字节数，覆盖显式 Content-Length 和流式读取场景。
func BodyLimit(maxBytes int64) gin.HandlerFunc {
	return func(c *gin.Context) {
		if maxBytes <= 0 {
			c.Next()
			return
		}
		// 1. 显式 Content-Length 超限时直接拦截返回 413，避免继续读取请求体
		if c.Request.ContentLength > maxBytes {
			c.AbortWithStatusJSON(http.StatusRequestEntityTooLarge, common.Fail(common.CodePayloadTooLarge, "请求体过大", GetRequestID(c)))
			return
		}
		// 2. 包装流式读取器，兜底无 Content-Length（如 chunked 传输）的恶意大包读取
		if c.Request.Body != nil {
			c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
		}
		c.Next()
	}
}
