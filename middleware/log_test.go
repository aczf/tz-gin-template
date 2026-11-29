package middleware

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/gin-gonic/gin"
)

type safeBuffer struct {
	mu  sync.Mutex
	buf bytes.Buffer
}

func (s *safeBuffer) Write(p []byte) (int, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.Write(p)
}

func (s *safeBuffer) String() string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.buf.String()
}

func TestAccessLog_ConcurrentAndNoSensitiveLeak(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logBuf safeBuffer
	l := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	r := gin.New()
	r.Use(RequestID())
	r.Use(AccessLog(l))
	r.POST("/echo", func(c *gin.Context) {
		var body struct {
			Secret string `json:"secret"`
		}
		if err := c.ShouldBindJSON(&body); err != nil {
			c.Status(http.StatusBadRequest)
			return
		}
		c.JSON(http.StatusOK, gin.H{"ok": true})
	})

	const total = 200
	var wg sync.WaitGroup
	for i := 0; i < total; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			req := httptest.NewRequest(http.MethodPost, "/echo?token=query-secret", strings.NewReader(`{"secret":"body-secret"}`))
			req.Header.Set("Content-Type", "application/json")
			req.Header.Set("Authorization", "Bearer header-secret")
			req.Header.Set("Cookie", "session=cookie-secret")
			w := httptest.NewRecorder()
			r.ServeHTTP(w, req)
			if w.Code != http.StatusOK {
				t.Errorf("expected 200, got %d", w.Code)
			}
			if w.Header().Get(RequestIDHeader) == "" {
				t.Errorf("expected %s response header", RequestIDHeader)
			}
		}()
	}
	wg.Wait()

	out := logBuf.String()
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if len(lines) != total {
		t.Fatalf("expected %d access log lines, got %d", total, len(lines))
	}
	for _, secret := range []string{"query-secret", "body-secret", "header-secret", "cookie-secret"} {
		if strings.Contains(out, secret) {
			t.Fatalf("access log leaked sensitive content %q", secret)
		}
	}
}

func TestRecovery_SingleResponseAndAlreadyWritten(t *testing.T) {
	gin.SetMode(gin.TestMode)
	var logBuf safeBuffer
	l := slog.New(slog.NewJSONHandler(&logBuf, &slog.HandlerOptions{Level: slog.LevelDebug}))

	r := gin.New()
	r.Use(RequestID())
	r.Use(AccessLog(l))
	r.Use(Recovery(l, true))
	r.GET("/panic", func(c *gin.Context) {
		panic("unexpected boom")
	})
	r.GET("/panic-after-write", func(c *gin.Context) {
		c.String(http.StatusAccepted, "partial")
		panic("late boom")
	})

	w1 := httptest.NewRecorder()
	req1 := httptest.NewRequest(http.MethodGet, "/panic", nil)
	r.ServeHTTP(w1, req1)
	if w1.Code != http.StatusInternalServerError {
		t.Fatalf("expected 500, got %d", w1.Code)
	}
	var payload map[string]any
	if err := json.Unmarshal(w1.Body.Bytes(), &payload); err != nil {
		t.Fatalf("expected JSON response, got %q: %v", w1.Body.String(), err)
	}
	if payload["code"] != float64(50000) || payload["requestId"] == "" {
		t.Fatalf("unexpected panic response: %v", payload)
	}

	w2 := httptest.NewRecorder()
	req2 := httptest.NewRequest(http.MethodGet, "/panic-after-write", nil)
	r.ServeHTTP(w2, req2)
	if w2.Code != http.StatusAccepted || w2.Body.String() != "partial" {
		t.Fatalf("expected partial response not overwritten, got code=%d body=%q", w2.Code, w2.Body.String())
	}

	lines := strings.Split(strings.TrimSpace(logBuf.String()), "\n")
	if len(lines) != 4 {
		t.Fatalf("expected 2 panic logs + 2 access logs (4 lines), got %d:\n%s", len(lines), logBuf.String())
	}
}

func TestRecovery_TypedNilNetworkError(t *testing.T) {
	var opErr *net.OpError
	var syscallErr *os.SyscallError
	for _, tc := range []struct {
		name string
		err  error
	}{
		{"nil network error", opErr},
		{"nil wrapped syscall error", &net.OpError{Err: syscallErr}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			gin.SetMode(gin.TestMode)
			var logBuf bytes.Buffer
			l := slog.New(slog.NewJSONHandler(&logBuf, nil))
			r := gin.New()
			r.Use(RequestID(), Recovery(l, false))
			r.GET("/", func(*gin.Context) { panic(tc.err) })

			w := httptest.NewRecorder()
			r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
			if w.Code != http.StatusInternalServerError {
				t.Fatalf("expected 500, got %d (%s)", w.Code, w.Body)
			}
		})
	}
}
