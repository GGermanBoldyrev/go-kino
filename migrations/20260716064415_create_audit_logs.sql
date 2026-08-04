-- +goose Up
CREATE TABLE audit_logs
(
    id         UUID        PRIMARY KEY DEFAULT uuidv7(),
    batch_id   UUID,
    entity     TEXT        NOT NULL,
    entity_id  TEXT        NOT NULL,
    actor_id   TEXT,
    event      TEXT        NOT NULL CHECK (event IN ('created', 'updated', 'deleted', 'restored')),
    changes    JSONB       NOT NULL DEFAULT '[]',
    ip_address TEXT,
    user_agent TEXT,
    url        TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_audit_logs_entity ON audit_logs (entity, entity_id, id DESC);
CREATE INDEX idx_audit_logs_actor ON audit_logs (actor_id) WHERE actor_id IS NOT NULL;

-- +goose Down
DROP TABLE IF EXISTS audit_logs;
