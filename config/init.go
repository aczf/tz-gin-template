package config

import (
	"log/slog"

	"template/logger"
	"template/service/validator"
)

func init() {
	initConfig()
	if _, _, err := logger.Init(logger.Options{Level: Config.LogLevel, Prod: Config.AppProd}); err != nil {
		slog.Error("initialize logger", "err", err)
	}
	validator.InitValidator(Config.AppLanguage)
}
