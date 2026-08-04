-- +goose Up
CREATE TABLE verification_outbox
(
    id              UUID        PRIMARY KEY DEFAULT uuidv7(),
    channel         TEXT        NOT NULL CHECK (channel IN ('email', 'phone')),
    destination     TEXT        NOT NULL UNIQUE,
    code            TEXT        NOT NULL,
    attempts        SMALLINT    NOT NULL DEFAULT 0,
    next_attempt_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    created_at      TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_verification_outbox_due ON verification_outbox (next_attempt_at);

-- +goose Down
DROP TABLE IF EXISTS verification_outbox;
