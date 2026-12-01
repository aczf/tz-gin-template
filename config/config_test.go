package config

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"time"
)

func clearConfigEnv(t *testing.T) {
	t.Helper()
	keys := []string{
		"APP_PROD",
		"APP_ADDR",
		"APP_SECRET",
		"APP_SESSION_ENABLED",
		"APP_LANGUAGE",
		"APP_LOG_LEVEL",
		"APP_LOG_FILE",
		"APP_LOG_MAX_SIZE_MB",
		"APP_LOG_MAX_BACKUPS",
		"APP_LOG_MAX_AGE_DAYS",
		"APP_LOG_COMPRESS",
		"APP_ALLOW_ORIGINS",
		"APP_ALLOW_HEADERS",
		"APP_ALLOW_CREDENTIALS",
		"APP_TRUSTED_PROXIES",
		"HTTP_MAX_BODY_BYTES",
		"HTTP_READ_HEADER_TIMEOUT",
		"HTTP_READ_TIMEOUT",
		"HTTP_WRITE_TIMEOUT",
		"HTTP_IDLE_TIMEOUT",
		"HTTP_SHUTDOWN_TIMEOUT",
		"APP_MYSQL_DSN",
		"APP_MYSQL_HOST",
		"APP_MYSQL_PORT",
		"APP_MYSQL_NAME",
		"APP_MYSQL_USER",
		"APP_MYSQL_PASS",
		"APP_MYSQL_MAX_IDLE_CONNS",
		"APP_MYSQL_MAX_OPEN_CONNS",
		"APP_MYSQL_CONN_MAX_LIFETIME",
	}
	for _, k := range keys {
		t.Setenv(k, "")
		_ = os.Unsetenv(k)
	}
}

func TestLoad_MissingDotEnvAndDefaults(t *testing.T) {
	clearConfigEnv(t)

	cfg, err := Load(filepath.Join(t.TempDir(), "nonexistent.env"))
	if err != nil {
		t.Fatalf("expected missing .env to be ignored, got %v", err)
	}
	if cfg.AppProd || cfg.AppMode != "debug" {
		t.Fatalf("expected debug mode, got prod=%v mode=%s", cfg.AppProd, cfg.AppMode)
	}
	if cfg.AppAddr != ":8088" || cfg.AppSecret != DefaultDevSecret || cfg.MysqlName != "template" {
		t.Fatalf("unexpected defaults: %+v", cfg)
	}
	if cfg.HTTPReadHeaderTimeout != 5*time.Second || cfg.MaxBodyBytes != 1<<20 {
		t.Fatalf("unexpected HTTP defaults: %+v", cfg)
	}
}

func TestLoad_EnvOverridesDotEnv(t *testing.T) {
	clearConfigEnv(t)

	envPath := filepath.Join(t.TempDir(), ".env")
	content := "APP_ADDR=:9090\nAPP_MYSQL_NAME=from_dotenv\nAPP_MYSQL_HOST=10.0.0.2\n"
	if err := os.WriteFile(envPath, []byte(content), 0o600); err != nil {
		t.Fatalf("write env file: %v", err)
	}

	t.Setenv("APP_MYSQL_NAME", "from_process")

	cfg, err := Load(envPath)
	if err != nil {
		t.Fatalf("Load failed: %v", err)
	}
	if cfg.AppAddr != ":9090" {
		t.Fatalf("expected APP_ADDR from .env, got %q", cfg.AppAddr)
	}
	if cfg.MysqlHost != "10.0.0.2" {
		t.Fatalf("expected APP_MYSQL_HOST from .env, got %q", cfg.MysqlHost)
	}
	if cfg.MysqlName != "from_process" {
		t.Fatalf("expected process env to override .env, got %q", cfg.MysqlName)
	}
}

func TestWindowsEnvNamesIgnoreCase(t *testing.T) {
	if runtime.GOOS != "windows" {
		t.Skip("Windows environment names are case-insensitive")
	}
	clearConfigEnv(t)
	t.Setenv("app_prod", "true")
	t.Setenv("APP_SESSION_ENABLED", "false")
	t.Setenv("app_mysql_pass", " test ")
	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatal(err)
	}
	if !cfg.AppProd || cfg.MysqlPass != " test " {
		t.Error("mixed-case environment variables lost their values")
	}
	path := filepath.Join(t.TempDir(), ".env")
	if err := os.WriteFile(path, []byte("APP_PROD=false\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	cfg, err = Load(path)
	if err != nil || !cfg.AppProd || os.Getenv("APP_PROD") != "true" {
		t.Fatalf("process environment must take precedence over .env, err=%v", err)
	}
}

func TestLoadFromEnv_Validation(t *testing.T) {
	t.Run("APP_PROD=false stays debug", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_PROD", "false")
		cfg, err := LoadFromEnv()
		if err != nil {
			t.Fatalf("unexpected err: %v", err)
		}
		if cfg.AppProd || cfg.AppMode != "debug" {
			t.Fatalf("expected debug mode, got prod=%v mode=%s", cfg.AppProd, cfg.AppMode)
		}
	})

	t.Run("invalid bool", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_PROD", "not-a-bool")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected error for invalid APP_PROD")
		}
	})

	t.Run("prod requires strong secret when session enabled", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_PROD", "true")
		t.Setenv("APP_SECRET", "templete")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected error for weak production APP_SECRET")
		}

		t.Setenv("APP_SECRET", "0123456789abcdef0123456789abcdef")
		cfg, err := LoadFromEnv()
		if err != nil {
			t.Fatalf("expected strong secret to pass, got %v", err)
		}
		if !cfg.AppProd || cfg.AppMode != "release" {
			t.Fatalf("expected release mode, got %+v", cfg)
		}
	})

	t.Run("invalid log level and trusted proxy", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_LOG_LEVEL", "verbose")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected invalid log level error")
		}

		clearConfigEnv(t)
		t.Setenv("APP_TRUSTED_PROXIES", "not-an-ip")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected invalid trusted proxy error")
		}
		t.Setenv("APP_TRUSTED_PROXIES", "fe80::1%eth0")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected zoned proxy address to fail")
		}

		t.Setenv("APP_TRUSTED_PROXIES", "127.0.0.1|10.0.0.0/8")
		cfg, err := LoadFromEnv()
		if err != nil || len(cfg.TrustedProxies) != 2 {
			t.Fatalf("expected 2 trusted proxies, got %v, err=%v", cfg, err)
		}
	})

	t.Run("credentials forbid wildcard origin", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_ALLOW_CREDENTIALS", "true")
		t.Setenv("APP_ALLOW_ORIGINS", "https://example.com | *")
		if _, err := LoadFromEnv(); err == nil {
			t.Fatalf("expected wildcard origin with credentials to fail")
		}
	})

	t.Run("CORS origins trim spaces and preserve regular expressions", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_ALLOW_ORIGINS", `https://example.com | /^https?://[a-z]+\.example\.com$/ | `)
		cfg, err := LoadFromEnv()
		if err != nil {
			t.Fatal(err)
		}
		origins, err := ParseAllowOrigins(cfg.AllowOrigins, cfg.AllowCredentials)
		if err != nil || len(origins) != 2 || origins[1] != `/^https?://[a-z]+\.example\.com$/` {
			t.Fatalf("unexpected origins: %v, err=%v", origins, err)
		}
		for _, invalid := range []string{
			"not-an-origin", "/^https://[/", "|", "HTTPS://example.com", "/^ftp://example.com$/",
		} {
			t.Setenv("APP_ALLOW_ORIGINS", invalid)
			if _, err := LoadFromEnv(); err == nil {
				t.Errorf("expected invalid origin %q to fail", invalid)
			}
		}
	})

	t.Run("blank env values fall back to defaults and password preserves whitespace", func(t *testing.T) {
		clearConfigEnv(t)
		t.Setenv("APP_PROD", "   ")
		t.Setenv("APP_ADDR", "  ")
		t.Setenv("APP_MYSQL_PASS", " p@ss ")
		t.Setenv("APP_TRUSTED_PROXIES", "127.0.0.1 | 10.0.0.0/8 | ")

		cfg, err := LoadFromEnv()
		if err != nil {
			t.Fatalf("unexpected error: %v", err)
		}
		if cfg.AppProd || cfg.AppMode != "debug" || cfg.AppAddr != ":8088" {
			t.Fatalf("expected defaults for blank values, got %+v", cfg)
		}
		if cfg.MysqlPass != " p@ss " {
			t.Fatalf("expected APP_MYSQL_PASS to preserve whitespace, got %q", cfg.MysqlPass)
		}
		if len(cfg.TrustedProxies) != 2 || cfg.TrustedProxies[0] != "127.0.0.1" || cfg.TrustedProxies[1] != "10.0.0.0/8" {
			t.Fatalf("unexpected TrustedProxies: %v", cfg.TrustedProxies)
		}
	})

	t.Run("numeric and duration bounds", func(t *testing.T) {
		cases := []struct {
			key string
			val string
		}{
			{"HTTP_READ_TIMEOUT", "0s"},
			{"HTTP_MAX_BODY_BYTES", "0"},
			{"APP_MYSQL_MAX_OPEN_CONNS", "-1"},
			{"APP_MYSQL_CONN_MAX_LIFETIME", "-5s"},
		}
		for _, tc := range cases {
			clearConfigEnv(t)
			t.Setenv(tc.key, tc.val)
			if _, err := LoadFromEnv(); err == nil {
				t.Errorf("expected %s=%s to fail validation", tc.key, tc.val)
			}
		}
	})
}
