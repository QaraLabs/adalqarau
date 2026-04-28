-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_analytics_company_indicator_updated_at
    ON analytics_company_indicator_counts (updated_at DESC)
    WHERE updated_at IS NOT NULL;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_analytics_company_indicator_updated_at;
