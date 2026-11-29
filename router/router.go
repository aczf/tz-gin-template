package router

import (
	"template/config"
	"template/middleware"

	"github.com/gin-gonic/gin"
)

func InitRouter(r *gin.Engine, cfg *config.AppConfig) error {
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(nil))
	r.Use(middleware.Recovery(nil, !cfg.AppProd))
	r.Use(middleware.SecurityHeaders())

	if err := config.SetCORS(r, cfg); err != nil {
		return err
	}
	r.Use(middleware.BodyLimit(cfg.MaxBodyBytes))
	config.InitSession(r, cfg)
	r.Use(middleware.Error(nil))

	apiRouter := r.Group("/api")
	{
		// example
		// begin
		apiRouter.GET("/", ctr.Hello.Hello)
		apiRouter.GET("/time", ctr.Hello.HelloTime)
		// end
	}
	return nil
}
