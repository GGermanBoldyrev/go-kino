package main

import (
	"errors"
	"net"
	"os"
	"path/filepath"
	"syscall"
	"testing"
	"time"
)

func setBaseEnv(t *testing.T) {
	t.Helper()

	t.Setenv("CONFIG_PATH", filepath.Join(t.TempDir(), "missing.env"))
	t.Setenv("APP_ENV", "dev")
	t.Setenv("APP_INIT_TIMEOUT", "5s")
	t.Setenv("APP_PORT_INTERNAL", "0")
	t.Setenv("JWT_ACCESS_SECRET", "test-access-secret")
	t.Setenv("JWT_REFRESH_SECRET", "test-refresh-secret")
}

func TestRun_ConfigError(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("APP_ENV", "broken")

	if got := run(); got != 1 {
		t.Fatalf("run() = %d, want 1", got)
	}
}

func TestRun_InitErrorWhenPostgresUnreachable(t *testing.T) {
	setBaseEnv(t)
	t.Setenv("POSTGRES_HOST", "127.0.0.1")
	t.Setenv("POSTGRES_PORT", "1")
	t.Setenv("POSTGRES_USER", "u")
	t.Setenv("POSTGRES_PASSWORD", "p")
	t.Setenv("POSTGRES_CONNECT_TIMEOUT", "500ms")

	if got := run(); got != 1 {
		t.Fatalf("run() = %d, want 1", got)
	}
}

func TestRun_ServerStartError(t *testing.T) {
	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("needs the compose environment (live postgres)")
	}
	setBaseEnv(t)

	ln, err := net.Listen("tcp", ":0")
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	t.Cleanup(func() {
		if cerr := ln.Close(); cerr != nil && !errors.Is(cerr, net.ErrClosed) {
			t.Errorf("close listener: %v", cerr)
		}
	})
	_, port, err := net.SplitHostPort(ln.Addr().String())
	if err != nil {
		t.Fatalf("split addr: %v", err)
	}
	t.Setenv("APP_PORT_INTERNAL", port)

	if got := run(); got != 1 {
		t.Fatalf("run() = %d, want 1 when the server cannot bind", got)
	}
}

func TestRun_GracefulShutdownOnSIGTERM(t *testing.T) {
	if os.Getenv("POSTGRES_HOST") == "" {
		t.Skip("needs the compose environment (live postgres)")
	}
	setBaseEnv(t)

	done := make(chan int, 1)
	go func() { done <- run() }()

	time.Sleep(1500 * time.Millisecond)
	if err := syscall.Kill(os.Getpid(), syscall.SIGTERM); err != nil {
		t.Fatalf("send SIGTERM: %v", err)
	}

	select {
	case code := <-done:
		if code != 0 {
			t.Fatalf("run() = %d, want 0 after graceful shutdown", code)
		}
	case <-time.After(10 * time.Second):
		t.Fatal("run() did not return after SIGTERM")
	}
}
