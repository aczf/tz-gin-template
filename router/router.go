package router

import (
	"template/config"
	"template/controller"
	"template/middleware"
	"template/service"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

// InitRouter 按洋葱模型顺序挂载全局中间件，并显式注入依赖后注册业务路由。
func InitRouter(r *gin.Engine, cfg *config.AppConfig, db *gorm.DB) error {
	// 中间件执行顺序：RequestID -> 访问日志 -> Panic 恢复 -> 安全响应头 -> CORS -> 请求体限流 -> Session -> 统一错误处理
	r.Use(middleware.RequestID())
	r.Use(middleware.AccessLog(nil))
	r.Use(middleware.Recovery(nil, !cfg.AppProd))
	r.Use(middleware.SecurityHeaders())

	corsMiddleware, err := middleware.CORS(cfg)
	if err != nil {
		return err
	}
	r.Use(corsMiddleware)
	r.Use(middleware.BodyLimit(cfg.MaxBodyBytes))
	if cfg.SessionEnabled {
		r.Use(middleware.Session(cfg))
	}
	r.Use(middleware.Error(nil))

	// 显式装配 Service 与 Controller 实例，消除包级全局变量耦合
	srv := service.New(db)
	ctr := controller.New(srv)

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
