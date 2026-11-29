package controller

import (
	"net/http"
	"template/common"
	"template/service"
	"time"

	"github.com/gin-gonic/gin"
)

// Hello 为示例控制器，展示参数绑定、透传 context.Context 调用 Service 与统一错误/成功返回流程。
type Hello struct {
	srv *service.Service
}

// Hello 处理 GET /api/ 示例请求，校验 query 参数后交由 Service 处理。
func (s *Hello) Hello(c *gin.Context) {
	var form struct {
		Msg string `form:"msg" binding:"required"`
		common.PagerForm
	}
	if err := c.ShouldBindQuery(&form); err != nil {
		c.Error(err)
		return
	}

	resp, err := s.srv.Hello.Hello(c.Request.Context(), form.Msg)
	if err != nil {
		c.Error(err)
		return
	}

	c.JSON(http.StatusOK, ResponseNew(c, resp))
}

// HelloTime 处理 GET /api/time 示例请求，演示自定义 timing 校验器用法。
func (s *Hello) HelloTime(c *gin.Context) {
	var form struct {
		Date time.Time `form:"date" binding:"required,timing" time_format:"2006-01-02"`
	}
	if err := c.ShouldBindQuery(&form); err != nil {
		c.Error(err)
		return
	}
	resp := s.srv.Hello.HelloTime(c.Request.Context(), form.Date)

	c.JSON(http.StatusOK, ResponseNew(c, resp))
}
