package redis_test

import (
	"context"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"

	"github.com/GGermanBoldyrev/go-kino/pkg/cache/redis"
)

func TestNew_RequiresHost(t *testing.T) {
	t.Parallel()

	if _, err := redis.New(t.Context(), redis.Config{}); err == nil {
		t.Fatal("New() with empty host: want error, got nil")
	}
}

func TestNew_PingError(t *testing.T) {
	t.Parallel()

	ctx, cancel := context.WithTimeout(t.Context(), 3*time.Second)
	defer cancel()

	_, err := redis.New(ctx, redis.Config{Host: "127.0.0.1", Port: 1})
	if err == nil || !strings.Contains(err.Error(), "ping") {
		t.Fatalf("New() error = %v, want a ping error", err)
	}
}

func TestNew_HappyAgainstMiniredis(t *testing.T) {
	t.Parallel()

	mr := miniredis.RunT(t)
	host, portStr, err := net.SplitHostPort(mr.Addr())
	if err != nil {
		t.Fatalf("split addr: %v", err)
	}
	port, err := strconv.Atoi(portStr)
	if err != nil {
		t.Fatalf("port: %v", err)
	}

	c, err := redis.New(t.Context(), redis.Config{Host: host, Port: port})
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	if err := c.Ping(t.Context()); err != nil {
		t.Errorf("Ping: %v", err)
	}
	if err := c.Close(t.Context()); err != nil {
		t.Errorf("Close: %v", err)
	}
}
