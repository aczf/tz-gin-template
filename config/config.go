package config

import (
	"errors"
	"fmt"
	"net/netip"
	"os"
	"regexp"
	"runtime"
	"strings"
	"template/logger"
	"time"

	"github.com/caarlos0/env/v11"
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
	AppProd        bool   `env:"APP_PROD" envDefault:"false"`
	AppMode        string // 由 AppProd 派生（debug / release）
	AppAddr        string `env:"APP_ADDR" envDefault:":8088"`
	AppSecret      string `env:"APP_SECRET"`
	SessionEnabled bool   `env:"APP_SESSION_ENABLED" envDefault:"true"`
	AppLanguage    string `env:"APP_LANGUAGE" envDefault:"zh"`

	// 日志与轮转配置
	LogLevel      string `env:"APP_LOG_LEVEL" envDefault:"info"`
	LogFile       string `env:"APP_LOG_FILE"`
	LogMaxSizeMB  int    `env:"APP_LOG_MAX_SIZE_MB" envDefault:"100"`
	LogMaxBackups int    `env:"APP_LOG_MAX_BACKUPS" envDefault:"5"`
	LogMaxAgeDays int    `env:"APP_LOG_MAX_AGE_DAYS" envDefault:"7"`
	LogCompress   bool   `env:"APP_LOG_COMPRESS" envDefault:"true"`

	// CORS、可信代理与请求体安全配置
	AllowOrigins     string   `env:"APP_ALLOW_ORIGINS" envDefault:"*"`
	AllowHeaders     string   `env:"APP_ALLOW_HEADERS" envDefault:"Origin|Content-Length|Content-Type|Authorization"`
	AllowCredentials bool     `env:"APP_ALLOW_CREDENTIALS" envDefault:"false"`
	TrustedProxies   []string `env:"APP_TRUSTED_PROXIES" envSeparator:"|"`
	MaxBodyBytes     int64    `env:"HTTP_MAX_BODY_BYTES" envDefault:"1048576"`

	// HTTP 服务端超时配置
	HTTPReadHeaderTimeout time.Duration `env:"HTTP_READ_HEADER_TIMEOUT" envDefault:"5s"`
	HTTPReadTimeout       time.Duration `env:"HTTP_READ_TIMEOUT" envDefault:"15s"`
	HTTPWriteTimeout      time.Duration `env:"HTTP_WRITE_TIMEOUT" envDefault:"30s"`
	HTTPIdleTimeout       time.Duration `env:"HTTP_IDLE_TIMEOUT" envDefault:"60s"`
	HTTPShutdownTimeout   time.Duration `env:"HTTP_SHUTDOWN_TIMEOUT" envDefault:"10s"`

	// MySQL 连接与连接池配置
	MysqlDSN          string        `env:"APP_MYSQL_DSN"`
	MysqlHost         string        `env:"APP_MYSQL_HOST" envDefault:"127.0.0.1"`
	MysqlPort         string        `env:"APP_MYSQL_PORT" envDefault:"3306"`
	MysqlName         string        `env:"APP_MYSQL_NAME" envDefault:"template"`
	MysqlUser         string        `env:"APP_MYSQL_USER" envDefault:"root"`
	MysqlPass         string        `env:"APP_MYSQL_PASS"`
	DBMaxIdleConns    int           `env:"APP_MYSQL_MAX_IDLE_CONNS" envDefault:"10"`
	DBMaxOpenConns    int           `env:"APP_MYSQL_MAX_OPEN_CONNS" envDefault:"100"`
	DBConnMaxLifetime time.Duration `env:"APP_MYSQL_CONN_MAX_LIFETIME" envDefault:"30m"`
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
		values, err := godotenv.Read(file)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return nil, fmt.Errorf("load env file %q: %w", file, err)
		}
		for key, value := range values {
			// 按操作系统的规则判断变量是否已设置，保留进程环境的优先级。
			if _, exists := os.LookupEnv(key); !exists {
				if err := os.Setenv(key, value); err != nil {
					return nil, fmt.Errorf("set %q from env file %q: %w", key, file, err)
				}
			}
		}
	}

	return LoadFromEnv()
}

// LoadFromEnv 直接从当前进程环境变量解析并校验配置。
func LoadFromEnv() (*AppConfig, error) {
	cfg, err := env.ParseAsWithOptions[AppConfig](env.Options{
		Environment: normalizedEnv(),
	})
	if err != nil {
		return nil, err
	}
	if err := validateAndNormalize(&cfg); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// normalizedEnv 构造传给 env 解析器的键值映射：
// 保留 APP_MYSQL_PASS 原值；其余环境变量去除首尾空白，仅含空白时忽略以触发 envDefault 回退。
func normalizedEnv() map[string]string {
	rawEnv := os.Environ()
	out := make(map[string]string, len(rawEnv))
	for _, entry := range rawEnv {
		key, val, ok := strings.Cut(entry, "=")
		if !ok {
			continue
		}
		// Windows 环境变量名不区分大小写，解析器按标签名精确查找。
		if runtime.GOOS == "windows" {
			key = strings.ToUpper(key)
		}
		if key == "APP_MYSQL_PASS" {
			out[key] = val
			continue
		}
		trimmed := strings.TrimSpace(val)
		if trimmed == "" {
			continue
		}
		out[key] = trimmed
	}
	return out
}

// validateAndNormalize 完成派生字段计算、范围检查、强密钥验证与格式清洗。
func validateAndNormalize(cfg *AppConfig) error {
	if cfg.AppProd {
		cfg.AppMode = "release"
	} else {
		cfg.AppMode = "debug"
	}

	// 生产环境启用 Session 时强制校验签名密钥强度，避免使用弱默认密钥伪造 Cookie
	if cfg.AppProd && cfg.SessionEnabled {
		if _, weak := weakSecrets[cfg.AppSecret]; weak || len(cfg.AppSecret) < 32 {
			return errors.New("APP_SECRET must be a strong non-default value of at least 32 bytes in production when session is enabled")
		}
	} else if cfg.AppSecret == "" {
		cfg.AppSecret = DefaultDevSecret
	}

	if _, err := logger.ParseLevel(cfg.LogLevel); err != nil {
		return fmt.Errorf("invalid APP_LOG_LEVEL: %w", err)
	}

	for _, check := range []struct {
		name string
		val  int
	}{
		{"APP_LOG_MAX_SIZE_MB", cfg.LogMaxSizeMB},
		{"APP_LOG_MAX_BACKUPS", cfg.LogMaxBackups},
		{"APP_LOG_MAX_AGE_DAYS", cfg.LogMaxAgeDays},
		{"APP_MYSQL_MAX_IDLE_CONNS", cfg.DBMaxIdleConns},
		{"APP_MYSQL_MAX_OPEN_CONNS", cfg.DBMaxOpenConns},
	} {
		if check.val < 0 {
			return fmt.Errorf("%s must be non-negative: %d", check.name, check.val)
		}
	}
	if cfg.DBConnMaxLifetime < 0 {
		return fmt.Errorf("APP_MYSQL_CONN_MAX_LIFETIME must be non-negative: %s", cfg.DBConnMaxLifetime)
	}
	if cfg.MaxBodyBytes <= 0 {
		return fmt.Errorf("HTTP_MAX_BODY_BYTES must be positive: %d", cfg.MaxBodyBytes)
	}

	for _, check := range []struct {
		name string
		val  time.Duration
	}{
		{"HTTP_READ_HEADER_TIMEOUT", cfg.HTTPReadHeaderTimeout},
		{"HTTP_READ_TIMEOUT", cfg.HTTPReadTimeout},
		{"HTTP_WRITE_TIMEOUT", cfg.HTTPWriteTimeout},
		{"HTTP_IDLE_TIMEOUT", cfg.HTTPIdleTimeout},
		{"HTTP_SHUTDOWN_TIMEOUT", cfg.HTTPShutdownTimeout},
	} {
		if check.val <= 0 {
			return fmt.Errorf("%s must be positive: %s", check.name, check.val)
		}
	}

	proxies, err := normalizeTrustedProxies(cfg.TrustedProxies)
	if err != nil {
		return err
	}
	cfg.TrustedProxies = proxies

	if _, err := ParseAllowOrigins(cfg.AllowOrigins, cfg.AllowCredentials); err != nil {
		return err
	}
	return nil
}

// 匹配 gin-contrib/cors 使用的正则格式（形如 /pattern/flags）。
var corsOriginRegexp = regexp.MustCompile(`^/(.+)/[gimuy]?$`)

// SplitList 按 `|` 切分并清洗配置项列表，自动去除首尾空白并忽略空项。
func SplitList(s string) []string {
	var values []string
	for value := range strings.SplitSeq(s, "|") {
		if value = strings.TrimSpace(value); value != "" {
			values = append(values, value)
		}
	}
	return values
}

// ParseAllowOrigins 解析并校验跨域来源配置，提前在启动期拦截空列表、非法正则及凭据通配符组合。
func ParseAllowOrigins(raw string, allowCredentials bool) ([]string, error) {
	origins := SplitList(raw)
	if len(origins) == 0 {
		return nil, errors.New("invalid APP_ALLOW_ORIGINS: must not be empty")
	}
	for _, origin := range origins {
		// 浏览器标准禁止携带凭据（Cookie/Authorization）时使用通配符 "*"
		if origin == "*" {
			if allowCredentials {
				return nil, errors.New("APP_ALLOW_ORIGINS cannot contain '*' when APP_ALLOW_CREDENTIALS is true")
			}
			continue
		}
		lower := strings.ToLower(origin)
		scheme := origin
		// gin-contrib/cors 在请求期会先转小写再编译正则，这里提前验证语法避免运行期 panic
		if match := corsOriginRegexp.FindStringSubmatch(lower); match != nil {
			if _, err := regexp.Compile(match[1]); err != nil {
				return nil, fmt.Errorf("invalid APP_ALLOW_ORIGINS entry %q: %w", origin, err)
			}
			if strings.Contains(origin, "*") {
				continue
			}
			// 初始化时库会按原文检查协议，正则可以用 ^ 开头和 https?://。
			if match := corsOriginRegexp.FindStringSubmatch(origin); match != nil {
				scheme = strings.TrimPrefix(strings.Replace(match[1], "?", "", 1), "^")
			}
		} else if strings.Contains(origin, "*") {
			// 库对含 * 的配置不检查协议大小写。
			scheme = lower
		}
		if !strings.HasPrefix(scheme, "http://") && !strings.HasPrefix(scheme, "https://") {
			return nil, fmt.Errorf("invalid APP_ALLOW_ORIGINS entry %q: expected an HTTP(S) origin or origin pattern", origin)
		}
	}
	return origins, nil
}

// normalizeTrustedProxies 清洗并校验可信反向代理 IP 或 CIDR 列表。
func normalizeTrustedProxies(raw []string) ([]string, error) {
	var proxies []string
	for _, entry := range raw {
		item := strings.TrimSpace(entry)
		if item == "" {
			continue
		}
		// 拒绝携带接口区域标识（如 %eth0）的地址，与 Gin SetTrustedProxies 的 IP 解析要求保持一致
		if addr, err := netip.ParseAddr(item); err != nil || addr.Zone() != "" {
			if _, cidrErr := netip.ParsePrefix(item); cidrErr != nil {
				return nil, fmt.Errorf("invalid APP_TRUSTED_PROXIES entry %q: must be IP or CIDR", item)
			}
		}
		proxies = append(proxies, item)
	}
	return proxies, nil
}
