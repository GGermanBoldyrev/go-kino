-- +goose Up
CREATE TABLE users
(
    id            UUID        PRIMARY KEY DEFAULT uuidv7(),
    email         TEXT        UNIQUE CHECK (email IS NULL OR email = lower(email)),
    phone         TEXT        UNIQUE,
    password_hash TEXT        NOT NULL,
    verified_at             TIMESTAMPTZ,
    data_policy_accepted_at TIMESTAMPTZ,
    notifications_opt_in_at TIMESTAMPTZ,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_email_or_phone CHECK (email IS NOT NULL OR phone IS NOT NULL)
);

CREATE TRIGGER set_timestamp_users
    BEFORE UPDATE ON users
    FOR EACH ROW
    EXECUTE FUNCTION trigger_set_timestamp();

-- +goose Down
DROP TABLE IF EXISTS users;
