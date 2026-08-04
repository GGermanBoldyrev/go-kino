package identity

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/GGermanBoldyrev/go-kino/internal/domain"
)

const outboxBatch = 50

type OutboxRepo struct {
	pool *pgxpool.Pool
}

func NewOutboxRepo(pool *pgxpool.Pool) *OutboxRepo {
	return &OutboxRepo{pool: pool}
}

func (r *OutboxRepo) Enqueue(ctx context.Context, c domain.Contact, code string) error {
	_, err := r.pool.Exec(ctx, `
		INSERT INTO verification_outbox (channel, destination, code)
		VALUES ($1, $2, $3)
		ON CONFLICT (destination) DO UPDATE SET
			channel         = EXCLUDED.channel,
			code            = EXCLUDED.code,
			attempts        = 0,
			next_attempt_at = NOW()
	`, string(c.Channel), c.Value, code)
	return err
}

func (r *OutboxRepo) Claim(ctx context.Context, maxAttempts int, retry time.Duration) ([]OutboxMessage, error) {
	rows, err := r.pool.Query(ctx, `
		UPDATE verification_outbox
		SET attempts = attempts + 1, next_attempt_at = NOW() + make_interval(secs => $1)
		WHERE id IN (
			SELECT id FROM verification_outbox
			WHERE next_attempt_at <= NOW() AND attempts < $2
			ORDER BY next_attempt_at
			LIMIT $3
			FOR UPDATE SKIP LOCKED
		)
		RETURNING id, channel, destination, code
	`, retry.Seconds(), maxAttempts, outboxBatch)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var msgs []OutboxMessage
	for rows.Next() {
		var m OutboxMessage
		var channel string
		if err := rows.Scan(&m.ID, &channel, &m.Contact.Value, &m.Code); err != nil {
			return nil, err
		}
		m.Contact.Channel = domain.Channel(channel)
		msgs = append(msgs, m)
	}
	return msgs, rows.Err()
}

func (r *OutboxRepo) Delete(ctx context.Context, id string) error {
	_, err := r.pool.Exec(ctx, `DELETE FROM verification_outbox WHERE id = $1`, id)
	return err
}
