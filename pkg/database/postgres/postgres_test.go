package postgres_test

import (
	"cmp"
	"context"
	"errors"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/GGermanBoldyrev/go-kino/pkg/database/postgres"
)

func TestNew_RequiredFields(t *testing.T) {
	t.Parallel()

	valid := postgres.Config{Host: "localhost", User: "u", Password: "p", DBName: "db"}

	tests := []struct {
		name    string
		mutate  func(*postgres.Config)
		wantMsg string
	}{
		{name: "missing host", mutate: func(c *postgres.Config) { c.Host = "" }, wantMsg: "host"},
		{name: "missing user", mutate: func(c *postgres.Config) { c.User = "" }, wantMsg: "user"},
		{name: "missing password", mutate: func(c *postgres.Config) { c.Password = "" }, wantMsg: "password"},
		{name: "missing dbname", mutate: func(c *postgres.Config) { c.DBName = "" }, wantMsg: "database name"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			cfg := valid
			tt.mutate(&cfg)

			_, err := postgres.New(t.Context(), cfg)
			if err == nil || !strings.Contains(err.Error(), tt.wantMsg) {
				t.Fatalf("New() error = %v, want it to mention %q", err, tt.wantMsg)
			}
		})
	}
}

func TestNew_ParseConfigError(t *testing.T) {
	t.Parallel()

	cfg := postgres.Config{Host: "h", User: "u", Password: "p", DBName: "d", SSLMode: "definitely-not-a-mode"}
	if _, err := postgres.New(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "parse config") {
		t.Fatalf("New() error = %v, want a parse config error", err)
	}
}

func TestNew_PingError(t *testing.T) {
	t.Parallel()

	cfg := postgres.Config{
		Host: "127.0.0.1", Port: 1, User: "u", Password: "p", DBName: "d",
		ConnectTimeout: 500 * time.Millisecond,
	}
	if _, err := postgres.New(t.Context(), cfg); err == nil || !strings.Contains(err.Error(), "ping") {
		t.Fatalf("New() error = %v, want a ping error", err)
	}
}

func TestIntegration_PoolAndWithTx(t *testing.T) {
	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		t.Skip("needs the compose environment (live postgres)")
	}

	cfg := postgres.Config{
		Host:     host,
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		DBName:   cmp.Or(os.Getenv("POSTGRES_DB"), "kinodom_db"),
	}
	pg, err := postgres.New(t.Context(), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}

	err = postgres.WithTx(t.Context(), pg.Pool, func(tx pgx.Tx) error {
		var one int
		return tx.QueryRow(t.Context(), "SELECT 1").Scan(&one)
	})
	if err != nil {
		t.Fatalf("WithTx commit path: %v", err)
	}

	sentinel := errors.New("boom")
	err = postgres.WithTx(t.Context(), pg.Pool, func(pgx.Tx) error { return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx rollback path: err = %v, want the fn error back", err)
	}

	rbCtx, rbCancel := context.WithCancel(t.Context())
	defer rbCancel()
	err = postgres.WithTx(rbCtx, pg.Pool, func(pgx.Tx) error { rbCancel(); return sentinel })
	if !errors.Is(err, sentinel) {
		t.Fatalf("WithTx canceled rollback: err = %v, want the fn error back", err)
	}

	cmCtx, cmCancel := context.WithCancel(t.Context())
	defer cmCancel()
	err = postgres.WithTx(cmCtx, pg.Pool, func(pgx.Tx) error { cmCancel(); return nil })
	if err == nil || !strings.Contains(err.Error(), "commit") {
		t.Fatalf("WithTx canceled commit: err = %v, want a commit error", err)
	}

	func() {
		defer func() {
			if recover() == nil {
				t.Error("WithTx must re-panic after rollback")
			}
		}()
		if err := postgres.WithTx(t.Context(), pg.Pool, func(pgx.Tx) error { panic("kaboom") }); err != nil {
			t.Logf("unreachable: %v", err)
		}
	}()

	if err := pg.Close(t.Context()); err != nil {
		t.Fatalf("Close: %v", err)
	}
	if err := postgres.WithTx(t.Context(), pg.Pool, func(pgx.Tx) error { return nil }); err == nil {
		t.Fatal("WithTx on a closed pool: want a begin error")
	}
}
