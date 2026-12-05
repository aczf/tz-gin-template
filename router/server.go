package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"template/config"
	"time"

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

// Serve 监听 srv.Addr 并运行服务，在 ctx 取消后执行优雅停机与资源清理。
func Serve(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration, onShutdown func() error) error {
	ln, err := net.Listen("tcp", srv.Addr)
	if err != nil {
		return fmt.Errorf("listen %s: %w", srv.Addr, err)
	}
	return ServeListener(ctx, ln, srv, shutdownTimeout, onShutdown)
}

// ServeListener 使用已有 net.Listener 运行服务，便于测试端口占用和优雅停机。
func ServeListener(ctx context.Context, ln net.Listener, srv *http.Server, shutdownTimeout time.Duration, onShutdown func() error) error {
	// 在独立 goroutine 中启动监听循环；调用 Shutdown 时会返回 http.ErrServerClosed，属正常退出
	serveErrCh := make(chan error, 1)
	go func() {
		err := srv.Serve(ln)
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}
		serveErrCh <- err
	}()

	// 阻塞等待外部信号取消或 Serve 提前异常退出
	var serveErr error
	select {
	case serveErr = <-serveErrCh:
		serveErrCh = nil
	case <-ctx.Done():
	}

	// 即使监听器提前退出，已接收的请求也要先完成，再释放数据库等资源。
	shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	// 先尝试在宽限期内优雅排空在途请求；若超时或失败，则强制关闭剩余连接
	var errs []error
	if err := srv.Shutdown(shutdownCtx); err != nil {
		errs = append(errs, fmt.Errorf("graceful shutdown: %w", err))
		if closeErr := srv.Close(); closeErr != nil {
			errs = append(errs, fmt.Errorf("force close: %w", closeErr))
		}
	}
	if serveErrCh != nil {
		serveErr = <-serveErrCh
	}
	if serveErr != nil {
		errs = append(errs, fmt.Errorf("server serve: %w", serveErr))
	}

	// 所有在途 HTTP 请求已结束后再执行外部资源清理回调（如关闭 DB、日志轮转句柄）
	if onShutdown != nil {
		if err := onShutdown(); err != nil {
			errs = append(errs, fmt.Errorf("shutdown cleanup: %w", err))
		}
	}

	return errors.Join(errs...)
}
