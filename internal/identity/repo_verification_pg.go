package identity

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type VerificationRepo struct {
	pool *pgxpool.Pool
}

func NewVerificationRepo(pool *pgxpool.Pool) *VerificationRepo {
	return &VerificationRepo{pool: pool}
}

func (r *VerificationRepo) Upsert(
	ctx context.Context, destination, code string, expiresAt, resendAfter time.Time,
) (bool, error) {
	var id string
	err := r.pool.QueryRow(ctx, `
		INSERT INTO verification_codes (destination, code, expires_at, resend_after)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (destination) DO UPDATE SET
			code         = EXCLUDED.code,
			attempts     = 0,
			expires_at   = EXCLUDED.expires_at,
			resend_after = EXCLUDED.resend_after,
			created_at   = NOW()
		WHERE verification_codes.resend_after <= NOW()
		RETURNING id
	`, destination, code, expiresAt, resendAfter).Scan(&id)
	if errors.Is(err, pgx.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	return true, nil
}

func (r *VerificationRepo) GetByDestination(ctx context.Context, destination string) (*domain.VerificationCode, error) {
	var v domain.VerificationCode
	err := r.pool.QueryRow(ctx, `
		SELECT id, destination, code, attempts, max_attempts, expires_at, resend_after, created_at
		FROM verification_codes WHERE destination = $1
	`, destination).Scan(
		&v.ID, &v.Destination, &v.Code,
		&v.Attempts, &v.MaxAttempts,
		&v.ExpiresAt, &v.ResendAfter, &v.CreatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &v, nil
}

func (r *VerificationRepo) IncrAttempts(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE verification_codes SET attempts = attempts + 1 WHERE id = $1`, id,
	)
	return err
}

func (r *VerificationRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM verification_codes WHERE id = $1`, id,
	)
	return err
}

func (r *VerificationRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.pool.Exec(ctx,
		`DELETE FROM verification_codes WHERE expires_at < NOW()`,
	)
	return err
}
