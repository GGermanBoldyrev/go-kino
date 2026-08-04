package app

import (
	"context"
	"errors"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/config"
	"github.com/GGermanBoldyrev/go-kino/pkg/server"
)

var errBoom = errors.New("boom")

func newTestApp(t *testing.T) (*App, context.Context) {
	t.Helper()

	runCtx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)

	a := &App{
		server:    server.New(server.Config{}, http.NotFoundHandler()),
		runCancel: cancel,
	}
	return a, runCtx
}

func TestApp_CloseRunsCleanupsInReverseAndAggregates(t *testing.T) {
	a, runCtx := newTestApp(t)

	var order []string
	a.pushCleanup("first", func(context.Context) error { order = append(order, "first"); return nil })
	a.pushCleanup("second", func(context.Context) error { order = append(order, "second"); return errBoom })
	a.pushCleanup("third", func(context.Context) error { order = append(order, "third"); return nil })

	err := a.Close(context.Background())
	if err == nil {
		t.Fatal("Close() = nil, want the aggregated cleanup error")
	}
	if !errors.Is(err, errBoom) {
		t.Errorf("Close() error = %v, want it to wrap errBoom", err)
	}
	if !strings.Contains(err.Error(), "second") {
		t.Errorf("Close() error = %v, want it to name the failed resource", err)
	}

	want := []string{"third", "second", "first"}
	if !slices.Equal(order, want) {
		t.Errorf("cleanup order = %v, want reverse-registration %v", order, want)
	}
	if runCtx.Err() == nil {
		t.Error("Close() did not cancel the runtime context")
	}
}

func TestApp_CloseSuccess(t *testing.T) {
	a, runCtx := newTestApp(t)
	a.pushCleanup("ok", func(context.Context) error { return nil })

	if err := a.Close(context.Background()); err != nil {
		t.Fatalf("Close() = %v, want nil", err)
	}
	if runCtx.Err() == nil {
		t.Error("Close() did not cancel the runtime context")
	}
}

func TestApp_CloseJoinsWellBehavedTask(t *testing.T) {
	a, runCtx := newTestApp(t)

	started := make(chan struct{})
	a.startTask(runCtx, func(ctx context.Context) {
		close(started)
		<-ctx.Done()
	})
	<-started

	if err := a.Close(context.Background()); err != nil {
		t.Fatalf("Close() = %v, want nil once the task drains", err)
	}
}

func TestApp_WaitTasksReturnsDeadlineForStuckTask(t *testing.T) {
	a, _ := newTestApp(t)

	release := make(chan struct{})
	a.startTask(context.Background(), func(context.Context) { <-release })
	defer close(release)

	ctx, cancel := context.WithTimeout(context.Background(), time.Millisecond)
	defer cancel()
	<-ctx.Done()

	if err := a.waitTasks(ctx); err == nil {
		t.Fatal("waitTasks() = nil, want a deadline error for a task that ignores ctx")
	}
}

func TestApp_RollbackClosesRegisteredResources(t *testing.T) {
	runCtx, cancel := context.WithCancel(context.Background())
	a := &App{runCancel: cancel}

	closed := false
	a.pushCleanup("postgres", func(context.Context) error { closed = true; return nil })

	cause := errors.New("mailer failed")
	got := a.rollback(cause)
	if !errors.Is(got, cause) {
		t.Errorf("rollback() = %v, want it to carry the cause", got)
	}
	if !closed {
		t.Error("rollback() did not run the registered cleanup")
	}
	if runCtx.Err() == nil {
		t.Error("rollback() did not cancel the runtime context")
	}
}

func TestApp_RollbackJoinsCleanupError(t *testing.T) {
	_, cancel := context.WithCancel(context.Background())
	a := &App{runCancel: cancel}
	a.pushCleanup("postgres", func(context.Context) error { return errBoom })

	cause := errors.New("token failed")
	got := a.rollback(cause)
	if !errors.Is(got, cause) || !errors.Is(got, errBoom) {
		t.Errorf("rollback() = %v, want it to join the cause and the cleanup error", got)
	}
}

func TestApp_DocsHandlerGating(t *testing.T) {
	tests := []struct {
		name    string
		env     config.Env
		enabled bool
		wantNil bool
	}{
		{"disabled", config.EnvDev, false, true},
		{"enabled in prod is force-disabled", config.EnvProd, true, true},
		{"enabled in dev", config.EnvDev, true, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cfg := &config.Config{
				App:     config.App{Env: tt.env},
				Swagger: config.Swagger{Enabled: tt.enabled, Path: "/docs"},
			}
			got := docsHandler(cfg)
			if (got == nil) != tt.wantNil {
				t.Fatalf("docsHandler() = %v, want nil: %v", got, tt.wantNil)
			}
		})
	}
}

func TestApp_Integration_NewRunClose(t *testing.T) {
	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("needs the compose environment (live postgres)")
	}

	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.env"))
	t.Setenv("APP_ENV", "dev")
	t.Setenv("APP_INIT_TIMEOUT", "5s")
	t.Setenv("APP_PORT_INTERNAL", "0")
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret")

	cfg, err := config.Load()
	if err != nil {
		t.Fatalf("config.Load: %v", err)
	}

	a, err := New(context.Background(), cfg)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if a.server.Addr() == "" {
		t.Error("server address is empty after New")
	}

	serveErr := make(chan error, 1)
	go func() { serveErr <- a.Run() }()
	time.Sleep(200 * time.Millisecond)

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if cerr := a.Close(shutdownCtx); cerr != nil {
		t.Errorf("Close: %v", cerr)
	}
	if rerr := <-serveErr; rerr != nil {
		t.Errorf("Run: %v", rerr)
	}
}
