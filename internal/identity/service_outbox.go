package identity

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

type OutboxConfig struct {
	PollInterval  time.Duration
	RetryInterval time.Duration
	MaxAttempts   int
}

type outboxProcessor interface {
	Claim(ctx context.Context, maxAttempts int, retry time.Duration) ([]OutboxMessage, error)
	Delete(ctx context.Context, id string) error
}

func RunOutboxWorker(ctx context.Context, repo outboxProcessor, sender codeSender, cfg OutboxConfig) {
	ticker := time.NewTicker(cfg.PollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			processOutbox(ctx, repo, sender, cfg)
		}
	}
}

func processOutbox(ctx context.Context, repo outboxProcessor, sender codeSender, cfg OutboxConfig) {
	msgs, err := repo.Claim(ctx, cfg.MaxAttempts, cfg.RetryInterval)
	if err != nil {
		log.Warn().Err(err).Msg("outbox: claim failed")
		return
	}

	for _, m := range msgs {
		if err := sender.Send(ctx, m.Contact, m.Code); err != nil {
			log.Warn().Err(err).Str("destination", m.Contact.Value).Msg("outbox: send failed, will retry")
			continue
		}
		if err := repo.Delete(ctx, m.ID); err != nil {
			log.Warn().Err(err).Str("id", m.ID).Msg("outbox: delete after send failed")
		}
	}
}
