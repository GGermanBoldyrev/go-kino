package identity

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

func newRefreshUser(t *testing.T, repo *UserRepo) string {
	t.Helper()

	u, err := repo.Create(context.Background(), CreateUserInput{
		Email: uniqueEmail("sess"), PasswordHash: "x", DataPolicy: true,
	})
	if err != nil {
		t.Fatalf("seed user: %v", err)
	}
	return u.ID
}

type sessionState struct {
	rotated bool
	revoked bool
	exists  bool
}

func sessionFlags(t *testing.T, pool *pgxpool.Pool, hash []byte) sessionState {
	t.Helper()

	var rot, rev *time.Time
	err := pool.QueryRow(context.Background(),
		`SELECT rotated_at, revoked_at FROM refresh_sessions WHERE token_hash = $1`, hash).Scan(&rot, &rev)
	if errors.Is(err, pgx.ErrNoRows) {
		return sessionState{}
	}
	if err != nil {
		t.Fatalf("sessionFlags: %v", err)
	}
	return sessionState{rotated: rot != nil, revoked: rev != nil, exists: true}
}

func TestRefreshRepo_Integration(t *testing.T) {
	pool := livePool(t)
	repo := NewRefreshRepo(pool)
	userRepo := NewUserRepo(pool)
	ctx := context.Background()

	userID := newRefreshUser(t, userRepo)
	t.Cleanup(func() {
		if _, e := pool.Exec(ctx, "DELETE FROM users WHERE id = $1", userID); e != nil {
			t.Logf("cleanup user: %v", e)
		}
	})

	future := time.Now().Add(time.Hour)
	session := func(tok string) RefreshSession {
		return RefreshSession{UserID: userID, TokenHash: hashToken(tok), ClientType: ClientWeb, ExpiresAt: future}
	}

	t.Run("create then rotate spends the old and issues the new", func(t *testing.T) {
		if err := repo.Create(ctx, session("A")); err != nil {
			t.Fatalf("Create: %v", err)
		}

		res, err := repo.Rotate(ctx, hashToken("A"), hashToken("B"), future, time.Hour)
		if err != nil || !res.OK || res.UserID != userID {
			t.Fatalf("Rotate = %+v, %v; want {%s true}, nil", res, err, userID)
		}
		if !sessionFlags(t, pool, hashToken("A")).rotated {
			t.Error("old session not marked rotated")
		}
		if !sessionFlags(t, pool, hashToken("B")).exists {
			t.Error("new session was not inserted")
		}
	})

	t.Run("reuse beyond leeway revokes the whole family", func(t *testing.T) {
		if err := repo.Create(ctx, session("C")); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if res, err := repo.Rotate(ctx, hashToken("C"), hashToken("D"), future, time.Hour); err != nil || !res.OK {
			t.Fatalf("first Rotate = %+v, %v; want OK, nil", res, err)
		}

		res, err := repo.Rotate(ctx, hashToken("C"), hashToken("E"), future, 0)
		if err != nil || res.OK {
			t.Fatalf("reuse Rotate = %+v, %v; want not-OK, nil", res, err)
		}
		if !sessionFlags(t, pool, hashToken("D")).revoked {
			t.Error("active sibling session was not revoked on reuse")
		}
	})

	t.Run("reuse within leeway does not revoke the family", func(t *testing.T) {
		if err := repo.Create(ctx, session("F")); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if res, err := repo.Rotate(ctx, hashToken("F"), hashToken("G"), future, time.Hour); err != nil || !res.OK {
			t.Fatalf("first Rotate = %+v, %v; want OK, nil", res, err)
		}

		if res, err := repo.Rotate(ctx, hashToken("F"), hashToken("H"), future, time.Hour); err != nil || res.OK {
			t.Fatalf("reuse-within-leeway Rotate = %+v, %v; want not-OK, nil", res, err)
		}
		if sessionFlags(t, pool, hashToken("G")).revoked {
			t.Error("sibling revoked on a within-leeway retry, want it kept")
		}
	})

	t.Run("unknown, revoked and expired tokens do not rotate", func(t *testing.T) {
		if res, err := repo.Rotate(ctx, hashToken("nope"), hashToken("x1"), future, time.Hour); err != nil || res.OK {
			t.Errorf("unknown Rotate = %+v, %v; want not-OK, nil", res, err)
		}

		if err := repo.Create(ctx, session("I")); err != nil {
			t.Fatalf("Create: %v", err)
		}
		if err := repo.Revoke(ctx, hashToken("I")); err != nil {
			t.Fatalf("Revoke: %v", err)
		}
		if res, err := repo.Rotate(ctx, hashToken("I"), hashToken("x2"), future, time.Hour); err != nil || res.OK {
			t.Errorf("revoked Rotate = %+v, %v; want not-OK, nil", res, err)
		}

		past := time.Now().Add(-time.Minute)
		expired := RefreshSession{UserID: userID, TokenHash: hashToken("J"), ClientType: ClientWeb, ExpiresAt: past}
		if err := repo.Create(ctx, expired); err != nil {
			t.Fatalf("Create(expired): %v", err)
		}
		if res, err := repo.Rotate(ctx, hashToken("J"), hashToken("x3"), future, time.Hour); err != nil || res.OK {
			t.Errorf("expired Rotate = %+v, %v; want not-OK, nil", res, err)
		}
	})

	t.Run("DeleteExpired purges past-expiry sessions", func(t *testing.T) {
		past := time.Now().Add(-time.Minute)
		exp := RefreshSession{UserID: userID, TokenHash: hashToken("K"), ClientType: ClientWeb, ExpiresAt: past}
		if err := repo.Create(ctx, exp); err != nil {
			t.Fatalf("Create(expired): %v", err)
		}
		if err := repo.DeleteExpired(ctx); err != nil {
			t.Fatalf("DeleteExpired: %v", err)
		}
		if sessionFlags(t, pool, hashToken("K")).exists {
			t.Error("expired session survived DeleteExpired")
		}
	})

	t.Run("concurrent rotate of one token: exactly one wins", func(t *testing.T) {
		if err := repo.Create(ctx, session("R")); err != nil {
			t.Fatalf("Create: %v", err)
		}

		const racers = 8
		var wg sync.WaitGroup
		var mu sync.Mutex
		wins := 0
		for i := range racers {
			wg.Add(1)
			go func(n int) {
				defer wg.Done()
				newTok := hashToken("R-child-" + string(rune('a'+n)))
				if res, err := repo.Rotate(ctx, hashToken("R"), newTok, future, time.Hour); err == nil && res.OK {
					mu.Lock()
					wins++
					mu.Unlock()
				}
			}(i)
		}
		wg.Wait()

		if wins != 1 {
			t.Errorf("concurrent rotate winners = %d, want exactly 1", wins)
		}
	})
}
