package router

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"template/common"
	"template/config"
	"template/service/validator"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
)

func TestServe_PortInUseReturnsError(t *testing.T) {
	occupied, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer occupied.Close()

	srv := &http.Server{
		Addr:    occupied.Addr().String(),
		Handler: http.NewServeMux(),
	}
	err = Serve(context.Background(), srv, time.Second, nil)
	if err == nil {
		t.Fatalf("expected error when port is already in use")
	}
}

func TestServeListener_GracefulShutdownWaitsInFlight(t *testing.T) {
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}

	started := make(chan struct{})
	release := make(chan struct{})
	var cleaned atomic.Bool

	mux := http.NewServeMux()
	mux.HandleFunc("/slow", func(w http.ResponseWriter, r *http.Request) {
		close(started)
		<-release
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("done"))
	})

	srv := &http.Server{Handler: mux}
	ctx, cancel := context.WithCancel(context.Background())

	serveDone := make(chan error, 1)
	go func() {
		serveDone <- ServeListener(ctx, ln, srv, 2*time.Second, func() error {
			cleaned.Store(true)
			return nil
		})
	}()

	respCh := make(chan *http.Response, 1)
	errCh := make(chan error, 1)
	go func() {
		resp, reqErr := http.Get("http://" + ln.Addr().String() + "/slow")
		if reqErr != nil {
			errCh <- reqErr
			return
		}
		respCh <- resp
	}()

	<-started
	cancel()

	// 在途请求尚未释放前，不应提前执行清理回调。
	time.Sleep(50 * time.Millisecond)
	if cleaned.Load() {
		t.Fatalf("cleanup must not run before in-flight request finishes")
	}

	close(release)

	select {
	case reqErr := <-errCh:
		t.Fatalf("in-flight request failed: %v", reqErr)
	case resp := <-respCh:
		body, _ := io.ReadAll(resp.Body)
		_ = resp.Body.Close()
		if resp.StatusCode != http.StatusOK || string(body) != "done" {
			t.Fatalf("unexpected response: %d %q", resp.StatusCode, string(body))
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for response")
	}

	select {
	case err := <-serveDone:
		if err != nil {
			t.Fatalf("expected clean shutdown, got %v", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatalf("timed out waiting for ServeListener")
	}

	if !cleaned.Load() {
		t.Fatalf("expected onShutdown cleanup to run")
	}
}

func TestEngine_RoutesAndMiddlewareRegression(t *testing.T) {
	gin.SetMode(gin.TestMode)
	if err := validator.InitValidator("zh"); err != nil {
		t.Fatalf("init validator: %v", err)
	}

	cfg, err := config.LoadFromEnv()
	if err != nil {
		t.Fatalf("load config: %v", err)
	}
	cfg.MaxBodyBytes = 16

	engine, err := NewEngine(cfg, nil)
	if err != nil {
		t.Fatalf("NewEngine failed: %v", err)
	}

	t.Run("GET /api/ success", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/?msg=3&page=1&limit=10", nil)
		engine.ServeHTTP(w, req)

		if w.Code != http.StatusOK {
			t.Fatalf("expected 200, got %d body=%s", w.Code, w.Body.String())
		}
		if w.Header().Get("X-Request-ID") == "" || w.Header().Get("X-Content-Type-Options") != "nosniff" {
			t.Fatalf("missing expected headers: %v", w.Header())
		}
		var resp common.Response
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal response: %v", err)
		}
		if resp.Code != common.CodeOK || resp.Data != "hello 3 times" || resp.RequestID == "" {
			t.Fatalf("unexpected response: %+v", resp)
		}
	})

	t.Run("GET /api/ non-integer msg returns 400", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/?msg=abc&page=1&limit=10", nil)
		engine.ServeHTTP(w, req)

		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400, got %d body=%s", w.Code, w.Body.String())
		}
		var resp common.Response
		if err := json.Unmarshal(w.Body.Bytes(), &resp); err != nil {
			t.Fatalf("unmarshal: %v", err)
		}
		if resp.Code != common.CodeInvalidParam {
			t.Fatalf("expected code %d, got %d", common.CodeInvalidParam, resp.Code)
		}
	})

	t.Run("GET /api/time future date success and past date 400", func(t *testing.T) {
		future := time.Now().AddDate(0, 0, 2).Format("2006-01-02")
		w := httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/time?date="+future, nil))
		if w.Code != http.StatusOK {
			t.Fatalf("expected 200 for future date, got %d body=%s", w.Code, w.Body.String())
		}

		past := time.Now().AddDate(0, 0, -2).Format("2006-01-02")
		w = httptest.NewRecorder()
		engine.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/api/time?date="+past, nil))
		if w.Code != http.StatusBadRequest {
			t.Fatalf("expected 400 for past date, got %d body=%s", w.Code, w.Body.String())
		}
	})

	t.Run("body limit returns 413", func(t *testing.T) {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodPost, "/api/", strings.NewReader(strings.Repeat("a", 32)))
		engine.ServeHTTP(w, req)
		if w.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("expected 413, got %d body=%s", w.Code, w.Body.String())
		}
	})
}

func TestEngine_InvalidCORSReturnsError(t *testing.T) {
	cfg := &config.AppConfig{AllowOrigins: "https://example.com | *", AllowCredentials: true}
	if _, err := NewEngine(cfg, nil); err == nil {
		t.Fatal("expected invalid CORS configuration to fail")
	}
}
