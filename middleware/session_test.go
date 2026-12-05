package middleware

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"template/config"
	"testing"
	"testing/synctest"
	"time"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

type testProfile struct {
	ID    int
	Name  string
	Roles []string
	Meta  map[string]any
}

func init() {
	RegisterSessionTypes(testProfile{})
}

func setupSessionRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	store := cookie.NewStore([]byte("0123456789abcdef0123456789abcdef"))
	r.Use(sessions.Sessions("mysession", store))
	return r
}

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

func TestSession_ComplexStructAndLifecycle(t *testing.T) {
	r := setupSessionRouter()

	profile := testProfile{
		ID:    101,
		Name:  "bob",
		Roles: []string{"admin", "user"},
		Meta:  map[string]any{"age": 30, "active": true},
	}

	r.POST("/set_struct", func(c *gin.Context) {
		if err := SessionSet(c, "profile", profile); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "ok")
	})

	r.GET("/get_struct", func(c *gin.Context) {
		val := SessionGet(c, "profile")
		if val == nil {
			c.String(http.StatusNotFound, "not found")
			return
		}
		p, ok := val.(testProfile)
		if !ok {
			c.String(http.StatusInternalServerError, "type error")
			return
		}
		c.JSON(http.StatusOK, p)
	})

	r.POST("/update_struct", func(c *gin.Context) {
		val := SessionGet(c, "profile")
		if val == nil {
			c.String(http.StatusNotFound, "not found")
			return
		}
		p := val.(testProfile)
		p.Name = "alice"
		p.Meta["age"] = 31
		if err := SessionUpdate(c, "profile", p); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "updated")
	})

	r.POST("/delete_struct", func(c *gin.Context) {
		if err := SessionDelete(c, "profile"); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "deleted")
	})

	r.POST("/clear", func(c *gin.Context) {
		if err := SessionClear(c); err != nil {
			c.String(http.StatusInternalServerError, err.Error())
			return
		}
		c.String(http.StatusOK, "cleared")
	})

	// set struct
	req := httptest.NewRequest(http.MethodPost, "/set_struct", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("set struct failed: %d %s", w.Code, w.Body.String())
	}
	cookieVal := w.Header().Get("Set-Cookie")
	if cookieVal == "" {
		t.Fatalf("expected Set-Cookie after SessionSet")
	}

	// read-only GET should not issue a new Set-Cookie
	req = httptest.NewRequest(http.MethodGet, "/get_struct", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Header().Get("Set-Cookie") != "" {
		t.Fatalf("expected read-only request not to re-issue Set-Cookie, got %q", w.Header().Get("Set-Cookie"))
	}
	if !strings.Contains(w.Body.String(), "bob") {
		t.Fatalf("get struct failed: %s", w.Body.String())
	}

	// update struct
	req = httptest.NewRequest(http.MethodPost, "/update_struct", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if newCookie := w.Header().Get("Set-Cookie"); newCookie != "" {
		cookieVal = newCookie
	}
	if w.Code != http.StatusOK {
		t.Fatalf("update struct failed: %d", w.Code)
	}

	// get updated struct
	req = httptest.NewRequest(http.MethodGet, "/get_struct", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if !strings.Contains(w.Body.String(), "alice") || !strings.Contains(w.Body.String(), "31") {
		t.Fatalf("get updated struct failed: %s", w.Body.String())
	}

	// delete key
	req = httptest.NewRequest(http.MethodPost, "/delete_struct", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if newCookie := w.Header().Get("Set-Cookie"); newCookie != "" {
		cookieVal = newCookie
	}

	req = httptest.NewRequest(http.MethodGet, "/get_struct", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusNotFound {
		t.Fatalf("expected 404 after delete, got %d", w.Code)
	}

	// clear session
	req = httptest.NewRequest(http.MethodPost, "/clear", nil)
	req.Header.Set("Cookie", cookieVal)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK {
		t.Fatalf("clear failed: %d", w.Code)
	}
}

func TestSession_WithoutMiddlewareReturnsError(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.GET("/no-session", func(c *gin.Context) {
		if got := SessionGet(c, "k"); got != nil {
			t.Fatalf("expected nil from SessionGet, got %v", got)
		}
		if err := SessionSet(c, "k", "v"); err == nil {
			t.Fatalf("expected error from SessionSet without middleware")
		}
		if err := SessionDelete(c, "k"); err == nil {
			t.Fatalf("expected error from SessionDelete without middleware")
		}
		if err := SessionClear(c); err == nil {
			t.Fatalf("expected error from SessionClear without middleware")
		}
		c.Status(http.StatusOK)
	})

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/no-session", nil))
	if w.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d", w.Code)
	}
}
