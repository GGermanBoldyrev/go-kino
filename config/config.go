package config

import (
	"cmp"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/ilyakaznacheev/cleanenv"
	"github.com/rs/zerolog"

	"github.com/GGermanBoldyrev/go-kino/pkg/cache/redis"
	"github.com/GGermanBoldyrev/go-kino/pkg/database/postgres"
	"github.com/GGermanBoldyrev/go-kino/pkg/logger"
	"github.com/GGermanBoldyrev/go-kino/pkg/mailer"
	"github.com/GGermanBoldyrev/go-kino/pkg/server"
	"github.com/GGermanBoldyrev/go-kino/pkg/token"
)

type Env string

const (
	EnvDev  Env = "dev"
	EnvProd Env = "prod"
	EnvTest Env = "test"
)

func (e Env) IsDev() bool  { return e == EnvDev }
func (e Env) IsProd() bool { return e == EnvProd }

type App struct {
	Name                   string
	Env                    Env
	InitTimeout            time.Duration
	CodeCleanupInterval    time.Duration
	CodeTTL                time.Duration
	CodeResendCooldown     time.Duration
	RefreshTTL             time.Duration
	RefreshReuseLeeway     time.Duration
	SessionCleanupInterval time.Duration
	RateLimitRequests      int
	RateLimitWindow        time.Duration
	OutboxPollInterval     time.Duration
	OutboxRetryInterval    time.Duration
	OutboxMaxAttempts      int
}

type Swagger struct {
	Enabled           bool
	Path              string
	BasicAuthUser     string
	BasicAuthPassword string
}

type Config struct {
	App      App
	Server   server.Config
	Logger   logger.Config
	Token    token.Config
	Postgres postgres.Config
	Mailer   mailer.Config
	Redis    redis.Config
	Swagger  Swagger
}

type envSchema struct {
	AppName                   string        `env:"APP_NAME"                      env-default:"kinodom"`
	AppEnv                    string        `env:"APP_ENV"                       env-default:"dev"`
	AppInitTimeout            time.Duration `env:"APP_INIT_TIMEOUT"              env-default:"15s"`
	AppCodeCleanupInterval    time.Duration `env:"APP_CODE_CLEANUP_INTERVAL"     env-default:"10m"`
	AppCodeTTL                time.Duration `env:"APP_CODE_TTL"                  env-default:"15m"`
	AppCodeResendCooldown     time.Duration `env:"APP_CODE_RESEND_COOLDOWN"      env-default:"60s"`
	AppRefreshTTL             time.Duration `env:"AUTH_REFRESH_TTL"              env-default:"720h"`
	AppRefreshReuseLeeway     time.Duration `env:"AUTH_REFRESH_REUSE_LEEWAY"     env-default:"10s"`
	AppSessionCleanupInterval time.Duration `env:"AUTH_SESSION_CLEANUP_INTERVAL" env-default:"10m"`
	AppRateLimitRequests      int           `env:"RATE_LIMIT_REQUESTS"           env-default:"20"`
	AppRateLimitWindow        time.Duration `env:"RATE_LIMIT_WINDOW"             env-default:"1m"`
	AppOutboxPollInterval     time.Duration `env:"OUTBOX_POLL_INTERVAL"          env-default:"10s"`
	AppOutboxRetryInterval    time.Duration `env:"OUTBOX_RETRY_INTERVAL"         env-default:"1m"`
	AppOutboxMaxAttempts      int           `env:"OUTBOX_MAX_ATTEMPTS"           env-default:"10"`

	SwaggerEnabled           bool   `env:"SWAGGER_ENABLED"             env-default:"false"`
	SwaggerPath              string `env:"SWAGGER_PATH"                env-default:"/docs"`
	SwaggerBasicAuthUser     string `env:"SWAGGER_BASIC_AUTH_USER"`
	SwaggerBasicAuthPassword string `env:"SWAGGER_BASIC_AUTH_PASSWORD"`

	Server   serverEnv
	Token    tokenEnv
	Postgres postgresEnv
	Mailer   mailerEnv
	Redis    redisEnv
}

type serverEnv struct {
	Port               string        `env:"APP_PORT_INTERNAL"`
	ReadTimeout        time.Duration `env:"SERVER_READ_TIMEOUT"`
	WriteTimeout       time.Duration `env:"SERVER_WRITE_TIMEOUT"`
	IdleTimeout        time.Duration `env:"SERVER_IDLE_TIMEOUT"`
	GracefulShutdown   time.Duration `env:"SERVER_GRACEFUL_SHUTDOWN"`
	CorsAllowedOrigins []string      `env:"CORS_ALLOWED_ORIGINS"     env-default:"http://localhost:5173"`
	CorsMaxAge         time.Duration `env:"CORS_MAX_AGE"             env-default:"5m"`
	MaxRequestBytes    int64         `env:"SERVER_MAX_REQUEST_BYTES" env-default:"1048576"`
	TrustProxy         bool          `env:"SERVER_TRUST_PROXY"       env-default:"false"`
}

type redisEnv struct {
	Host     string `env:"REDIS_HOST"     env-required:"true"`
	Port     int    `env:"REDIS_PORT"`
	Password string `env:"REDIS_PASSWORD" env-required:"true"`
	DB       int    `env:"REDIS_DB"`
}

type tokenEnv struct {
	AccessSecret string        `env:"JWT_ACCESS_SECRET" env-required:"true"`
	AccessTTL    time.Duration `env:"JWT_ACCESS_TTL"`
}

type postgresEnv struct {
	Host           string        `env:"POSTGRES_HOST"            env-required:"true"`
	Port           int           `env:"POSTGRES_PORT"`
	User           string        `env:"POSTGRES_USER"            env-required:"true"`
	Password       string        `env:"POSTGRES_PASSWORD"        env-required:"true"`
	DBName         string        `env:"POSTGRES_DB"                                  env-default:"kinodom_db"`
	SSLMode        string        `env:"POSTGRES_SSL_MODE"`
	ConnectTimeout time.Duration `env:"POSTGRES_CONNECT_TIMEOUT"`
	MaxConns       int32         `env:"POSTGRES_MAX_CONNS"`
	MinConns       int32         `env:"POSTGRES_MIN_CONNS"`
}

type mailerEnv struct {
	Host     string        `env:"MAILER_HOST"     env-default:"mailpit"`
	Port     int           `env:"MAILER_PORT"     env-default:"1025"`
	From     string        `env:"MAILER_FROM"     env-default:"noreply@kinodom.local"`
	User     string        `env:"MAILER_USER"`
	Password string        `env:"MAILER_PASSWORD"`
	Timeout  time.Duration `env:"MAILER_TIMEOUT"`
}

func (s envSchema) toConfig() *Config {
	env := Env(s.AppEnv)

	logLevel := zerolog.InfoLevel
	if env.IsDev() {
		logLevel = zerolog.DebugLevel
	}

	return &Config{
		App: App{
			Name:                   s.AppName,
			Env:                    env,
			InitTimeout:            s.AppInitTimeout,
			CodeCleanupInterval:    s.AppCodeCleanupInterval,
			CodeTTL:                s.AppCodeTTL,
			CodeResendCooldown:     s.AppCodeResendCooldown,
			RefreshTTL:             s.AppRefreshTTL,
			RefreshReuseLeeway:     s.AppRefreshReuseLeeway,
			SessionCleanupInterval: s.AppSessionCleanupInterval,
			RateLimitRequests:      s.AppRateLimitRequests,
			RateLimitWindow:        s.AppRateLimitWindow,
			OutboxPollInterval:     s.AppOutboxPollInterval,
			OutboxRetryInterval:    s.AppOutboxRetryInterval,
			OutboxMaxAttempts:      s.AppOutboxMaxAttempts,
		},
		Server: server.Config{
			Port:               s.Server.Port,
			ReadTimeout:        s.Server.ReadTimeout,
			WriteTimeout:       s.Server.WriteTimeout,
			IdleTimeout:        s.Server.IdleTimeout,
			GracefulShutdown:   s.Server.GracefulShutdown,
			CorsAllowedOrigins: s.Server.CorsAllowedOrigins,
			CorsMaxAge:         s.Server.CorsMaxAge,
			MaxRequestBytes:    s.Server.MaxRequestBytes,
			TrustProxy:         s.Server.TrustProxy,
		},
		Logger: logger.Config{Level: logLevel, Env: s.AppEnv},
		Token: token.Config{
			AccessSecret: s.Token.AccessSecret,
			AccessTTL:    s.Token.AccessTTL,
		},
		Postgres: postgres.Config{
			Host:           s.Postgres.Host,
			Port:           s.Postgres.Port,
			User:           s.Postgres.User,
			Password:       s.Postgres.Password,
			DBName:         s.Postgres.DBName,
			SSLMode:        s.Postgres.SSLMode,
			ConnectTimeout: s.Postgres.ConnectTimeout,
			MaxConns:       s.Postgres.MaxConns,
			MinConns:       s.Postgres.MinConns,
		},
		Mailer: mailer.Config{
			Host:     s.Mailer.Host,
			Port:     s.Mailer.Port,
			From:     s.Mailer.From,
			User:     s.Mailer.User,
			Password: s.Mailer.Password,
			Timeout:  s.Mailer.Timeout,
		},
		Redis: redis.Config{
			Host:     s.Redis.Host,
			Port:     s.Redis.Port,
			Password: s.Redis.Password,
			DB:       s.Redis.DB,
		},
		Swagger: Swagger{
			Enabled:           s.SwaggerEnabled,
			Path:              s.SwaggerPath,
			BasicAuthUser:     s.SwaggerBasicAuthUser,
			BasicAuthPassword: s.SwaggerBasicAuthPassword,
		},
	}
}

const minProdSecretLen = 32

func (c *Config) validate() error {
	switch c.App.Env {
	case EnvDev, EnvProd, EnvTest:
	default:
		return fmt.Errorf("APP_ENV must be one of dev|prod|test, got %q", c.App.Env)
	}

	if c.App.InitTimeout <= 0 {
		return errors.New("APP_INIT_TIMEOUT must be positive")
	}

	if c.App.CodeCleanupInterval <= 0 {
		return errors.New("APP_CODE_CLEANUP_INTERVAL must be positive")
	}

	if c.App.CodeTTL <= 0 {
		return errors.New("APP_CODE_TTL must be positive")
	}

	if c.App.CodeResendCooldown < 0 {
		return errors.New("APP_CODE_RESEND_COOLDOWN must not be negative")
	}

	if c.App.RefreshTTL <= 0 {
		return errors.New("AUTH_REFRESH_TTL must be positive")
	}

	if c.App.RefreshReuseLeeway < 0 {
		return errors.New("AUTH_REFRESH_REUSE_LEEWAY must not be negative")
	}

	if c.App.SessionCleanupInterval <= 0 {
		return errors.New("AUTH_SESSION_CLEANUP_INTERVAL must be positive")
	}

	if c.App.RateLimitRequests <= 0 {
		return errors.New("RATE_LIMIT_REQUESTS must be positive")
	}

	if c.App.RateLimitWindow <= 0 {
		return errors.New("RATE_LIMIT_WINDOW must be positive")
	}

	if c.App.OutboxPollInterval <= 0 {
		return errors.New("OUTBOX_POLL_INTERVAL must be positive")
	}

	if c.App.OutboxRetryInterval <= 0 {
		return errors.New("OUTBOX_RETRY_INTERVAL must be positive")
	}

	if c.App.OutboxMaxAttempts <= 0 {
		return errors.New("OUTBOX_MAX_ATTEMPTS must be positive")
	}

	if c.Server.MaxRequestBytes <= 0 {
		return errors.New("SERVER_MAX_REQUEST_BYTES must be positive")
	}

	if c.Server.CorsMaxAge < 0 {
		return errors.New("CORS_MAX_AGE must not be negative")
	}

	if c.App.Env.IsProd() && len(c.Token.AccessSecret) < minProdSecretLen {
		return fmt.Errorf(
			"JWT_ACCESS_SECRET must be at least %d characters in prod (openssl rand -hex 32)",
			minProdSecretLen,
		)
	}

	if c.Swagger.Enabled && !strings.HasPrefix(c.Swagger.Path, "/") {
		return errors.New("SWAGGER_PATH must start with /")
	}

	if (c.Swagger.BasicAuthUser == "") != (c.Swagger.BasicAuthPassword == "") {
		return errors.New("SWAGGER_BASIC_AUTH_USER and SWAGGER_BASIC_AUTH_PASSWORD must be set together")
	}

	return nil
}

func Load() (*Config, error) {
	var s envSchema

	path := cmp.Or(os.Getenv("CONFIG_PATH"), ".env")
	var err error
	//nolint:gosec // G703/G706 false positive: CONFIG_PATH is set by the operator at deploy time, not user input
	if _, statErr := os.Stat(path); statErr == nil {
		err = cleanenv.ReadConfig(path, &s)
	} else {
		err = cleanenv.ReadEnv(&s)
	}
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}

	cfg := s.toConfig()
	if err := cfg.validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}
