package identity

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"
)

var errStub = errors.New("stub delete error")

type stubPurger struct {
	mu      sync.Mutex
	deletes int
	err     error
}

func (s *stubPurger) DeleteExpired(context.Context) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deletes++
	return s.err
}

func (s *stubPurger) count() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.deletes
}

var _ expiredPurger = (*stubPurger)(nil)

func waitFor(t *testing.T, cond func() bool) {
	t.Helper()

	deadline := time.After(2 * time.Second)
	tick := time.NewTicker(2 * time.Millisecond)
	defer tick.Stop()

	for {
		if cond() {
			return
		}
		select {
		case <-deadline:
			t.Fatal("condition not met before timeout")
		case <-tick.C:
		}
	}
}

func TestRunCodeCleaner_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	repo := &stubPurger{}

	done := make(chan struct{})
	go func() {
		RunCodeCleaner(ctx, repo, time.Hour)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunCodeCleaner did not return after context cancel")
	}

	if got := repo.count(); got != 0 {
		t.Errorf("DeleteExpired called %d times, want 0 before the first tick", got)
	}
}

func TestRunCodeCleaner_PurgesOnTick(t *testing.T) {
	repo := &stubPurger{}

	go RunCodeCleaner(t.Context(), repo, time.Millisecond)

	waitFor(t, func() bool { return repo.count() > 0 })
}

func TestRunCodeCleaner_ContinuesAfterDeleteError(t *testing.T) {
	repo := &stubPurger{err: errStub}

	go RunCodeCleaner(t.Context(), repo, time.Millisecond)

	waitFor(t, func() bool { return repo.count() >= 2 })
}

func TestRunSessionCleaner_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	repo := &stubPurger{}

	done := make(chan struct{})
	go func() {
		RunSessionCleaner(ctx, repo, time.Hour)
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunSessionCleaner did not return after context cancel")
	}

	if got := repo.count(); got != 0 {
		t.Errorf("DeleteExpired called %d times, want 0 before the first tick", got)
	}
}

func TestRunSessionCleaner_PurgesOnTick(t *testing.T) {
	repo := &stubPurger{}

	go RunSessionCleaner(t.Context(), repo, time.Millisecond)

	waitFor(t, func() bool { return repo.count() > 0 })
}

func TestRunSessionCleaner_ContinuesAfterDeleteError(t *testing.T) {
	repo := &stubPurger{err: errStub}

	go RunSessionCleaner(t.Context(), repo, time.Millisecond)

	waitFor(t, func() bool { return repo.count() >= 2 })
}
