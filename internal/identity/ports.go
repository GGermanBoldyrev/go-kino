package identity

import (
	"context"
	"time"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type userReader interface {
	GetByIdentifier(ctx context.Context, value string) (*domain.User, error)
	GetByID(ctx context.Context, id string) (*domain.User, error)
}

type userWriter interface {
	Create(ctx context.Context, input CreateUserInput) (*domain.User, error)
	SetVerified(ctx context.Context, value string) error
}

type verificationRepo interface {
	Upsert(
		ctx context.Context,
		destination, code string,
		expiresAt, resendAfter time.Time,
	) (bool, error)
	GetByDestination(ctx context.Context, destination string) (*domain.VerificationCode, error)
	IncrAttempts(ctx context.Context, id string) error
	Delete(ctx context.Context, id string) error
}

type codeSender interface {
	Send(ctx context.Context, c domain.Contact, code string) error
}

type outboxEnqueuer interface {
	Enqueue(ctx context.Context, c domain.Contact, code string) error
}

type refreshSessionRepo interface {
	Create(ctx context.Context, s RefreshSession) error
	Rotate(
		ctx context.Context,
		oldHash, newHash []byte,
		expiresAt time.Time,
		leeway time.Duration,
	) (RotateResult, error)
	Revoke(ctx context.Context, tokenHash []byte) error
}
