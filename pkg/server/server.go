package server

import (
	"cmp"
	"context"
	"net"
	"net/http"
	"time"
)

type Config struct {
	Port             string
	ReadTimeout      time.Duration
	WriteTimeout     time.Duration
	IdleTimeout      time.Duration
	GracefulShutdown time.Duration

	CorsAllowedOrigins []string
	CorsMaxAge         time.Duration
	MaxRequestBytes    int64
	TrustProxy         bool
}

const (
	defaultPort             = "8080"
	defaultReadTimeout      = 10 * time.Second
	defaultWriteTimeout     = 10 * time.Second //nolint:goconst // matches defaultReadTimeout by value, not by meaning
	defaultIdleTimeout      = 60 * time.Second
	defaultGracefulShutdown = 5 * time.Second
)

func (c Config) withDefaults() Config {
	c.Port = cmp.Or(c.Port, defaultPort)
	c.ReadTimeout = cmp.Or(c.ReadTimeout, defaultReadTimeout)
	c.WriteTimeout = cmp.Or(c.WriteTimeout, defaultWriteTimeout)
	c.IdleTimeout = cmp.Or(c.IdleTimeout, defaultIdleTimeout)
	c.GracefulShutdown = cmp.Or(c.GracefulShutdown, defaultGracefulShutdown)
	return c
}

type Server struct {
	http *http.Server
}

func New(cfg Config, handler http.Handler) *Server {
	cfg = cfg.withDefaults()
	return &Server{
		http: &http.Server{
			Addr:         net.JoinHostPort("0.0.0.0", cfg.Port),
			Handler:      handler,
			ReadTimeout:  cfg.ReadTimeout,
			WriteTimeout: cfg.WriteTimeout,
			IdleTimeout:  cfg.IdleTimeout,
		},
	}
}

func (s *Server) Start() error {
	return s.http.ListenAndServe()
}

func (s *Server) Shutdown(ctx context.Context) error {
	return s.http.Shutdown(ctx)
}

func (s *Server) Addr() string {
	return s.http.Addr
}
