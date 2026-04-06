-- +goose Up
ALTER TABLE unload_requests ADD COLUMN IF NOT EXISTS locked_at TIMESTAMPTZ;
ALTER TABLE unload_requests ADD COLUMN IF NOT EXISTS locked_by TEXT;

CREATE INDEX IF NOT EXISTS idx_unload_requests_queue
    ON unload_requests (priority DESC, created_at ASC)
    WHERE status = 1;

-- +goose Down
DROP INDEX IF EXISTS idx_unload_requests_queue;
ALTER TABLE unload_requests DROP COLUMN IF EXISTS locked_by;
ALTER TABLE unload_requests DROP COLUMN IF EXISTS locked_at;
