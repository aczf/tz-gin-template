package middleware

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"template/config"
	"testing"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

func TestSecurityHeadersAndBodyLimit(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.Use(SecurityHeaders())
	r.Use(BodyLimit(8))
	r.Use(Error(nil))

	r.POST("/upload", func(c *gin.Context) {
		data, err := io.ReadAll(c.Request.Body)
		if err != nil {
			c.Error(err)
			return
		}
		c.String(http.StatusOK, string(data))
	})

	t.Run("within limit includes security headers", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader("hello"))
		r.ServeHTTP(w, req)
		if w.Code != http.StatusOK || w.Body.String() != "hello" {
			t.Fatalf("expected 200 hello, got %d %q", w.Code, w.Body.String())
		}
		if w.Header().Get("X-Content-Type-Options") != "nosniff" || w.Header().Get("X-Frame-Options") != "DENY" {
			t.Fatalf("missing security headers: %v", w.Header())
		}
	})

	t.Run("explicit ContentLength exceeds limit", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader("0123456789"))
		r.ServeHTTP(w, req)
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413, got %d", w.Code)
		}
	})

	t.Run("unknown ContentLength stream exceeds limit", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/upload", strings.NewReader("0123456789"))
		req.ContentLength = -1
		r.ServeHTTP(w, req)
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413 for chunked/unknown length body, got %d", w.Code)
		}
	})
}

func TestCORSAndSessionMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)

	if _, err := CORS(nil); err == nil {
		t.Fatal("expected CORS(nil) to fail")
	}
	if _, err := CORS(&config.AppConfig{AllowOrigins: "*", AllowCredentials: true}); err == nil {
		t.Fatal("expected invalid CORS config to fail")
	}

	corsMw, err := CORS(&config.AppConfig{
		AllowOrigins: "https://example.com",
		AllowHeaders: "Origin|Content-Type",
	})
	if err != nil {
		t.Fatalf("expected valid CORS config to succeed: %v", err)
	}

	r := gin.New()
	r.Use(corsMw)
	r.Use(Session(&config.AppConfig{SessionEnabled: false}))
	r.GET("/ping", func(c *gin.Context) {
		if _, exists := c.Get(sessions.DefaultKey); exists {
			t.Error("expected no session instance when SessionEnabled is false")
		}
		c.String(http.StatusOK, "pong")
	})

	req := httptest.NewRequest(http.MethodGet, "http://api.local/ping", nil)
	req.Header.Set("Origin", "https://example.com")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusOK || w.Header().Get("Access-Control-Allow-Origin") != "https://example.com" {
		t.Fatalf("unexpected CORS/Session response: code=%d headers=%v", w.Code, w.Header())
	}
}
