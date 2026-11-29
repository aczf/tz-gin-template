package middleware

import (
	"errors"
	"template/config"

	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

// CORS 根据配置校验并创建跨域中间件。
func CORS(cfg *config.AppConfig) (gin.HandlerFunc, error) {
	if cfg == nil {
		return nil, errors.New("config must not be nil")
	}

	origins, err := config.ParseAllowOrigins(cfg.AllowOrigins, cfg.AllowCredentials)
	if err != nil {
		return nil, err
	}

	corsCfg := cors.DefaultConfig()
	corsCfg.AllowOrigins = origins
	corsCfg.AllowHeaders = config.SplitList(cfg.AllowHeaders)
	corsCfg.AllowCredentials = cfg.AllowCredentials
	if err := corsCfg.Validate(); err != nil {
		return nil, err
	}
	return cors.New(corsCfg), nil
}
