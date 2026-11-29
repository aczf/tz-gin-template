package controller

import (
	"template/common"
	"template/logger"

	"github.com/gin-gonic/gin"
)

// ResponseNew 构造统一的成功 JSON 响应。
// 这里直接从 logger.RequestIDFromContext 读取追踪 ID 以避免与 middleware/role.go 形成循环依赖，且不在只读响应中无条件保存 Session。
func ResponseNew(c *gin.Context, obj any) common.Response {
	var reqID string
	if c != nil && c.Request != nil {
		reqID = logger.RequestIDFromContext(c.Request.Context())
	}
	return common.OK(obj, reqID)
}
