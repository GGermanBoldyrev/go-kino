package redis

import (
	"testing"

	"github.com/redis/go-redis/v9"
)

func TestClientWrappers(t *testing.T) {
	t.Parallel()

	c := &Client{Client: redis.NewClient(&redis.Options{Addr: "127.0.0.1:1"})}

	if err := c.Ping(t.Context()); err == nil {
		t.Error("Ping without a server: want error, got nil")
	}
	if err := c.Close(t.Context()); err != nil {
		t.Errorf("Close: %v", err)
	}
}
