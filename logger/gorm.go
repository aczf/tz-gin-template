package logger

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"time"

	"gorm.io/gorm"
	gormlogger "gorm.io/gorm/logger"
)

// 默认慢查询告警阈值，超过该耗时且日志级别允许时记为 Warn。
const defaultSlowThreshold = 200 * time.Millisecond

// GormLogger 将 GORM 日志适配到标准库 log/slog。
type GormLogger struct {
	log           *slog.Logger
	level         gormlogger.LogLevel
	slowThreshold time.Duration
}

// NewGormLogger 创建基于 *slog.Logger 的 GORM 日志适配器。
func NewGormLogger(l *slog.Logger, level string) gormlogger.Interface {
	if l == nil {
		l = slog.Default()
	}

	lvl := gormlogger.Info
	switch strings.ToLower(strings.TrimSpace(level)) {
	case "silent":
		lvl = gormlogger.Silent
	case "error":
		lvl = gormlogger.Error
	case "warn", "warning":
		lvl = gormlogger.Warn
	case "info", "debug", "":
		lvl = gormlogger.Info
	}

	return &GormLogger{
		log:           l,
		level:         lvl,
		slowThreshold: defaultSlowThreshold,
	}
}

// LogMode 返回修改了日志级别的浅拷贝实例，满足 GORM 会话级调整需求且不污染原配置。
func (g *GormLogger) LogMode(level gormlogger.LogLevel) gormlogger.Interface {
	copyLogger := *g
	copyLogger.level = level
	return &copyLogger
}

// ParamsFilter 让 GORM 在生成日志时保留 SQL 占位符，避免输出绑定参数值。
func (g *GormLogger) ParamsFilter(_ context.Context, sql string, _ ...any) (string, []any) {
	return sql, nil
}

// Info 输出 GORM 信息级日志，并从 ctx 关联 request_id。
func (g *GormLogger) Info(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Info {
		g.withCtx(ctx).InfoContext(ctx, fmt.Sprintf(msg, data...))
	}
}

// Warn 输出 GORM 警告级日志，并从 ctx 关联 request_id。
func (g *GormLogger) Warn(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Warn {
		g.withCtx(ctx).WarnContext(ctx, fmt.Sprintf(msg, data...))
	}
}

// Error 输出 GORM 错误级日志，并从 ctx 关联 request_id。
func (g *GormLogger) Error(ctx context.Context, msg string, data ...any) {
	if g.level >= gormlogger.Error {
		g.withCtx(ctx).ErrorContext(ctx, fmt.Sprintf(msg, data...))
	}
}

// Trace 按优先级记录每条 SQL 执行情况：错误（忽略未命中） > 慢查询 > 普通查询调试日志。
func (g *GormLogger) Trace(ctx context.Context, begin time.Time, fc func() (string, int64), err error) {
	if g.level <= gormlogger.Silent {
		return
	}

	elapsed := time.Since(begin)
	l := g.withCtx(ctx)

	switch {
	case err != nil && g.level >= gormlogger.Error && !errors.Is(err, gorm.ErrRecordNotFound):
		sql, rows := fc()
		l.ErrorContext(ctx, "gorm query error",
			"err", err,
			"elapsed_ms", elapsed.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)
	case g.slowThreshold > 0 && elapsed > g.slowThreshold && g.level >= gormlogger.Warn:
		sql, rows := fc()
		l.WarnContext(ctx, "gorm slow query",
			"elapsed_ms", elapsed.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)
	case g.level >= gormlogger.Info:
		sql, rows := fc()
		l.DebugContext(ctx, "gorm query",
			"elapsed_ms", elapsed.Milliseconds(),
			"rows", rows,
			"sql", sql,
		)
	}
}

// withCtx 返回附加了请求追踪 ID（若存在）的 logger。
func (g *GormLogger) withCtx(ctx context.Context) *slog.Logger {
	l := g.log
	if l == nil {
		l = slog.Default()
	}
	if id := RequestIDFromContext(ctx); id != "" {
		return l.With("request_id", id)
	}
	return l
}
