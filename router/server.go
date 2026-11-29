package router

import (
	"context"
	"errors"
	"fmt"
	"net"
	"net/http"
	"time"
)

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
