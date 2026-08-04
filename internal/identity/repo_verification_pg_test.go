package identity

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func TestVerificationRepo_Integration(t *testing.T) {
	pool := livePool(t)
	repo := NewVerificationRepo(pool)
	ctx := context.Background()

	email := uniqueEmail("ver")
	t.Cleanup(func() {
		if _, e := pool.Exec(ctx, "DELETE FROM verification_codes WHERE destination = $1", email); e != nil {
			t.Logf("cleanup verification_codes: %v", e)
		}
	})

	now := time.Now()

	_, err := repo.GetByDestination(ctx, email)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("GetByEmail before upsert = %v, want ErrNotFound", err)
	}

	issued, err := repo.Upsert(ctx, email, "111111", now.Add(15*time.Minute), now.Add(time.Minute))
	if err != nil || !issued {
		t.Fatalf("Upsert(new) = %v, %v; want issued=true", issued, err)
	}
	vc, err := repo.GetByDestination(ctx, email)
	if err != nil || vc.Code != "111111" || vc.Attempts != 0 || vc.MaxAttempts == 0 {
		t.Fatalf("GetByEmail = %+v, %v; want the stored code with schema defaults", vc, err)
	}

	issued, err = repo.Upsert(ctx, email, "222222", now.Add(15*time.Minute), now.Add(time.Minute))
	if err != nil {
		t.Fatalf("Upsert(cooldown): %v", err)
	}
	if issued {
		t.Error("Upsert re-issued while cooldown active, want issued=false")
	}
	blocked, err := repo.GetByDestination(ctx, email)
	if err != nil || blocked.Code != "111111" {
		t.Errorf("code under active cooldown = %+v, %v; want 111111 unchanged", blocked, err)
	}

	if err = repo.IncrAttempts(ctx, vc.ID); err != nil {
		t.Fatalf("IncrAttempts: %v", err)
	}
	bumped, err := repo.GetByDestination(ctx, email)
	if err != nil || bumped.Attempts != 1 {
		t.Errorf("Attempts = %d (err %v), want 1", bumped.Attempts, err)
	}

	_, err = pool.Exec(ctx,
		"UPDATE verification_codes SET resend_after = $2 WHERE destination = $1", email, now.Add(-time.Minute))
	if err != nil {
		t.Fatalf("age cooldown: %v", err)
	}
	issued, err = repo.Upsert(ctx, email, "333333", now.Add(15*time.Minute), now.Add(time.Minute))
	if err != nil || !issued {
		t.Fatalf("Upsert(past cooldown) = %v, %v; want issued=true", issued, err)
	}
	fresh, err := repo.GetByDestination(ctx, email)
	if err != nil || fresh.Code != "333333" || fresh.Attempts != 0 {
		t.Errorf("re-issued = %+v, %v; want code 333333 with attempts reset to 0", fresh, err)
	}

	if err = repo.Delete(ctx, fresh.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	_, err = repo.GetByDestination(ctx, email)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("after Delete = %v, want ErrNotFound", err)
	}

	_, err = repo.Upsert(ctx, email, "444444", now.Add(-time.Minute), now.Add(-time.Minute))
	if err != nil {
		t.Fatalf("Upsert(expired): %v", err)
	}
	if err = repo.DeleteExpired(ctx); err != nil {
		t.Fatalf("DeleteExpired: %v", err)
	}
	_, err = repo.GetByDestination(ctx, email)
	if !errors.Is(err, domain.ErrNotFound) {
		t.Errorf("expired row survived DeleteExpired = %v, want ErrNotFound", err)
	}
}
