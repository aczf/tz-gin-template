package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"strconv"
	"strings"
	"template/logger"
	"time"

	"github.com/joho/godotenv"
)

// DefaultDevSecret 为开发模式未配置 APP_SECRET 时使用的占位密钥，禁止用于生产环境。
const DefaultDevSecret = "dev-secret-change-in-production"

// weakSecrets 列出常见示例与空密钥，防止直接沿用模板默认值上线。
var weakSecrets = map[string]struct{}{
	"":                        {},
	DefaultDevSecret:          {},
	"gin-example:secret":      {},
	"templete":                {},
	"template":                {},
	"change-me":               {},
	"change-me-in-production": {},
}

// AppConfig 保存应用运行所需的显式配置，由启动入口统一解析并向各层传递。
type AppConfig struct {
	// 应用基础配置
	AppProd        bool
	AppMode        string
	AppAddr        string
	AppSecret      string
	SessionEnabled bool
	AppLanguage    string

	// 日志与轮转配置
	LogLevel      string
	LogFile       string
	LogMaxSizeMB  int
	LogMaxBackups int
	LogMaxAgeDays int
	LogCompress   bool

	// CORS、可信代理与请求体安全配置
	AllowOrigins     string
	AllowHeaders     string
	AllowCredentials bool
	TrustedProxies   []string
	MaxBodyBytes     int64

	// HTTP 服务端超时配置
	HTTPReadHeaderTimeout time.Duration
	HTTPReadTimeout       time.Duration
	HTTPWriteTimeout      time.Duration
	HTTPIdleTimeout       time.Duration
	HTTPShutdownTimeout   time.Duration

	// MySQL 连接与连接池配置
	MysqlDSN          string
	MysqlHost         string
	MysqlPort         string
	MysqlName         string
	MysqlUser         string
	MysqlPass         string
	DBMaxIdleConns    int
	DBMaxOpenConns    int
	DBConnMaxLifetime time.Duration
}

// Load 按顺序尝试加载可选的 .env 文件（若存在），再从环境变量解析配置。
// 进程已有环境变量优先级高于 .env 文件。
func Load(envFiles ...string) (*AppConfig, error) {
	if len(envFiles) == 0 {
		envFiles = []string{".env"}
	}

	for _, file := range envFiles {
		if file == "" {
			continue
		}
		if _, err := os.Stat(file); err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("stat env file %q: %w", file, err)
		}
		if err := godotenv.Load(file); err != nil {
			return nil, fmt.Errorf("load env file %q: %w", file, err)
		}
	}

	return LoadFromEnv()
}

// LoadFromEnv 直接从当前进程环境变量解析并校验配置。
func LoadFromEnv() (*AppConfig, error) {
	appProd, err := envBool("APP_PROD", false)
	if err != nil {
		return nil, err
	}

	sessionEnabled, err := envBool("APP_SESSION_ENABLED", true)
	if err != nil {
		return nil, err
	}

	appMode := "debug"
	if appProd {
		appMode = "release"
	}

	// 生产环境启用 Session 时强制校验签名密钥强度，避免使用弱默认密钥伪造 Cookie
	appSecret := strings.TrimSpace(os.Getenv("APP_SECRET"))
	if appProd && sessionEnabled {
		if _, weak := weakSecrets[appSecret]; weak || len(appSecret) < 32 {
			return nil, errors.New("APP_SECRET must be a strong non-default value of at least 32 bytes in production when session is enabled")
		}
	} else if appSecret == "" {
		appSecret = DefaultDevSecret
	}

	readHeaderTimeout, err := envDurationPos("HTTP_READ_HEADER_TIMEOUT", 5*time.Second)
	if err != nil {
		return nil, err
	}
	readTimeout, err := envDurationPos("HTTP_READ_TIMEOUT", 15*time.Second)
	if err != nil {
		return nil, err
	}
	writeTimeout, err := envDurationPos("HTTP_WRITE_TIMEOUT", 30*time.Second)
	if err != nil {
		return nil, err
	}
	idleTimeout, err := envDurationPos("HTTP_IDLE_TIMEOUT", 60*time.Second)
	if err != nil {
		return nil, err
	}
	shutdownTimeout, err := envDurationPos("HTTP_SHUTDOWN_TIMEOUT", 10*time.Second)
	if err != nil {
		return nil, err
	}

	logLevel := envOr("APP_LOG_LEVEL", "info")
	if _, err := logger.ParseLevel(logLevel); err != nil {
		return nil, fmt.Errorf("invalid APP_LOG_LEVEL: %w", err)
	}
	logMaxSizeMB, err := envIntNonNeg("APP_LOG_MAX_SIZE_MB", 100)
	if err != nil {
		return nil, err
	}
	logMaxBackups, err := envIntNonNeg("APP_LOG_MAX_BACKUPS", 5)
	if err != nil {
		return nil, err
	}
	logMaxAgeDays, err := envIntNonNeg("APP_LOG_MAX_AGE_DAYS", 7)
	if err != nil {
		return nil, err
	}
	logCompress, err := envBool("APP_LOG_COMPRESS", true)
	if err != nil {
		return nil, err
	}

	trustedProxies, err := parseTrustedProxies(os.Getenv("APP_TRUSTED_PROXIES"))
	if err != nil {
		return nil, err
	}
	maxBodyBytes, err := envInt64Pos("HTTP_MAX_BODY_BYTES", 1<<20)
	if err != nil {
		return nil, err
	}

	allowCredentials, err := envBool("APP_ALLOW_CREDENTIALS", false)
	if err != nil {
		return nil, err
	}

	dbMaxIdleConns, err := envIntNonNeg("APP_MYSQL_MAX_IDLE_CONNS", 10)
	if err != nil {
		return nil, err
	}
	dbMaxOpenConns, err := envIntNonNeg("APP_MYSQL_MAX_OPEN_CONNS", 100)
	if err != nil {
		return nil, err
	}
	dbConnMaxLifetime, err := envDurationNonNeg("APP_MYSQL_CONN_MAX_LIFETIME", 30*time.Minute)
	if err != nil {
		return nil, err
	}

	cfg := &AppConfig{
		AppProd:               appProd,
		AppMode:               appMode,
		AppAddr:               envOr("APP_ADDR", ":8088"),
		AppSecret:             appSecret,
		SessionEnabled:        sessionEnabled,
		AppLanguage:           envOr("APP_LANGUAGE", "zh"),
		LogLevel:              logLevel,
		LogFile:               strings.TrimSpace(os.Getenv("APP_LOG_FILE")),
		LogMaxSizeMB:          logMaxSizeMB,
		LogMaxBackups:         logMaxBackups,
		LogMaxAgeDays:         logMaxAgeDays,
		LogCompress:           logCompress,
		AllowOrigins:          envOr("APP_ALLOW_ORIGINS", "*"),
		AllowHeaders:          envOr("APP_ALLOW_HEADERS", "Origin|Content-Length|Content-Type|Authorization"),
		AllowCredentials:      allowCredentials,
		TrustedProxies:        trustedProxies,
		MaxBodyBytes:          maxBodyBytes,
		HTTPReadHeaderTimeout: readHeaderTimeout,
		HTTPReadTimeout:       readTimeout,
		HTTPWriteTimeout:      writeTimeout,
		HTTPIdleTimeout:       idleTimeout,
		HTTPShutdownTimeout:   shutdownTimeout,
		MysqlDSN:              strings.TrimSpace(os.Getenv("APP_MYSQL_DSN")),
		MysqlHost:             envOr("APP_MYSQL_HOST", "127.0.0.1"),
		MysqlPort:             envOr("APP_MYSQL_PORT", "3306"),
		MysqlName:             envOr("APP_MYSQL_NAME", "template"),
		MysqlUser:             envOr("APP_MYSQL_USER", "root"),
		MysqlPass:             os.Getenv("APP_MYSQL_PASS"),
		DBMaxIdleConns:        dbMaxIdleConns,
		DBMaxOpenConns:        dbMaxOpenConns,
		DBConnMaxLifetime:     dbConnMaxLifetime,
	}

	if _, err := corsConfig(cfg); err != nil {
		return nil, err
	}
	return cfg, nil
}

// lookupTrimmedEnv 读取环境变量并去除首尾空白；未设置或仅含空白时返回 ok=false。
func lookupTrimmedEnv(key string) (raw, trimmed string, ok bool) {
	raw, exists := os.LookupEnv(key)
	if !exists {
		return "", "", false
	}
	trimmed = strings.TrimSpace(raw)
	if trimmed == "" {
		return "", "", false
	}
	return raw, trimmed, true
}

// envOr 读取非空白字符串环境变量，未设置或仅含空白时返回默认值。
func envOr(key, fallback string) string {
	if _, trimmed, ok := lookupTrimmedEnv(key); ok {
		return trimmed
	}
	return fallback
}

// envBool 按标准布尔字面量解析环境变量（如 true/false/1/0），留空返回默认值。
func envBool(key string, fallback bool) (bool, error) {
	raw, trimmed, ok := lookupTrimmedEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.ParseBool(trimmed)
	if err != nil {
		return false, fmt.Errorf("invalid boolean value for %s: %q", key, raw)
	}
	return parsed, nil
}

// envIntNonNeg 解析非负整数环境变量（允许 0），非法格式或负数返回错误。
func envIntNonNeg(key string, fallback int) (int, error) {
	raw, trimmed, ok := lookupTrimmedEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.Atoi(trimmed)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("invalid non-negative integer for %s: %q", key, raw)
	}
	return parsed, nil
}

// envDurationNonNeg 解析非负时间间隔环境变量（如 30m，0 表示不限制）。
func envDurationNonNeg(key string, fallback time.Duration) (time.Duration, error) {
	raw, trimmed, ok := lookupTrimmedEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(trimmed)
	if err != nil || parsed < 0 {
		return 0, fmt.Errorf("invalid non-negative duration for %s: %q", key, raw)
	}
	return parsed, nil
}

// envDurationPos 解析严格大于 0 的时间间隔环境变量（如超时配置）。
func envDurationPos(key string, fallback time.Duration) (time.Duration, error) {
	raw, trimmed, ok := lookupTrimmedEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := time.ParseDuration(trimmed)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid positive duration for %s: %q", key, raw)
	}
	return parsed, nil
}

// envInt64Pos 解析严格大于 0 的 64 位整数环境变量（如请求体字节上限）。
func envInt64Pos(key string, fallback int64) (int64, error) {
	raw, trimmed, ok := lookupTrimmedEnv(key)
	if !ok {
		return fallback, nil
	}
	parsed, err := strconv.ParseInt(trimmed, 10, 64)
	if err != nil || parsed <= 0 {
		return 0, fmt.Errorf("invalid positive int64 for %s: %q", key, raw)
	}
	return parsed, nil
}

// parseTrustedProxies 解析以 `|` 分隔的可信反向代理 IP 或 CIDR 列表。
func parseTrustedProxies(raw string) ([]string, error) {
	proxies := split(raw)
	if len(proxies) == 0 {
		return nil, nil
	}
	for _, item := range proxies {
		// 拒绝携带接口区域标识（如 %eth0）的地址，与 Gin SetTrustedProxies 的 IP 解析要求保持一致
		if addr, err := netip.ParseAddr(item); err != nil || addr.Zone() != "" {
			if _, cidrErr := netip.ParsePrefix(item); cidrErr != nil {
				return nil, fmt.Errorf("invalid APP_TRUSTED_PROXIES entry %q: must be IP or CIDR", item)
			}
		}
	}
	return proxies, nil
}
