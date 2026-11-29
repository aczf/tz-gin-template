package middleware

import (
	"template/common"
	"template/controller"

	"github.com/gin-gonic/gin"
)

// CheckRole 校验当前请求 Session 中的用户登录态及最低权限等级。
// 使用安全类型断言避免脏 Session 数据引发 panic，并分别返回 401（未登录/会话异常）与 403（权限不足）。
func CheckRole(min int) gin.HandlerFunc {
	return func(c *gin.Context) {
		userSession := controller.SessionGet(c, "user-session")
		if userSession == nil {
			c.Error(common.Unauthorized("您未登录", nil))
			c.Abort()
			return
		}
		user, ok := userSession.(controller.UserSession)
		if !ok {
			c.Error(common.Unauthorized("会话状态异常，请重新登录", nil))
			c.Abort()
			return
		}
		if user.Level < min {
			c.Error(common.Forbidden("权限不足", nil))
			c.Abort()
			return
		}
		c.Next()
	}
}
