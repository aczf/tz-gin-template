package config

import (
	"fmt"
	"net/http"
	"regexp"
	"strings"

	"github.com/gin-contrib/cors"
	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// sessionOptions 生成 Cookie Session 安全属性：全环境启用 HttpOnly 防 XSS 读取，生产开启 Secure。
func sessionOptions(cfg *AppConfig) sessions.Options {
	return sessions.Options{
		Path:     "/",
		MaxAge:   1800, // 有效期 30 分钟
		Secure:   cfg.AppProd,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	}
}

// InitSession 根据配置决定是否挂载基于签名 Cookie 的 Session 中间件。
func InitSession(r *gin.Engine, cfg *AppConfig) {
	if !cfg.SessionEnabled {
		return
	}
	store := cookie.NewStore([]byte(cfg.AppSecret))
	store.Options(sessionOptions(cfg))
	r.Use(sessions.Sessions("tz-sessions", store))
}

// SetCORS 校验并挂载跨域中间件。
func SetCORS(r *gin.Engine, cfg *AppConfig) error {
	setConfig, err := corsConfig(cfg)
	if err != nil {
		return err
	}
	r.Use(cors.New(setConfig))
	return nil
}

// 匹配 gin-contrib/cors 使用的正则格式（形如 /pattern/flags）。
var corsOriginRegexp = regexp.MustCompile(`^/(.+)/[gimuy]?$`)

// corsConfig 构建并校验 CORS 配置，提前在启动期拦截非法正则及凭据通配符组合。
func corsConfig(cfg *AppConfig) (cors.Config, error) {
	setConfig := cors.DefaultConfig()
	setConfig.AllowOrigins = split(cfg.AllowOrigins)
	setConfig.AllowHeaders = split(cfg.AllowHeaders)
	setConfig.AllowCredentials = cfg.AllowCredentials
	for _, origin := range setConfig.AllowOrigins {
		// 浏览器标准禁止携带凭据（Cookie/Authorization）时使用通配符 "*"
		if origin == "*" && cfg.AllowCredentials {
			return cors.Config{}, fmt.Errorf("APP_ALLOW_ORIGINS cannot contain '*' when APP_ALLOW_CREDENTIALS is true")
		}
		// gin-contrib/cors 在请求期会先转小写再编译正则，这里提前验证语法避免运行期 panic
		if match := corsOriginRegexp.FindStringSubmatch(strings.ToLower(origin)); match != nil {
			if _, err := regexp.Compile(match[1]); err != nil {
				return cors.Config{}, fmt.Errorf("invalid APP_ALLOW_ORIGINS entry %q: %w", origin, err)
			}
		}
	}
	if err := setConfig.Validate(); err != nil {
		return cors.Config{}, fmt.Errorf("invalid APP_ALLOW_ORIGINS: %w", err)
	}
	return setConfig, nil
}

// split 按 `|` 切分并清洗配置项列表，自动忽略空白项。
func split(s string) []string {
	var values []string
	for value := range strings.SplitSeq(s, "|") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}
