package middleware

import (
	"encoding/gob"
	"errors"
	"fmt"
	"net/http"
	"template/config"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

// UserSession 为写入 Cookie Session 的标准用户会话结构体，新增自定义字段后仍需保持可 gob 序列化。
type UserSession struct {
	ID       int
	Username string
	Level    int
}

// init 在包初始化阶段注册内置会话结构体，避免请求期间并发调用 gob.Register。
func init() {
	RegisterSessionTypes(UserSession{})
}

// RegisterSessionTypes 在启动期注册需要写入 Session 的具体 Go 类型，避免在请求热路径动态注册。
func RegisterSessionTypes(values ...any) {
	for _, v := range values {
		if v != nil {
			gob.Register(v)
		}
	}
}

// Session 根据配置创建基于签名 Cookie 的 Session 中间件；未启用时直接透传。
// 全环境启用 HttpOnly 防 XSS 读取，生产模式强制开启 Secure。
func Session(cfg *config.AppConfig) gin.HandlerFunc {
	if cfg == nil || !cfg.SessionEnabled {
		return func(c *gin.Context) {
			c.Next()
		}
	}

	const maxAge = 1800 // 有效期 30 分钟
	store := cookie.NewStore([]byte(cfg.AppSecret))
	store.Options(sessions.Options{
		Path:     "/",
		MaxAge:   maxAge,
		Secure:   cfg.AppProd,
		HttpOnly: true,
		SameSite: http.SameSiteLaxMode,
	})
	// Options 只设置 Cookie 属性。内嵌的 CookieStore 还需设置服务端验签期限。
	store.(interface{ MaxAge(int) }).MaxAge(maxAge)
	return sessions.Sessions("tz-sessions", store)
}

// SessionGet 读取当前请求 Session 中的指定键；未启用 Session 时返回 nil。
func SessionGet(c *gin.Context, name string) any {
	session, err := getSession(c)
	if err != nil {
		return nil
	}
	return session.Get(name)
}

// getSession 从 Gin Context 安全提取已挂载的 Session 实例，未启用 Session 中间件时返回明确错误。
func getSession(c *gin.Context) (sessions.Session, error) {
	if c == nil {
		return nil, errors.New("gin context is nil")
	}
	value, ok := c.Get(sessions.DefaultKey)
	if !ok {
		return nil, errors.New("session middleware is not enabled")
	}
	session, ok := value.(sessions.Session)
	if !ok {
		return nil, errors.New("invalid session instance in context")
	}
	return session, nil
}

// SessionSet 写入并保存 Session，返回保存错误而不是终止进程。
func SessionSet(c *gin.Context, name string, body any) error {
	if body == nil {
		return nil
	}
	session, err := getSession(c)
	if err != nil {
		return err
	}
	session.Set(name, body)
	if err := session.Save(); err != nil {
		return fmt.Errorf("session save: %w", err)
	}
	return nil
}

// SessionUpdate 更新指定 Session 键值并保存。
func SessionUpdate(c *gin.Context, name string, body any) error {
	return SessionSet(c, name, body)
}

// SessionClear 清空当前 Session 并保存。
func SessionClear(c *gin.Context) error {
	session, err := getSession(c)
	if err != nil {
		return err
	}
	session.Clear()
	if err := session.Save(); err != nil {
		return fmt.Errorf("session save: %w", err)
	}
	return nil
}

// SessionDelete 删除指定 Session 键并保存。
func SessionDelete(c *gin.Context, name string) error {
	session, err := getSession(c)
	if err != nil {
		return err
	}
	session.Delete(name)
	if err := session.Save(); err != nil {
		return fmt.Errorf("session save: %w", err)
	}
	return nil
}
