package router

import (
	"net/http"

	"template/config"
	"template/controller"

	"github.com/gin-gonic/gin"
)

func NewServer(cfg *config.AppConfig) (*http.Server, error) {
	r := gin.New()
	if err := InitRouter(r, cfg); err != nil {
		return nil, err
	}
	return &http.Server{Addr: cfg.AppAddr, Handler: r}, nil
}

var ctr = controller.New()
