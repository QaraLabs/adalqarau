-- +goose NO TRANSACTION
-- +goose Up

-- A failed CREATE INDEX CONCURRENTLY can leave an invalid index behind. Dropping
-- it first makes a retry safe before Goose records this migration version.
DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_retry_queue;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unload_requests_retry_queue
    ON unload_requests (status, retry_not_before, created_at);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_retry_queue;
