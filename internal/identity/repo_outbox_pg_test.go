package identity

import (
	"context"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

func claimedFor(msgs []OutboxMessage, dest string) *OutboxMessage {
	for i := range msgs {
		if msgs[i].Contact.Value == dest {
			return &msgs[i]
		}
	}
	return nil
}

func TestOutboxRepo_Integration(t *testing.T) {
	pool := livePool(t)
	repo := NewOutboxRepo(pool)
	ctx := context.Background()

	dest := uniqueEmail("outbox")
	contact := domain.Contact{Channel: domain.ChannelEmail, Value: dest}
	t.Cleanup(func() {
		if _, e := pool.Exec(ctx, "DELETE FROM verification_outbox WHERE destination = $1", dest); e != nil {
			t.Logf("cleanup outbox: %v", e)
		}
	})

	if err := repo.Enqueue(ctx, contact, "111111"); err != nil {
		t.Fatalf("Enqueue: %v", err)
	}
	if err := repo.Enqueue(ctx, contact, "222222"); err != nil {
		t.Fatalf("Enqueue (resend): %v", err)
	}

	msgs, err := repo.Claim(ctx, 5, time.Minute)
	if err != nil {
		t.Fatalf("Claim: %v", err)
	}
	got := claimedFor(msgs, dest)
	if got == nil {
		t.Fatalf("Claim did not return the enqueued message (got %d)", len(msgs))
	}
	if got.Code != "222222" || got.Contact.Channel != domain.ChannelEmail {
		t.Errorf("claimed = %+v, want latest code 222222 on the email channel", got)
	}

	again, err := repo.Claim(ctx, 5, time.Minute)
	if err != nil {
		t.Fatalf("Claim again: %v", err)
	}
	if claimedFor(again, dest) != nil {
		t.Error("message re-claimed immediately, want it deferred by backoff")
	}

	if _, capErr := pool.Exec(
		ctx,
		"UPDATE verification_outbox SET attempts = 5, next_attempt_at = NOW() WHERE destination = $1",
		dest,
	); capErr != nil {
		t.Fatalf("cap attempts: %v", capErr)
	}
	capped, err := repo.Claim(ctx, 5, time.Minute)
	if err != nil {
		t.Fatalf("Claim (capped): %v", err)
	}
	if claimedFor(capped, dest) != nil {
		t.Error("claimed a message at the attempt cap, want it skipped")
	}

	if err := repo.Delete(ctx, got.ID); err != nil {
		t.Fatalf("Delete: %v", err)
	}
	var count int
	if err := pool.QueryRow(ctx, "SELECT COUNT(*) FROM verification_outbox WHERE destination = $1", dest).
		Scan(&count); err != nil {
		t.Fatalf("count: %v", err)
	}
	if count != 0 {
		t.Errorf("count after Delete = %d, want 0", count)
	}
}
