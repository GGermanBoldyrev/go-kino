package audit_test

import (
	"cmp"
	"context"
	"encoding/json"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/internal/audit"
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

func TestPGRecorder_MarshalError(t *testing.T) {
	t.Parallel()

	rec := audit.NewPGRecorder(nil)
	err := rec.Record(context.Background(), audit.Entry{
		Entity: "user", EntityID: "1", Event: audit.EventUpdated,
		Changes: []audit.FieldChange{{Field: "bad", New: make(chan int)}},
	})
	if err == nil {
		t.Error("Record = nil, want a marshal error for an unserializable value")
	}
}

func TestPGRecorder_Integration(t *testing.T) {
	pool := livePool(t)
	rec := audit.NewPGRecorder(pool)
	ctx := context.Background()

	entityID := "user-" + t.Name()
	t.Cleanup(func() {
		if _, e := pool.Exec(ctx, "DELETE FROM audit_logs WHERE entity_id = $1", entityID); e != nil {
			t.Logf("cleanup audit_logs: %v", e)
		}
	})

	ctx = audit.WithActor(ctx, "admin-9")
	ctx = audit.WithRequest(ctx, audit.RequestContext{IP: "198.51.100.4", UserAgent: "ua", URL: "/api/v1/x"})

	err := rec.Record(ctx, audit.Entry{
		Entity:   "user",
		EntityID: entityID,
		Event:    audit.EventUpdated,
		Changes:  []audit.FieldChange{{Field: "verified_at", Old: nil, New: "2026-07-16"}},
	})
	if err != nil {
		t.Fatalf("Record: %v", err)
	}

	var (
		entity, event, actor, ip, url string
		changesRaw                    []byte
	)
	row := pool.QueryRow(ctx, `
		SELECT entity, event, actor_id, ip_address, url, changes
		FROM audit_logs WHERE entity_id = $1`, entityID)
	if err := row.Scan(&entity, &event, &actor, &ip, &url, &changesRaw); err != nil {
		t.Fatalf("read back: %v", err)
	}

	if entity != "user" || event != "updated" || actor != "admin-9" || ip != "198.51.100.4" || url != "/api/v1/x" {
		t.Errorf("row = entity:%s event:%s actor:%s ip:%s url:%s; want the recorded values",
			entity, event, actor, ip, url)
	}

	var changes []audit.FieldChange
	if err := json.Unmarshal(changesRaw, &changes); err != nil {
		t.Fatalf("changes JSON: %v", err)
	}
	if len(changes) != 1 || changes[0].Field != "verified_at" || changes[0].New != "2026-07-16" {
		t.Errorf("changes = %+v, want the single verified_at change", changes)
	}
}
