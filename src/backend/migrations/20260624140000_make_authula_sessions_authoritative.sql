-- +goose Up
-- +goose StatementBegin
WITH legacy_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
        OR google_sub IS NULL
        OR google_sub = ''
        OR google_email IS NULL
        OR google_email = ''
)
DELETE FROM indicator_feedback
WHERE created_by IN (SELECT id FROM legacy_users);

WITH legacy_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
        OR google_sub IS NULL
        OR google_sub = ''
        OR google_email IS NULL
        OR google_email = ''
)
DELETE FROM suspicious_contract_verdict_history
WHERE created_by IN (SELECT id FROM legacy_users);

WITH legacy_users AS (
    SELECT id
    FROM users
    WHERE provider <> 'google'
        OR google_sub IS NULL
        OR google_sub = ''
        OR google_email IS NULL
        OR google_email = ''
)
DELETE FROM suspicious_contract_verdicts
WHERE updated_by IN (SELECT id FROM legacy_users);

DELETE FROM users
WHERE provider <> 'google'
    OR google_sub IS NULL
    OR google_sub = ''
    OR google_email IS NULL
    OR google_email = '';

DROP TABLE IF EXISTS auth_refresh_sessions;
DROP TABLE IF EXISTS auth_user_token_invalidations;
DROP TABLE IF EXISTS auth_token_blacklist;

ALTER TABLE users
    DROP COLUMN IF EXISTS password,
    ALTER COLUMN provider SET DEFAULT 'google',
    ALTER COLUMN google_sub SET NOT NULL,
    ALTER COLUMN google_email SET NOT NULL;

ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_google_backed_chk,
    ADD CONSTRAINT users_google_backed_chk CHECK (
        provider = 'google' AND google_sub <> '' AND google_email <> ''
    );
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE users
    DROP CONSTRAINT IF EXISTS users_google_backed_chk,
    ADD COLUMN IF NOT EXISTS password TEXT NOT NULL DEFAULT '',
    ALTER COLUMN provider SET DEFAULT 'password',
    ALTER COLUMN google_sub DROP NOT NULL,
    ALTER COLUMN google_email DROP NOT NULL;

CREATE TABLE IF NOT EXISTS auth_token_blacklist (
    token_hash TEXT PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_user_token_invalidations (
    user_id BIGINT PRIMARY KEY,
    invalidated_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE IF NOT EXISTS auth_refresh_sessions (
    token_hash TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL,
    remember_me BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ
);
-- +goose StatementEnd
