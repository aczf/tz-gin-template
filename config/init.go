package config

import (
	"fmt"
	"io"
	"log/slog"
	"template/logger"
	"template/service/validator"
)

// InitLogger 根据配置显式初始化基于 log/slog 的应用日志；若启用了文件轮转，调用方应在退出时关闭返回的 io.Closer。
func InitLogger(cfg *AppConfig) (*slog.Logger, io.Closer, error) {
	l, closer, err := logger.Init(logger.Options{
		Level:      cfg.LogLevel,
		Prod:       cfg.AppProd,
		FilePath:   cfg.LogFile,
		MaxSizeMB:  cfg.LogMaxSizeMB,
		MaxBackups: cfg.LogMaxBackups,
		MaxAgeDays: cfg.LogMaxAgeDays,
		Compress:   cfg.LogCompress,
	})
	if err != nil {
		return nil, nil, fmt.Errorf("create logger: %w", err)
	}
	return l, closer, nil
}

// InitValidator 根据配置显式初始化请求参数校验器及翻译器。
func InitValidator(cfg *AppConfig) error {
	return validator.InitValidator(cfg.AppLanguage)
}
