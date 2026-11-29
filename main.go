package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"
	"template/config"
	"template/logger"
	"template/model"
	"template/router"
	"template/service/validator"

	"github.com/gin-gonic/gin"
)

// closeOnce 包装资源关闭函数，保证最多执行一次（兼顾启动途中失败的 defer 与停机时的统一清理）。
func closeOnce(fn func() error) func() error {
	closed := false
	return func() error {
		if closed || fn == nil {
			return nil
		}
		closed = true
		return fn()
	}
}

// run 按固定顺序完成配置加载、基础设施初始化与 HTTP 服务启动，并在收到停机信号后依次释放资源。
func run() error {
	// 1. 显式加载配置（进程环境变量优先于 .env 文件）
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// 2. 初始化全局 slog 日志器
	_, logCloser, err := logger.Init(logger.Options{
		Level:      cfg.LogLevel,
		Prod:       cfg.AppProd,
		FilePath:   cfg.LogFile,
		MaxSizeMB:  cfg.LogMaxSizeMB,
		MaxBackups: cfg.LogMaxBackups,
		MaxAgeDays: cfg.LogMaxAgeDays,
		Compress:   cfg.LogCompress,
	})
	if err != nil {
		return fmt.Errorf("init logger: %w", err)
	}
	closeLog := closeOnce(func() error {
		if logCloser == nil {
			return nil
		}
		return logCloser.Close()
	})
	defer func() { _ = closeLog() }()

	// 3. 初始化请求参数校验器及本地化错误翻译器
	if err := validator.InitValidator(cfg.AppLanguage); err != nil {
		return fmt.Errorf("init validator: %w", err)
	}

	// 4. 打开 MySQL 连接池，确保在途 HTTP 请求结束后再断开数据库
	db, err := model.Open(cfg)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	closeDB := closeOnce(func() error { return model.Close(db) })
	defer func() {
		if closeErr := closeDB(); closeErr != nil {
			fmt.Fprintf(os.Stderr, "close database error: %v\n", closeErr)
		}
	}()

	// 仅在非生产模式下自动同步示例表结构，生产环境应通过 sql/ 脚本单独管理变更
	if !cfg.AppProd {
		if err := model.AutoMigrate(db); err != nil {
			return fmt.Errorf("auto migrate: %w", err)
		}
	}

	// 5. 组装 Gin 引擎并监听终止信号，优雅停机时先排空在途请求再关闭数据库和日志文件
	gin.SetMode(cfg.AppMode)
	srv, err := router.NewServer(cfg, db)
	if err != nil {
		return fmt.Errorf("init server: %w", err)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	return router.Serve(ctx, srv, cfg.HTTPShutdownTimeout, func() error {
		return errors.Join(closeDB(), closeLog())
	})
}

func main() {
	if err := run(); err != nil {
		fmt.Fprintf(os.Stderr, "server exited with error: %v\n", err)
		os.Exit(1)
	}
}
