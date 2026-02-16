-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS auth_token_blacklist (
    token_hash TEXT PRIMARY KEY,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auth_token_blacklist_expires_at
    ON auth_token_blacklist (expires_at);

CREATE TABLE IF NOT EXISTS auth_user_token_invalidations (
    user_id BIGINT PRIMARY KEY REFERENCES users (id) ON DELETE CASCADE,
    invalidated_at TIMESTAMPTZ NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_auth_user_token_invalidations_expires_at
    ON auth_user_token_invalidations (expires_at);

CREATE TABLE IF NOT EXISTS auth_refresh_sessions (
    token_hash TEXT PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    remember_me BOOLEAN NOT NULL DEFAULT FALSE,
    expires_at TIMESTAMPTZ NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    revoked_at TIMESTAMPTZ
);

CREATE INDEX IF NOT EXISTS idx_auth_refresh_sessions_user_id
    ON auth_refresh_sessions (user_id);

CREATE INDEX IF NOT EXISTS idx_auth_refresh_sessions_expires_at
    ON auth_refresh_sessions (expires_at);

CREATE INDEX IF NOT EXISTS idx_auth_refresh_sessions_revoked_at
    ON auth_refresh_sessions (revoked_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS auth_refresh_sessions;
DROP TABLE IF EXISTS auth_user_token_invalidations;
DROP TABLE IF EXISTS auth_token_blacklist;
-- +goose StatementEnd
