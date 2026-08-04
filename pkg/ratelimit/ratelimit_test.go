package ratelimit_test

import (
	"context"
	"testing"
	"time"

	"github.com/alicebob/miniredis/v2"
	"github.com/redis/go-redis/v9"

	"github.com/GGermanBoldyrev/go-kino/pkg/ratelimit"
)

const testWindow = time.Minute

func newLimiter(t *testing.T, limit int) (*ratelimit.Limiter, *miniredis.Miniredis) {
	t.Helper()

	mr := miniredis.RunT(t)
	client := redis.NewClient(&redis.Options{Addr: mr.Addr()})
	t.Cleanup(func() {
		if err := client.Close(); err != nil {
			t.Logf("close client: %v", err)
		}
	})
	return ratelimit.New(client, limit, testWindow), mr
}

func mustAllow(t *testing.T, l *ratelimit.Limiter, key string) bool {
	t.Helper()

	allowed, _, err := l.Allow(context.Background(), key)
	if err != nil {
		t.Fatalf("Allow(%q): %v", key, err)
	}
	return allowed
}

func TestLimiter_AllowsUnderLimitThenDenies(t *testing.T) {
	t.Parallel()

	l, _ := newLimiter(t, 3)

	for i := 1; i <= 3; i++ {
		if !mustAllow(t, l, "k") {
			t.Fatalf("hit %d denied, want allowed under limit 3", i)
		}
	}

	allowed, retryAfter, err := l.Allow(context.Background(), "k")
	if err != nil {
		t.Fatalf("Allow: %v", err)
	}
	if allowed {
		t.Error("4th hit allowed, want denied over limit 3")
	}
	if retryAfter <= 0 {
		t.Errorf("retryAfter = %v, want > 0 on denial", retryAfter)
	}
}

func TestLimiter_WindowResets(t *testing.T) {
	t.Parallel()

	l, mr := newLimiter(t, 1)

	if !mustAllow(t, l, "k") {
		t.Fatal("first hit denied")
	}
	if mustAllow(t, l, "k") {
		t.Fatal("second hit allowed under limit 1")
	}

	mr.FastForward(testWindow + time.Second)

	if !mustAllow(t, l, "k") {
		t.Error("hit after window reset denied, want allowed")
	}
}

func TestLimiter_KeysAreIsolated(t *testing.T) {
	t.Parallel()

	l, _ := newLimiter(t, 1)

	if !mustAllow(t, l, "a") {
		t.Fatal("key a denied")
	}
	if !mustAllow(t, l, "b") {
		t.Error("key b denied — counters are not isolated per key")
	}
}

func TestLimiter_InfraError(t *testing.T) {
	t.Parallel()

	l, mr := newLimiter(t, 3)
	mr.Close()

	if _, _, err := l.Allow(context.Background(), "k"); err == nil {
		t.Error("Allow with a dead server: want error, got nil")
	}
}
