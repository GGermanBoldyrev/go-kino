package identity

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type RefreshRepo struct {
	pool *pgxpool.Pool
}

func NewRefreshRepo(pool *pgxpool.Pool) *RefreshRepo {
	return &RefreshRepo{pool: pool}
}

func (r *RefreshRepo) Create(ctx context.Context, s RefreshSession) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO refresh_sessions (user_id, family_id, token_hash, client_type, expires_at)
		VALUES ($1, uuidv7(), $2, $3, $4)
	`, s.UserID, s.TokenHash, string(s.ClientType), s.ExpiresAt)
	return err
}

func (r *RefreshRepo) Rotate(
	ctx context.Context, oldHash, newHash []byte, expiresAt time.Time, leeway time.Duration,
) (RotateResult, error) {
	tx, beginErr := r.pool.Begin(ctx)
	if beginErr != nil {
		return RotateResult{}, beginErr
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit; rolls back on any early return

	var userID, familyID, clientType string
	claimErr := tx.QueryRow(ctx, `
		UPDATE refresh_sessions SET rotated_at = NOW()
		WHERE token_hash = $1 AND rotated_at IS NULL AND revoked_at IS NULL AND expires_at > NOW()
		RETURNING user_id, family_id, client_type
	`, oldHash).Scan(&userID, &familyID, &clientType)

	switch {
	case claimErr == nil:
		if _, err := tx.Exec(ctx, `
			INSERT INTO refresh_sessions (user_id, family_id, token_hash, client_type, expires_at)
			VALUES ($1, $2, $3, $4, $5)
		`, userID, familyID, newHash, clientType, expiresAt); err != nil {
			return RotateResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return RotateResult{}, err
		}
		return RotateResult{UserID: userID, OK: true}, nil

	case errors.Is(claimErr, pgx.ErrNoRows):
		if err := revokeFamilyOnReuse(ctx, tx, oldHash, leeway); err != nil {
			return RotateResult{}, err
		}
		if err := tx.Commit(ctx); err != nil {
			return RotateResult{}, err
		}
		return RotateResult{}, nil

	default:
		return RotateResult{}, claimErr
	}
}

func revokeFamilyOnReuse(ctx context.Context, tx pgx.Tx, oldHash []byte, leeway time.Duration) error {
	_, err := tx.Exec(ctx, `
		UPDATE refresh_sessions SET revoked_at = NOW()
		WHERE revoked_at IS NULL AND family_id = (
			SELECT family_id FROM refresh_sessions
			WHERE token_hash = $1
			  AND rotated_at IS NOT NULL
			  AND rotated_at < NOW() - make_interval(secs => $2)
		)
	`, oldHash, leeway.Seconds())
	return err
}

func (r *RefreshRepo) Revoke(ctx context.Context, tokenHash []byte) error {
	_, err := r.pool.Exec(ctx, `
		UPDATE refresh_sessions SET revoked_at = NOW()
		WHERE token_hash = $1 AND revoked_at IS NULL
	`, tokenHash)
	return err
}

func (r *RefreshRepo) DeleteExpired(ctx context.Context) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM refresh_sessions WHERE expires_at < NOW()`)
	return err
}
