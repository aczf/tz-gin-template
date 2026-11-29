package middleware

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"template/common"
	"template/service/validator"

	"github.com/gin-gonic/gin"
)

func TestErrorMiddleware(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if err := validator.InitValidator("zh"); err != nil {
		t.Fatalf("init validator: %v", err)
	}

	var logBuf bytes.Buffer
	l := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	r := gin.New()
	r.Use(RequestID())
	r.Use(Error(l))

	r.POST("/validate", func(c *gin.Context) {
		var form struct {
			Name string `json:"name" binding:"required"`
		}
		if err := c.ShouldBindJSON(&form); err != nil {
			c.Error(err).SetType(gin.ErrorTypeBind)
			return
		}
		c.Status(http.StatusOK)
	})

	r.GET("/unauth", func(c *gin.Context) {
		c.Error(common.Unauthorized("", nil))
	})
	r.GET("/forbidden", func(c *gin.Context) {
		c.Error(common.Forbidden("", nil))
	})
	r.GET("/notfound", func(c *gin.Context) {
		c.Error(common.NotFound("", nil))
	})
	r.GET("/internal", func(c *gin.Context) {
		c.Error(errors.New("db password leaked"))
	})
	r.GET("/upstream-eof", func(c *gin.Context) {
		c.Error(io.EOF)
	})
	r.GET("/written", func(c *gin.Context) {
		c.String(http.StatusCreated, "created")
		c.Error(common.BadRequest("ignored", nil))
	})

	t.Run("validation 400", func(t *testing.T) {
		for _, body := range []string{`{}`, "", `{"name":`} {
			w := httptest.NewRecorder()
			req := httptest.NewRequest(http.MethodPost, "/validate", strings.NewReader(body))
			req.Header.Set("Content-Type", "application/json")
			r.ServeHTTP(w, req)
			if w.Code != http.StatusBadRequest {
				t.Fatalf("body %q: expected 400, got %d (%s)", body, w.Code, w.Body)
			}
		}
	})

	for _, tc := range []struct {
		path   string
		status int
		code   int
	}{
		{"/unauth", http.StatusUnauthorized, common.CodeUnauthorized},
		{"/forbidden", http.StatusForbidden, common.CodeForbidden},
		{"/notfound", http.StatusNotFound, common.CodeNotFound},
		{"/upstream-eof", http.StatusInternalServerError, common.CodeInternal},
	} {
		t.Run(tc.path, func(t *testing.T) {
			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, tc.path, nil))
			if w.Code != tc.status {
				t.Fatalf("expected %d, got %d", tc.status, w.Code)
			}
			var resp common.Response
			if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
				t.Fatalf("unmarshal: %v", err)
			}
			if resp.Code != tc.code || resp.RequestID == "" {
				t.Fatalf("unexpected resp: %+v", resp)
			}
		})
	}

	t.Run("internal error sanitized", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/internal", nil))
		if w.Code != http.StatusInternalServerError {
			t.Fatalf("expected 500, got %d", w.Code)
		}
		if strings.Contains(w.Body.String(), "db password leaked") {
			t.Fatalf("response leaked internal error: %s", w.Body.String())
		}
		if !strings.Contains(logBuf.String(), "db password leaked") {
			t.Fatalf("expected internal error in server log, got %s", logBuf.String())
		}
	})

	t.Run("already written response is preserved", func(t *testing.T) {
		w := httptest.NewRecorder()
		r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/written", nil))
		if w.Code != http.StatusCreated || w.Body.String() != "created" {
			t.Fatalf("expected written response preserved, got code=%d body=%q", w.Code, w.Body.String())
		}
	})
}
