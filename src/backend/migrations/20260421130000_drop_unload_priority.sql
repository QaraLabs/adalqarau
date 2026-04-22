-- +goose Up
DROP INDEX IF EXISTS idx_unload_requests_queue;
ALTER TABLE unload_requests DROP COLUMN IF EXISTS priority;
CREATE INDEX IF NOT EXISTS idx_unload_requests_queue
    ON unload_requests (created_at ASC)
    WHERE status = 1;

-- +goose Down
DROP INDEX IF EXISTS idx_unload_requests_queue;
ALTER TABLE unload_requests ADD COLUMN IF NOT EXISTS priority INTEGER NOT NULL DEFAULT 3;
CREATE INDEX IF NOT EXISTS idx_unload_requests_queue
    ON unload_requests (priority DESC, created_at ASC)
    WHERE status = 1;
