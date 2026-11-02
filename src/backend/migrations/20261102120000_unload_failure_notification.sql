-- +goose NO TRANSACTION

-- A row dead-lettered after a worker crash has nobody left to tell its owner, so
-- the row itself owes the notice. It is delivered like the creation notification:
-- claimed under its own lease, independent of the export's. Rows that failed
-- before this migration owe nothing.
-- +goose Up
ALTER TABLE unload_requests
    ADD COLUMN IF NOT EXISTS failure_notification_due_at timestamp with time zone,
    ADD COLUMN IF NOT EXISTS failure_notification_attempts integer DEFAULT 0 NOT NULL,
    ADD COLUMN IF NOT EXISTS failure_notification_retry_not_before timestamp with time zone,
    ADD COLUMN IF NOT EXISTS failure_notification_lease_token text,
    ADD COLUMN IF NOT EXISTS failure_notification_lease_expires_at timestamp with time zone,
    ADD COLUMN IF NOT EXISTS failure_notification_locked_by text,
    ADD COLUMN IF NOT EXISTS failure_notification_last_error text;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unload_requests_failure_notification_queue
    ON unload_requests (failure_notification_due_at, id)
    WHERE failure_notification_due_at IS NOT NULL;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_failure_notification_queue;

ALTER TABLE unload_requests
    DROP COLUMN IF EXISTS failure_notification_due_at,
    DROP COLUMN IF EXISTS failure_notification_attempts,
    DROP COLUMN IF EXISTS failure_notification_retry_not_before,
    DROP COLUMN IF EXISTS failure_notification_lease_token,
    DROP COLUMN IF EXISTS failure_notification_lease_expires_at,
    DROP COLUMN IF EXISTS failure_notification_locked_by,
    DROP COLUMN IF EXISTS failure_notification_last_error;
