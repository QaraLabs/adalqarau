-- +goose Up
-- +goose StatementBegin
ALTER TABLE users
    ADD COLUMN IF NOT EXISTS provider TEXT NOT NULL DEFAULT 'password',
    ADD COLUMN IF NOT EXISTS google_sub TEXT,
    ADD COLUMN IF NOT EXISTS google_email TEXT;

CREATE UNIQUE INDEX IF NOT EXISTS users_provider_google_sub_idx
    ON users (provider, google_sub)
    WHERE google_sub IS NOT NULL;

CREATE UNIQUE INDEX IF NOT EXISTS users_provider_google_email_idx
    ON users (provider, google_email)
    WHERE google_email IS NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS users_provider_google_email_idx;
DROP INDEX IF EXISTS users_provider_google_sub_idx;

ALTER TABLE users
    DROP COLUMN IF EXISTS google_email,
    DROP COLUMN IF EXISTS google_sub,
    DROP COLUMN IF EXISTS provider;
-- +goose StatementEnd
