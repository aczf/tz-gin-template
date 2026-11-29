package router

import (
	"fmt"
	"net/http"
	"template/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// NewEngine 构建仅挂载自定义中间件与路由的 Gin 引擎。
func NewEngine(cfg *config.AppConfig, db *gorm.DB) (*gin.Engine, error) {
	if cfg == nil {
		return nil, fmt.Errorf("config must not be nil")
	}

	// 使用 gin.New() 替代 gin.Default()，避免与自定义 AccessLog/Recovery 中间件重复挂载
	r := gin.New()
	// 未显式配置反向代理网段时传 nil，禁止信任外部伪造的 X-Forwarded-For 请求头
	if len(cfg.TrustedProxies) == 0 {
		if err := r.SetTrustedProxies(nil); err != nil {
			return nil, fmt.Errorf("disable trusted proxies: %w", err)
		}
	} else {
		if err := r.SetTrustedProxies(cfg.TrustedProxies); err != nil {
			return nil, fmt.Errorf("set trusted proxies: %w", err)
		}
	}

	if err := InitRouter(r, cfg, db); err != nil {
		return nil, err
	}
	return r, nil
}

// NewServer 根据配置构建带请求头、读写及空闲超时保护的 HTTP Server。
func NewServer(cfg *config.AppConfig, db *gorm.DB) (*http.Server, error) {
	engine, err := NewEngine(cfg, db)
	if err != nil {
		return nil, err
	}
	return &http.Server{
		Addr:              cfg.AppAddr,
		Handler:           engine,
		ReadHeaderTimeout: cfg.HTTPReadHeaderTimeout, // 限制读取请求头时间，防御慢速请求头攻击
		ReadTimeout:       cfg.HTTPReadTimeout,       // 限制读取完整请求（含请求体）的最大时间
		WriteTimeout:      cfg.HTTPWriteTimeout,      // 限制服务端写回完整响应的最大时间
		IdleTimeout:       cfg.HTTPIdleTimeout,       // Keep-Alive 长连接空闲回收超时
	}, nil
}
