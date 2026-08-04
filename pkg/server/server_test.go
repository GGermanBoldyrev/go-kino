package server_test

import (
	"context"
	"errors"
	"net"
	"net/http"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/pkg/server"
)

func TestNew_PortDefaulting(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name     string
		cfg      server.Config
		wantAddr string
	}{
		{name: "zero config takes default port", cfg: server.Config{}, wantAddr: "0.0.0.0:8080"},
		{name: "explicit port wins", cfg: server.Config{Port: "9090"}, wantAddr: "0.0.0.0:9090"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()

			if got := server.New(tt.cfg, nil).Addr(); got != tt.wantAddr {
				t.Fatalf("Addr() = %q, want %q", got, tt.wantAddr)
			}
		})
	}
}

func TestServer_StartAndShutdown(t *testing.T) {
	t.Parallel()

	srv := server.New(server.Config{Port: "0"}, http.NotFoundHandler())

	serveErr := make(chan error, 1)
	go func() { serveErr <- srv.Start() }()
	time.Sleep(100 * time.Millisecond)

	ctx, cancel := context.WithTimeout(t.Context(), 2*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		t.Fatalf("Shutdown: %v", err)
	}

	select {
	case err := <-serveErr:
		if !errors.Is(err, http.ErrServerClosed) {
			t.Fatalf("Start returned %v, want http.ErrServerClosed", err)
		}
	case <-time.After(2 * time.Second):
		t.Fatal("Start did not return after Shutdown")
	}
}

func TestServer_StartOnBusyPort(t *testing.T) {
	t.Parallel()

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

	startErr := server.New(server.Config{Port: port}, nil).Start()
	if startErr == nil || errors.Is(startErr, http.ErrServerClosed) {
		t.Fatalf("Start on a busy port: err = %v, want a bind error", startErr)
	}
}
