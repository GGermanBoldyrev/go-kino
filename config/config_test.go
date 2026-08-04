package config_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/rs/zerolog"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/pkg/cache/redis"
)

func setRequiredEnv(t *testing.T) {
	t.Helper()

	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.env"))
	t.Setenv("APP_ENV", "dev")
	t.Setenv("APP_INIT_TIMEOUT", "15s")
	t.Setenv("JWT_ACCESS_SECRET", "access-secret")
	t.Setenv("POSTGRES_HOST", "pg.internal")
	t.Setenv("POSTGRES_USER", "user")
	t.Setenv("POSTGRES_PASSWORD", "password")
	t.Setenv("REDIS_HOST", "redis.internal")
	t.Setenv("REDIS_PASSWORD", "redis-password")
}

func TestLoad_DevHappyPath(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SERVER_READ_TIMEOUT", "3s")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !cfg.App.Env.IsDev() {
		t.Errorf("App.Env = %q, want dev", cfg.App.Env)
	}
	if cfg.App.InitTimeout != 15*time.Second {
		t.Errorf("App.InitTimeout = %v, want 15s", cfg.App.InitTimeout)
	}
	if cfg.App.CodeCleanupInterval != 10*time.Minute {
		t.Errorf("App.CodeCleanupInterval = %v, want the 10m default", cfg.App.CodeCleanupInterval)
	}
	if cfg.App.CodeTTL != 15*time.Minute {
		t.Errorf("App.CodeTTL = %v, want the 15m default", cfg.App.CodeTTL)
	}
	if cfg.App.CodeResendCooldown != 60*time.Second {
		t.Errorf("App.CodeResendCooldown = %v, want the 60s default", cfg.App.CodeResendCooldown)
	}
	if cfg.Logger.Level != zerolog.DebugLevel {
		t.Errorf("Logger.Level = %v, want debug in dev", cfg.Logger.Level)
	}
	if cfg.Server.ReadTimeout != 3*time.Second {
		t.Errorf("Server.ReadTimeout = %v, want the 3s set via env", cfg.Server.ReadTimeout)
	}
	if cfg.Server.MaxRequestBytes != 1<<20 {
		t.Errorf("Server.MaxRequestBytes = %d, want the 1 MiB default", cfg.Server.MaxRequestBytes)
	}
	if cfg.Server.CorsMaxAge != 5*time.Minute {
		t.Errorf("Server.CorsMaxAge = %v, want the 5m default", cfg.Server.CorsMaxAge)
	}
	if cfg.Postgres.Host != "pg.internal" {
		t.Errorf("Postgres.Host = %q, want pg.internal", cfg.Postgres.Host)
	}
}

func TestLoad_RedisAndRateLimit(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("REDIS_HOST", "cache.internal")
	t.Setenv("REDIS_PORT", "6380")
	t.Setenv("REDIS_PASSWORD", "sekret")
	t.Setenv("REDIS_DB", "3")
	t.Setenv("RATE_LIMIT_REQUESTS", "42")
	t.Setenv("RATE_LIMIT_WINDOW", "30s")
	t.Setenv("SERVER_TRUST_PROXY", "true")
	t.Setenv("OUTBOX_POLL_INTERVAL", "5s")
	t.Setenv("OUTBOX_RETRY_INTERVAL", "2m")
	t.Setenv("OUTBOX_MAX_ATTEMPTS", "7")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	wantRedis := redis.Config{Host: "cache.internal", Port: 6380, Password: "sekret", DB: 3}
	if cfg.Redis != wantRedis {
		t.Errorf("Redis = %+v, want %+v", cfg.Redis, wantRedis)
	}
	if cfg.App.RateLimitRequests != 42 || cfg.App.RateLimitWindow != 30*time.Second {
		t.Errorf("rate limit = %d/%v, want 42/30s", cfg.App.RateLimitRequests, cfg.App.RateLimitWindow)
	}
	if !cfg.Server.TrustProxy {
		t.Error("TrustProxy = false, want true")
	}
	if cfg.App.OutboxPollInterval != 5*time.Second || cfg.App.OutboxRetryInterval != 2*time.Minute ||
		cfg.App.OutboxMaxAttempts != 7 {
		t.Errorf("outbox = %v/%v/%d, want 5s/2m/7",
			cfg.App.OutboxPollInterval, cfg.App.OutboxRetryInterval, cfg.App.OutboxMaxAttempts)
	}
}

func TestLoad_Swagger(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("SWAGGER_ENABLED", "true")
	t.Setenv("SWAGGER_PATH", "/internal/docs-secret")
	t.Setenv("SWAGGER_BASIC_AUTH_USER", "admin")
	t.Setenv("SWAGGER_BASIC_AUTH_PASSWORD", "s3cret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	want := config.Swagger{
		Enabled:           true,
		Path:              "/internal/docs-secret",
		BasicAuthUser:     "admin",
		BasicAuthPassword: "s3cret",
	}
	if cfg.Swagger != want {
		t.Errorf("Swagger = %+v, want %+v", cfg.Swagger, want)
	}
}

func TestLoad_SwaggerDefault(t *testing.T) {
	setRequiredEnv(t)
	unsetAfter(t, "SWAGGER_ENABLED")
	unsetAfter(t, "SWAGGER_PATH")
	if err := os.Unsetenv("SWAGGER_ENABLED"); err != nil {
		t.Fatalf("unset SWAGGER_ENABLED: %v", err)
	}
	if err := os.Unsetenv("SWAGGER_PATH"); err != nil {
		t.Fatalf("unset SWAGGER_PATH: %v", err)
	}

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Swagger.Enabled {
		t.Errorf("Swagger.Enabled = true, want the false default")
	}
	if cfg.Swagger.Path != "/docs" {
		t.Errorf("Swagger.Path = %q, want the /docs default", cfg.Swagger.Path)
	}
}

func TestLoad_Rejections(t *testing.T) {
	tests := []struct {
		name    string
		env     map[string]string
		wantMsg string
	}{
		{
			name:    "short access secret in prod",
			env:     map[string]string{"APP_ENV": "prod"},
			wantMsg: "at least",
		},
		{
			name:    "non-positive refresh TTL",
			env:     map[string]string{"AUTH_REFRESH_TTL": "0s"},
			wantMsg: "AUTH_REFRESH_TTL",
		},
		{
			name:    "negative reuse leeway",
			env:     map[string]string{"AUTH_REFRESH_REUSE_LEEWAY": "-1s"},
			wantMsg: "AUTH_REFRESH_REUSE_LEEWAY",
		},
		{
			name:    "non-positive session cleanup interval",
			env:     map[string]string{"AUTH_SESSION_CLEANUP_INTERVAL": "0s"},
			wantMsg: "AUTH_SESSION_CLEANUP_INTERVAL",
		},
		{
			name:    "non-positive rate limit requests",
			env:     map[string]string{"RATE_LIMIT_REQUESTS": "0"},
			wantMsg: "RATE_LIMIT_REQUESTS",
		},
		{
			name:    "non-positive rate limit window",
			env:     map[string]string{"RATE_LIMIT_WINDOW": "0s"},
			wantMsg: "RATE_LIMIT_WINDOW",
		},
		{
			name:    "non-positive outbox poll interval",
			env:     map[string]string{"OUTBOX_POLL_INTERVAL": "0s"},
			wantMsg: "OUTBOX_POLL_INTERVAL",
		},
		{
			name:    "non-positive outbox retry interval",
			env:     map[string]string{"OUTBOX_RETRY_INTERVAL": "0s"},
			wantMsg: "OUTBOX_RETRY_INTERVAL",
		},
		{
			name:    "non-positive outbox max attempts",
			env:     map[string]string{"OUTBOX_MAX_ATTEMPTS": "0"},
			wantMsg: "OUTBOX_MAX_ATTEMPTS",
		},
		{
			name:    "unknown APP_ENV",
			env:     map[string]string{"APP_ENV": "staging"},
			wantMsg: "APP_ENV",
		},
		{
			name:    "non-positive init timeout",
			env:     map[string]string{"APP_INIT_TIMEOUT": "0s"},
			wantMsg: "APP_INIT_TIMEOUT",
		},
		{
			name:    "non-positive cleanup interval",
			env:     map[string]string{"APP_CODE_CLEANUP_INTERVAL": "0s"},
			wantMsg: "APP_CODE_CLEANUP_INTERVAL",
		},
		{
			name:    "non-positive code TTL",
			env:     map[string]string{"APP_CODE_TTL": "0s"},
			wantMsg: "APP_CODE_TTL",
		},
		{
			name:    "negative resend cooldown",
			env:     map[string]string{"APP_CODE_RESEND_COOLDOWN": "-1s"},
			wantMsg: "APP_CODE_RESEND_COOLDOWN",
		},
		{
			name:    "non-positive body cap",
			env:     map[string]string{"SERVER_MAX_REQUEST_BYTES": "0"},
			wantMsg: "SERVER_MAX_REQUEST_BYTES",
		},
		{
			name:    "negative cors max age",
			env:     map[string]string{"CORS_MAX_AGE": "-1s"},
			wantMsg: "CORS_MAX_AGE",
		},
		{
			name:    "swagger path without leading slash",
			env:     map[string]string{"SWAGGER_ENABLED": "true", "SWAGGER_PATH": "docs"},
			wantMsg: "SWAGGER_PATH",
		},
		{
			name:    "swagger basic auth user without password",
			env:     map[string]string{"SWAGGER_BASIC_AUTH_USER": "admin"},
			wantMsg: "SWAGGER_BASIC_AUTH",
		},
		{
			name:    "swagger basic auth password without user",
			env:     map[string]string{"SWAGGER_BASIC_AUTH_PASSWORD": "secret"},
			wantMsg: "SWAGGER_BASIC_AUTH",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			setRequiredEnv(t)
			for k, v := range tt.env {
				t.Setenv(k, v)
			}

			_, err := config.Load()
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Fatalf("Load() error = %v, want it to mention %q", err, tt.wantMsg)
			}
		})
	}
}

func unsetAfter(t *testing.T, key string) {
	t.Helper()

	t.Cleanup(func() {
		if err := os.Unsetenv(key); err != nil {
			t.Errorf("unset %s: %v", key, err)
		}
	})
}

func TestLoad_FromFile(t *testing.T) {
	setRequiredEnv(t)
	unsetAfter(t, "MAILER_TIMEOUT")
	path := filepath.Join(t.TempDir(), "test.env")
	if err := os.WriteFile(path, []byte("MAILER_TIMEOUT=7s\n"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	t.Setenv("CONFIG_PATH", path)

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}
	if cfg.Mailer.Timeout != 7*time.Second {
		t.Errorf("Mailer.Timeout = %v, want the 7s from the file", cfg.Mailer.Timeout)
	}
}

func TestLoad_FileParseError(t *testing.T) {
	setRequiredEnv(t)
	unsetAfter(t, "MAILER_TIMEOUT")
	path := filepath.Join(t.TempDir(), "test.env")
	if err := os.WriteFile(path, []byte("MAILER_TIMEOUT=oops\n"), 0o600); err != nil {
		t.Fatalf("write file: %v", err)
	}
	t.Setenv("CONFIG_PATH", path)

	if _, err := config.Load(); err == nil || !strings.Contains(err.Error(), "read config") {
		t.Fatalf("Load() error = %v, want a read config error", err)
	}
}

func TestLoad_ProdWithStrongSecrets(t *testing.T) {
	setRequiredEnv(t)
	t.Setenv("APP_ENV", "prod")
	t.Setenv("JWT_ACCESS_SECRET", strings.Repeat("a", 32))

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("Load: %v", err)
	}

	if !cfg.App.Env.IsProd() {
		t.Errorf("App.Env = %q, want prod", cfg.App.Env)
	}
	if cfg.Logger.Level != zerolog.InfoLevel {
		t.Errorf("Logger.Level = %v, want info outside dev", cfg.Logger.Level)
	}
}
