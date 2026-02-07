-- +goose Up
-- +goose NO TRANSACTION
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_cron_info_entity_type ON cron_info (entity_type);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_cron_info_entity_type;
