package router

import (
	"net/http"

	"template/config"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

func NewServer(cfg *config.AppConfig, db *gorm.DB) (*http.Server, error) {
	r := gin.New()
	if err := InitRouter(r, cfg, db); err != nil {
		return nil, err
	}
	return &http.Server{Addr: cfg.AppAddr, Handler: r}, nil
}
