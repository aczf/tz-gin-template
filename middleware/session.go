package middleware

import (
	"net/http"
	"template/config"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// Session 根据配置创建基于签名 Cookie 的 Session 中间件；未启用时直接透传。
// 全环境启用 HttpOnly 防 XSS 读取，生产模式强制开启 Secure。
func Session(cfg *config.AppConfig) gin.HandlerFunc {
	if cfg == nil || !cfg.SessionEnabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	const maxAge = 1800 // 有效期 30 分钟
	store := cookie.NewStore([]byte(cfg.AppSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   cfg.AppProd,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	// Options 只设置 Cookie 属性。内嵌的 CookieStore 还需设置服务端验签期限。
	store.(interface{ MaxAge(int) }).MaxAge(maxAge)
	return sessions.Sessions("tz-sessions", store)
}
