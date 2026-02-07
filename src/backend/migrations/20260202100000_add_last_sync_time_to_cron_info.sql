-- +goose Up
ALTER TABLE cron_info ADD COLUMN IF NOT EXISTS last_sync_time TIMESTAMP WITH TIME ZONE;

-- Set initial sync time for contract entity (2 days ago to ensure first sync catches recent changes)
UPDATE cron_info
SET last_sync_time = NOW() - INTERVAL '2 days'
WHERE entity_type = 'contract' AND last_sync_time IS NULL;

-- +goose Down
ALTER TABLE cron_info DROP COLUMN IF EXISTS last_sync_time;
