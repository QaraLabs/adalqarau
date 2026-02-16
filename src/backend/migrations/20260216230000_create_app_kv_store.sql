-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS app_kv_store (
    kv_key TEXT PRIMARY KEY,
    kv_value TEXT NOT NULL,
    expires_at TIMESTAMPTZ NOT NULL,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX IF NOT EXISTS idx_app_kv_store_expires_at
    ON app_kv_store (expires_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS app_kv_store;
-- +goose StatementEnd
