package controller

import (
	"template/common"
	"template/logger"
	"template/service"

	"github.com/gin-gonic/gin"
)

// Controller 聚合各业务模块控制器；新增模块时在此嵌入并在 New 中注入 srv。
type Controller struct {
	Hello
}

// New 创建聚合 Controller 并显式注入 Service 依赖。
func New(srv *service.Service) *Controller {
	return &Controller{
		Hello: Hello{srv: srv},
	}
}

// ResponseNew 构造统一的成功 JSON 响应。
// 直接从请求上下文读取追踪 ID，且不在只读响应中无条件保存 Session。
func ResponseNew(c *gin.Context, obj any) common.Response {
	var reqID string
	if c != nil && c.Request != nil {
		reqID = logger.RequestIDFromContext(c.Request.Context())
	}
	return common.OK(obj, reqID)
}
