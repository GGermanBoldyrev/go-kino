package audit

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"
)

type PGRecorder struct {
	pool *pgxpool.Pool
}

func NewPGRecorder(pool *pgxpool.Pool) *PGRecorder {
	return &PGRecorder{pool: pool}
}

func (r *PGRecorder) Record(ctx context.Context, e Entry) error {
	changes, err := json.Marshal(e.Changes)
	if err != nil {
		return fmt.Errorf("audit: marshal changes: %w", err)
	}

	req := RequestFromCtx(ctx)
	_, err = r.pool.Exec(ctx, `
		INSERT INTO audit_logs (entity, entity_id, actor_id, event, changes, ip_address, user_agent, url)
		VALUES ($1, $2, NULLIF($3, ''), $4, $5, NULLIF($6, ''), NULLIF($7, ''), NULLIF($8, ''))
	`, e.Entity, e.EntityID, ActorFromCtx(ctx), string(e.Event), changes, req.IP, req.UserAgent, req.URL)
	if err != nil {
		return fmt.Errorf("audit: insert: %w", err)
	}
	return nil
}
