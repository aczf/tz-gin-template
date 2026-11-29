package logger

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"log/slog"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

func TestParseLevel(t *testing.T) {
	cases := []struct {
		in      string
		want    slog.Level
		wantErr bool
	}{
		{"", slog.LevelInfo, false},
		{"debug", slog.LevelDebug, false},
		{"INFO", slog.LevelInfo, false},
		{"warn", slog.LevelWarn, false},
		{"warning", slog.LevelWarn, false},
		{"error", slog.LevelError, false},
		{"trace", slog.LevelInfo, true},
	}

	for _, tc := range cases {
		got, err := ParseLevel(tc.in)
		if (err != nil) != tc.wantErr {
			t.Fatalf("ParseLevel(%q) err=%v, wantErr=%v", tc.in, err, tc.wantErr)
		}
		if !tc.wantErr && got != tc.want {
			t.Fatalf("ParseLevel(%q)=%v, want %v", tc.in, got, tc.want)
		}
	}
}

func TestNewFormatsAndFileRotation(t *testing.T) {
	var textBuf bytes.Buffer
	devLogger, _, err := New(Options{Level: "debug", Prod: false, Output: &textBuf})
	if err != nil {
		t.Fatalf("new dev logger: %v", err)
	}
	devLogger.Debug("dev hello", "k", "v")
	if !strings.Contains(textBuf.String(), "level=DEBUG") || !strings.Contains(textBuf.String(), "msg=\"dev hello\"") {
		t.Fatalf("unexpected dev text output: %s", textBuf.String())
	}

	var jsonBuf bytes.Buffer
	prodLogger, _, err := New(Options{Level: "info", Prod: true, Output: &jsonBuf})
	if err != nil {
		t.Fatalf("new prod logger: %v", err)
	}
	prodLogger.Debug("ignored debug")
	prodLogger.Info("prod hello", "count", 2)

	var decoded map[string]any
	if err := json.Unmarshal(bytes.TrimSpace(jsonBuf.Bytes()), &decoded); err != nil {
		t.Fatalf("expected valid JSON output, got %q: %v", jsonBuf.String(), err)
	}
	if decoded["msg"] != "prod hello" || decoded["level"] != "INFO" {
		t.Fatalf("unexpected JSON fields: %v", decoded)
	}

	logPath := filepath.Join(t.TempDir(), "nested", "app.log")
	fileLogger, closer, err := New(Options{
		Level:      "info",
		Prod:       true,
		FilePath:   logPath,
		MaxSizeMB:  1,
		MaxBackups: 2,
		MaxAgeDays: 1,
		Compress:   false,
	})
	if err != nil {
		t.Fatalf("new file logger: %v", err)
	}
	fileLogger.Info("written to file")
	if closer != nil {
		if err := closer.Close(); err != nil {
			t.Fatalf("close rotator: %v", err)
		}
	}

	data, err := os.ReadFile(logPath)
	if err != nil {
		t.Fatalf("read log file: %v", err)
	}
	if !strings.Contains(string(data), "written to file") {
		t.Fatalf("expected log file to contain message, got %q", string(data))
	}
}

func TestHelpersAndRequestIDContext(t *testing.T) {
	prev := slog.Default()
	t.Cleanup(func() { slog.SetDefault(prev) })

	var buf bytes.Buffer
	l, _, err := Init(Options{Level: "debug", Prod: true, Output: &buf})
	if err != nil {
		t.Fatalf("init logger: %v", err)
	}
	if l == nil {
		t.Fatalf("expected non-nil logger")
	}

	Infof("hello %s", "info")
	Warnf("hello %s", "warn")
	Errorf("hello %s", "error")
	Debugf("hello %s", "debug")

	ctx := WithRequestID(context.Background(), "req-abc")
	if got := RequestIDFromContext(ctx); got != "req-abc" {
		t.Fatalf("expected request_id req-abc, got %q", got)
	}
	FromContext(ctx).Info("ctx message")

	out := buf.String()
	for _, want := range []string{"hello info", "hello warn", "hello error", "hello debug", `"request_id":"req-abc"`} {
		if !strings.Contains(out, want) {
			t.Fatalf("expected output to contain %q, got %s", want, out)
		}
	}
}

func TestGormLoggerParamsFilterAndTrace(t *testing.T) {
	var buf bytes.Buffer
	l, _, err := New(Options{Level: "debug", Prod: true, Output: &buf})
	if err != nil {
		t.Fatalf("new logger: %v", err)
	}

	gl := NewGormLogger(l, "info").(*GormLogger)
	sqlText, params := gl.ParamsFilter(context.Background(), "SELECT * FROM users WHERE secret = ?", "s3cr3t")
	if sqlText != "SELECT * FROM users WHERE secret = ?" || params != nil {
		t.Fatalf("unexpected ParamsFilter output: sql=%q params=%v", sqlText, params)
	}

	ctx := WithRequestID(context.Background(), "req-db-1")
	gl.Trace(ctx, time.Now().Add(-300*time.Millisecond), func() (string, int64) {
		return "SELECT 1", 1
	}, nil)
	gl.Trace(ctx, time.Now(), func() (string, int64) {
		return "SELECT * FROM missing", 0
	}, gorm.ErrRecordNotFound)
	gl.Trace(ctx, time.Now(), func() (string, int64) {
		return "SELECT * FROM broken", 0
	}, errors.New("boom"))

	out := buf.String()
	if !strings.Contains(out, "gorm slow query") || !strings.Contains(out, "gorm query error") {
		t.Fatalf("expected slow and error logs, got %s", out)
	}
	if strings.Contains(out, "record not found") {
		t.Fatalf("expected ErrRecordNotFound to be ignored, got %s", out)
	}
	if gl.LogMode(gormlogger.Silent).(*GormLogger).level != gormlogger.Silent {
		t.Fatalf("expected LogMode to return updated copy")
	}
}
