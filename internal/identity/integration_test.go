package identity

import (
	"cmp"
	"context"
	"fmt"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/pkg/database/postgres"
)

func livePool(t *testing.T) *pgxpool.Pool {
	t.Helper()

	host := os.Getenv("POSTGRES_HOST")
	if host == "" {
		t.Skip("needs the compose environment (live postgres)")
	}

	pg, err := postgres.New(t.Context(), postgres.Config{
		Host:     host,
		User:     os.Getenv("POSTGRES_USER"),
		Password: os.Getenv("POSTGRES_PASSWORD"),
		DBName:   cmp.Or(os.Getenv("POSTGRES_DB"), "kinodom_db"),
	})
	if err != nil {
		t.Fatalf("connect postgres: %v", err)
	}
	t.Cleanup(func() {
		if e := pg.Close(context.Background()); e != nil {
			t.Logf("close pool: %v", e)
		}
	})
	return pg.Pool
}

func uniqueEmail(prefix string) string {
	return fmt.Sprintf("%s-%d@kino.dom", prefix, time.Now().UnixNano())
}
