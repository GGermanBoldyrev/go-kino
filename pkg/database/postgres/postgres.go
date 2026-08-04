package postgres

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Postgres struct {
	Pool *pgxpool.Pool
}

type Config struct {
	Host           string
	Port           int
	User           string
	Password       string
	DBName         string
	SSLMode        string
	ConnectTimeout time.Duration
	MaxConns       int32
	MinConns       int32
}

const (
	defaultPort           = 5432
	defaultSSLMode        = "disable"
	defaultConnectTimeout = 10 * time.Second
	defaultMaxConns       = 10
	defaultMinConns       = 2
)

func (c Config) withDefaults() Config {
	c.Port = cmp.Or(c.Port, defaultPort)
	c.SSLMode = cmp.Or(c.SSLMode, defaultSSLMode)
	c.ConnectTimeout = cmp.Or(c.ConnectTimeout, defaultConnectTimeout)
	c.MaxConns = cmp.Or(c.MaxConns, defaultMaxConns)
	c.MinConns = max(cmp.Or(c.MinConns, defaultMinConns), 0)
	return c
}

func New(ctx context.Context, cfg Config) (*Postgres, error) {
	cfg = cfg.withDefaults()
	switch {
	case cfg.Host == "":
		return nil, errors.New("postgres: host is required")
	case cfg.User == "":
		return nil, errors.New("postgres: user is required")
	case cfg.Password == "":
		return nil, errors.New("postgres: password is required")
	case cfg.DBName == "":
		return nil, errors.New("postgres: database name is required")
	}

	dsn := fmt.Sprintf(
		"host=%s port=%d user=%s password=%s dbname=%s sslmode=%s",
		cfg.Host, cfg.Port, cfg.User, cfg.Password, cfg.DBName, cfg.SSLMode,
	)

	poolCfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	poolCfg.MaxConns = cfg.MaxConns
	poolCfg.MinConns = cfg.MinConns
	poolCfg.ConnConfig.ConnectTimeout = cfg.ConnectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, poolCfg)
	if err != nil {
		return nil, fmt.Errorf("create pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, cfg.ConnectTimeout)
	defer cancel()

	if err = pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("ping: %w", err)
	}

	return &Postgres{Pool: pool}, nil
}

func (p *Postgres) Close(_ context.Context) error {
	p.Pool.Close()
	return nil
}
