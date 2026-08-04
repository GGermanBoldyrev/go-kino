-- +goose Up
CREATE TABLE verification_codes
(
    id           UUID        PRIMARY KEY DEFAULT uuidv7(),
    destination  TEXT        NOT NULL UNIQUE,
    code         TEXT        NOT NULL CHECK (length(code) = 6),
    attempts     SMALLINT    NOT NULL DEFAULT 0,
    max_attempts SMALLINT    NOT NULL DEFAULT 5,
    expires_at   TIMESTAMPTZ NOT NULL,
    resend_after TIMESTAMPTZ NOT NULL,
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at   TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TRIGGER set_timestamp_verification_codes
    BEFORE UPDATE
    ON verification_codes
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

CREATE INDEX idx_verification_codes_expires_at
    ON verification_codes (expires_at);

-- +goose Down
DROP TABLE IF EXISTS verification_codes;
