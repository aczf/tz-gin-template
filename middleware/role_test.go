package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"template/controller"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func TestCheckRole(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	r.Use(sessions.Sessions("tz-sessions", store))
	r.Use(Error(nil))

	r.POST("/login-user", func(c *gin.Context) {
		_ = controller.SessionSet(c, "user-session", controller.UserSession{ID: 1, Username: "u", Level: 1})
		c.Status(http.StatusOK)
	})
	r.POST("/login-admin", func(c *gin.Context) {
		_ = controller.SessionSet(c, "user-session", controller.UserSession{ID: 2, Username: "a", Level: 10})
		c.Status(http.StatusOK)
	})
	r.POST("/login-corrupt", func(c *gin.Context) {
		_ = controller.SessionSet(c, "user-session", "not-a-user-session")
		c.Status(http.StatusOK)
	})
	r.GET("/admin", CheckRole(5), func(c *gin.Context) {
		c.String(http.StatusOK, "welcome")
	})

	// 未登录 -> 401
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/admin", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 when unauthenticated, got %d", w.Code)
	}

	// 会话类型异常 -> 401（不 panic）
	wLogin := httptest.NewRecorder()
	r.ServeHTTP(wLogin, httptest.NewRequest(http.MethodPost, "/login-corrupt", nil))
	reqCorrupt := httptest.NewRequest(http.MethodGet, "/admin", nil)
	reqCorrupt.Header.Set("Cookie", wLogin.Header().Get("Set-Cookie"))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, reqCorrupt)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 for corrupt session type, got %d", w.Code)
	}

	// 权限不足 -> 403
	wUser := httptest.NewRecorder()
	r.ServeHTTP(wUser, httptest.NewRequest(http.MethodPost, "/login-user", nil))
	reqUser := httptest.NewRequest(http.MethodGet, "/admin", nil)
	reqUser.Header.Set("Cookie", wUser.Header().Get("Set-Cookie"))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, reqUser)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for insufficient level, got %d", w.Code)
	}

	// 权限足够 -> 200
	wAdmin := httptest.NewRecorder()
	r.ServeHTTP(wAdmin, httptest.NewRequest(http.MethodPost, "/login-admin", nil))
	reqAdmin := httptest.NewRequest(http.MethodGet, "/admin", nil)
	reqAdmin.Header.Set("Cookie", wAdmin.Header().Get("Set-Cookie"))
	w = httptest.NewRecorder()
	r.ServeHTTP(w, reqAdmin)
	if w.Code != http.StatusOK || w.Body.String() != "welcome" {
		t.Fatalf("expected 200 welcome, got %d %q", w.Code, w.Body.String())
	}
}
