package middleware

import (
	"net/http"
	"net/http/httptest"
	"template/config"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func TestSessionExpiresOnServer(t *testing.T) {
	gin.SetMode(gin.TestMode)
	synctest.Test(t, func(t *testing.T) {
		r := gin.New()
		r.Use(Session(&config.AppConfig{
			AppProd: true, SessionEnabled: true, AppSecret: "test-key-0123456789abcdef0123456789",
		}))
		r.POST("/session", func(c *gin.Context) {
			session := sessions.Default(c)
			session.Set("user", "test")
			if err := session.Save(); err != nil {
				c.Status(http.StatusInternalServerError)
				return
			}
			c.Status(http.StatusNoContent)
		})
		r.GET("/session", func(c *gin.Context) {
			if sessions.Default(c).Get("user") == nil {
				c.Status(http.StatusUnauthorized)
				return
			}
			c.Status(http.StatusNoContent)
		})

		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodPost, "https://example.com/session", nil))
		cookies := w.Result().Cookies()
		if w.Code != http.StatusNoContent || len(cookies) != 1 || !cookies[0].Secure || !cookies[0].HttpOnly || cookies[0].MaxAge != 1800 {
			t.Fatalf("expected a secure session cookie with a 30-minute lifetime, got status %d", w.Code)
		}
		checkSession := func(want int) {
			t.Helper()
			req := httptest.NewRequest(http.MethodGet, "https://example.com/session", nil)
			req.AddCookie(cookies[0])
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != want {
				t.Fatalf("expected session status %d, got %d", want, w.Code)
			}
		}
		checkSession(http.StatusNoContent)
		time.Sleep(30*time.Minute - time.Second)
		checkSession(http.StatusNoContent)
		time.Sleep(2 * time.Second)
		checkSession(http.StatusUnauthorized)
	})
}
