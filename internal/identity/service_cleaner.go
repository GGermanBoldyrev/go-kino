package identity

import (
	"context"
	"time"

	"github.com/rs/zerolog/log"
)

type expiredPurger interface {
	DeleteExpired(ctx context.Context) error
}

func RunCodeCleaner(ctx context.Context, repo expiredPurger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := repo.DeleteExpired(ctx); err != nil {
				log.Error().Err(err).Msg("cleaner: failed to delete expired verification codes")
			}
		}
	}
}

func RunSessionCleaner(ctx context.Context, repo expiredPurger, interval time.Duration) {
	ticker := time.NewTicker(interval)
	defer ticker.Stop()

	for {
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
			if err := repo.DeleteExpired(ctx); err != nil {
				log.Error().Err(err).Msg("cleaner: failed to delete expired refresh sessions")
			}
		}
	}
}
