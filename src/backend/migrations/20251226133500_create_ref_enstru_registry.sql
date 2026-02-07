-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE IF NOT EXISTS ref_enstru_registry (
                                                   id BIGSERIAL PRIMARY KEY,
                                                   ref_enstru_code TEXT NOT NULL UNIQUE,
                                                   created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
                                                   updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_ref_enstru_registry_code
    ON ref_enstru_registry(ref_enstru_code);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_ref_enstru_registry_id
    ON ref_enstru_registry(id);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_ref_enstru_registry_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_ref_enstru_registry_code;
DROP TABLE IF EXISTS ref_enstru_registry;