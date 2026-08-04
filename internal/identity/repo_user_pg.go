package identity

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

type UserRepo struct {
	pool *pgxpool.Pool
}

func NewUserRepo(pool *pgxpool.Pool) *UserRepo {
	return &UserRepo{pool: pool}
}

const userColumns = `
	id, COALESCE(email, ''), COALESCE(phone, ''), password_hash,
	verified_at, data_policy_accepted_at, notifications_opt_in_at, created_at, updated_at`

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	err := row.Scan(
		&u.ID, &u.Email, &u.Phone, &u.PasswordHash,
		&u.VerifiedAt, &u.DataPolicyAcceptedAt, &u.NotificationsOptInAt,
		&u.CreatedAt, &u.UpdatedAt,
	)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepo) GetByIdentifier(ctx context.Context, value string) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE email = $1 OR phone = $1`, value))
}

func (r *UserRepo) GetByID(ctx context.Context, id string) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx,
		`SELECT `+userColumns+` FROM users WHERE id = $1`, id))
}

func (r *UserRepo) Create(ctx context.Context, input CreateUserInput) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx, `
		INSERT INTO users (email, phone, password_hash, data_policy_accepted_at, notifications_opt_in_at)
		VALUES (NULLIF($1, ''), NULLIF($2, ''), $3, CASE WHEN $4 THEN NOW() END, CASE WHEN $5 THEN NOW() END)
		RETURNING `+userColumns,
		input.Email, input.Phone, input.PasswordHash, input.DataPolicy, input.Notifications))
}

func (r *UserRepo) SetVerified(ctx context.Context, value string) error {
	_, err := r.pool.Exec(ctx,
		`UPDATE users SET verified_at = NOW() WHERE email = $1 OR phone = $1`,
		value,
	)
	return err
}
