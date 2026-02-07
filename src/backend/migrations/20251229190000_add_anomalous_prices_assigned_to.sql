-- +goose Up
ALTER TABLE anomalous_prices ADD COLUMN IF NOT EXISTS assigned_to TEXT;

CREATE INDEX IF NOT EXISTS idx_anomalous_prices_assigned_to
    ON anomalous_prices(assigned_to) WHERE assigned_to IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_assigned_to;
ALTER TABLE anomalous_prices DROP COLUMN IF EXISTS assigned_to;
