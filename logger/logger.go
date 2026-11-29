package logger

import (
	"context"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/natefinch/lumberjack.v2"
)

type ctxKey struct{}

// Options 描述 slog 日志器的创建参数。
type Options struct {
	Level      string    // 日志级别：debug / info / warn / error
	Prod       bool      // 为 true 时输出 JSON 并仅写入轮转文件；为 false 时输出文本并同时打印到标准输出
	FilePath   string    // 可选日志文件路径，非空时启用 lumberjack 按大小轮转
	MaxSizeMB  int       // 单个日志文件最大体积（MB），<= 0 时默认 100MB
	MaxBackups int       // 保留的历史归档文件个数
	MaxAgeDays int       // 历史归档文件保留天数
	Compress   bool      // 是否使用 gzip 压缩历史归档
	Output     io.Writer // 自定义输出目标（优先于 FilePath 与标准输出，常用于测试注入）
}

// ParseLevel 将配置字符串解析为 slog.Level。
func ParseLevel(level string) (slog.Level, error) {
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "", "info":
		return slog.LevelInfo, nil
	case "debug":
		return slog.LevelDebug, nil
	case "warn", "warning":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return slog.LevelInfo, fmt.Errorf("invalid log level: %q", level)
	}
}

// New 根据 Options 创建 *slog.Logger；若启用了文件轮转，返回对应 io.Closer。
func New(opts Options) (*slog.Logger, io.Closer, error) {
	lvl, err := ParseLevel(opts.Level)
	if err != nil {
		return nil, nil, err
	}

	var (
		writer io.Writer
		closer io.Closer
	)

	// 输出目标优先级：显式 Output（测试/自定义） > FilePath（文件轮转） > os.Stdout
	switch {
	case opts.Output != nil:
		writer = opts.Output
	case strings.TrimSpace(opts.FilePath) != "":
		cleanPath := filepath.Clean(opts.FilePath)
		dir := filepath.Dir(cleanPath)
		if dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return nil, nil, fmt.Errorf("create log directory %q: %w", dir, err)
			}
		}
		maxSize := opts.MaxSizeMB
		if maxSize <= 0 {
			maxSize = 100
		}
		rotator := &lumberjack.Logger{
			Filename:   cleanPath,
			MaxSize:    maxSize,
			MaxBackups: opts.MaxBackups,
			MaxAge:     opts.MaxAgeDays,
			Compress:   opts.Compress,
		}
		if err := checkLogFile(cleanPath); err != nil {
			return nil, nil, err
		}
		closer = rotator
		// 开发模式双写终端与文件方便本地排查，生产模式仅写轮转文件避免重复采集
		if opts.Prod {
			writer = rotator
		} else {
			writer = io.MultiWriter(os.Stdout, rotator)
		}
	default:
		writer = os.Stdout
	}

	handlerOpts := &slog.HandlerOptions{Level: lvl}
	var h slog.Handler
	if opts.Prod {
		h = slog.NewJSONHandler(writer, handlerOpts)
	} else {
		h = slog.NewTextHandler(writer, handlerOpts)
	}

	return slog.New(h), closer, nil
}

// lumberjack 按需打开文件，先检查配置路径以便在启动时报告错误。
func checkLogFile(path string) error {
	info, err := os.Stat(path)
	if err == nil && !info.Mode().IsRegular() {
		return fmt.Errorf("log path %q must be a regular file", path)
	}
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		return fmt.Errorf("stat log file %q: %w", path, err)
	}
	file, err := os.OpenFile(path, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return fmt.Errorf("open log file %q: %w", path, err)
	}
	return file.Close()
}

// Init 创建日志器并设置为 slog 全局默认实例。
func Init(opts Options) (*slog.Logger, io.Closer, error) {
	l, closer, err := New(opts)
	if err != nil {
		return nil, nil, err
	}
	slog.SetDefault(l)
	return l, closer, nil
}

// WithRequestID 将 request_id 写入 context。
func WithRequestID(ctx context.Context, id string) context.Context {
	if ctx == nil {
		ctx = context.Background()
	}
	return context.WithValue(ctx, ctxKey{}, id)
}

// RequestIDFromContext 从 context 提取 request_id。
func RequestIDFromContext(ctx context.Context) string {
	if ctx == nil {
		return ""
	}
	id, _ := ctx.Value(ctxKey{}).(string)
	return id
}

// FromContext 返回附带 request_id 属性的默认 logger。
func FromContext(ctx context.Context) *slog.Logger {
	l := slog.Default()
	if id := RequestIDFromContext(ctx); id != "" {
		return l.With("request_id", id)
	}
	return l
}

// Infof 使用全局默认 slog 输出信息级别日志。
func Infof(format string, args ...any) {
	slog.Default().Info(fmt.Sprintf(format, args...))
}

// Warnf 使用全局默认 slog 输出警告级别日志。
func Warnf(format string, args ...any) {
	slog.Default().Warn(fmt.Sprintf(format, args...))
}

// Errorf 使用全局默认 slog 输出错误级别日志。
func Errorf(format string, args ...any) {
	slog.Default().Error(fmt.Sprintf(format, args...))
}

// Debugf 使用全局默认 slog 输出调试级别日志。
func Debugf(format string, args ...any) {
	slog.Default().Debug(fmt.Sprintf(format, args...))
}
