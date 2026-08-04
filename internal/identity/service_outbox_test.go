package identity

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type fakeOutboxProcessor struct {
	mu         sync.Mutex
	claim      []OutboxMessage
	claimErr   error
	deleteErr  error
	deleted    []string
	claimCalls int
}

func (p *fakeOutboxProcessor) Claim(_ context.Context, _ int, _ time.Duration) ([]OutboxMessage, error) {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.claimCalls++
	if p.claimErr != nil {
		return nil, p.claimErr
	}
	msgs := p.claim
	p.claim = nil
	return msgs, nil
}

func (p *fakeOutboxProcessor) Delete(_ context.Context, id string) error {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.deleted = append(p.deleted, id)
	return p.deleteErr
}

func (p *fakeOutboxProcessor) claimCount() int {
	p.mu.Lock()
	defer p.mu.Unlock()
	return p.claimCalls
}

var _ outboxProcessor = (*fakeOutboxProcessor)(nil)

func outboxCfg() OutboxConfig {
	return OutboxConfig{PollInterval: time.Millisecond, RetryInterval: time.Minute, MaxAttempts: 5}
}

func outMsg(id, to string) OutboxMessage {
	return OutboxMessage{ID: id, Contact: domain.Contact{Channel: domain.ChannelEmail, Value: to}, Code: "123456"}
}

func TestProcessOutbox_DeliversAndDeletes(t *testing.T) {
	t.Parallel()

	repo := &fakeOutboxProcessor{claim: []OutboxMessage{outMsg("m1", "a@x"), outMsg("m2", "b@x")}}
	sender := &fakeSender{}

	processOutbox(context.Background(), repo, sender, outboxCfg())

	if sender.calls != 2 {
		t.Errorf("sender.calls = %d, want 2", sender.calls)
	}
	if len(repo.deleted) != 2 {
		t.Errorf("deleted = %v, want both delivered messages deleted", repo.deleted)
	}
}

func TestProcessOutbox_SendFailureKeepsMessage(t *testing.T) {
	t.Parallel()

	repo := &fakeOutboxProcessor{claim: []OutboxMessage{outMsg("m1", "a@x")}}
	sender := &fakeSender{err: errors.New("smtp down")}

	processOutbox(context.Background(), repo, sender, outboxCfg())

	if len(repo.deleted) != 0 {
		t.Errorf("deleted = %v, want none — a failed send stays for retry", repo.deleted)
	}
}

func TestProcessOutbox_DeleteFailureIsHarmless(t *testing.T) {
	t.Parallel()

	repo := &fakeOutboxProcessor{claim: []OutboxMessage{outMsg("m1", "a@x")}, deleteErr: errors.New("db down")}
	sender := &fakeSender{}

	processOutbox(context.Background(), repo, sender, outboxCfg())

	if sender.calls != 1 {
		t.Errorf("sender.calls = %d, want 1 (delivered despite the delete error)", sender.calls)
	}
}

func TestProcessOutbox_ClaimErrorIsHandled(t *testing.T) {
	t.Parallel()

	repo := &fakeOutboxProcessor{claimErr: errors.New("db down")}
	sender := &fakeSender{}

	processOutbox(context.Background(), repo, sender, outboxCfg())

	if sender.calls != 0 {
		t.Errorf("sender.calls = %d, want 0 when claim fails", sender.calls)
	}
}

func TestRunOutboxWorker_StopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	repo := &fakeOutboxProcessor{}

	done := make(chan struct{})
	go func() {
		RunOutboxWorker(ctx, repo, &fakeSender{},
			OutboxConfig{PollInterval: time.Hour, RetryInterval: time.Minute, MaxAttempts: 5})
		close(done)
	}()

	cancel()
	select {
	case <-done:
	case <-time.After(2 * time.Second):
		t.Fatal("RunOutboxWorker did not return after context cancel")
	}
}

func TestRunOutboxWorker_PollsOnTick(t *testing.T) {
	repo := &fakeOutboxProcessor{claim: []OutboxMessage{outMsg("m1", "a@x")}}

	go RunOutboxWorker(t.Context(), repo, &fakeSender{}, outboxCfg())

	waitFor(t, func() bool { return repo.claimCount() > 0 })
}
