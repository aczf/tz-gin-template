package router

import (
	"net/http"

	"template/config"
	"template/controller"

	"github.com/gin-gonic/gin"
)

func NewServer(cfg *config.AppConfig) (*http.Server, error) {
	r := gin.Default()
	if err := config.SetCORS(r, cfg); err != nil {
		return nil, err
	}
	config.InitSession(r, cfg)
	InitRouter(r)
	return &http.Server{Addr: cfg.AppAddr, Handler: r}, nil
}

var ctr = controller.New()
