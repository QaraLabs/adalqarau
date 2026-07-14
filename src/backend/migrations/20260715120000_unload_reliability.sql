-- +goose NO TRANSACTION
-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '30min';

-- +goose StatementBegin
DO $$
DECLARE
    attempts_nullable BOOLEAN;
BEGIN
    SELECT COALESCE(bool_or(is_nullable = 'YES'), FALSE)
    INTO attempts_nullable
    FROM information_schema.columns
    WHERE table_schema = current_schema()
      AND table_name = 'unload_requests'
      AND column_name = 'attempts';

    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'unload_requests'
          AND column_name = 'attempts' AND data_type <> 'integer'
    ) THEN
        RAISE EXCEPTION 'unload_requests.attempts must be integer';
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'unload_requests'
          AND column_name = 'last_error' AND data_type <> 'text'
    ) THEN
        RAISE EXCEPTION 'unload_requests.last_error must be text';
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'unload_requests'
          AND column_name = 'lease_token' AND data_type <> 'text'
    ) THEN
        RAISE EXCEPTION 'unload_requests.lease_token must be text';
    END IF;
    IF EXISTS (
        SELECT 1 FROM information_schema.columns
        WHERE table_schema = current_schema() AND table_name = 'unload_requests'
          AND column_name = 'retry_not_before' AND data_type <> 'timestamp with time zone'
    ) THEN
        RAISE EXCEPTION 'unload_requests.retry_not_before must be timestamptz';
    END IF;

    ALTER TABLE unload_requests
        ADD COLUMN IF NOT EXISTS attempts INTEGER NOT NULL DEFAULT 0,
        ADD COLUMN IF NOT EXISTS last_error TEXT,
        ADD COLUMN IF NOT EXISTS lease_token TEXT,
        ADD COLUMN IF NOT EXISTS retry_not_before TIMESTAMPTZ;

    ALTER TABLE unload_requests
        ALTER COLUMN attempts SET DEFAULT 0;

    IF attempts_nullable THEN
        UPDATE unload_requests SET attempts = 0 WHERE attempts IS NULL;
    END IF;

    ALTER TABLE unload_requests
        ALTER COLUMN attempts SET NOT NULL;
END
$$;
-- +goose StatementEnd

DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_retry_queue;
CREATE INDEX CONCURRENTLY idx_unload_requests_retry_queue
    ON unload_requests (status, retry_not_before, created_at);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_retry_queue;

ALTER TABLE unload_requests
    DROP COLUMN IF EXISTS retry_not_before,
    DROP COLUMN IF EXISTS lease_token,
    DROP COLUMN IF EXISTS last_error,
    DROP COLUMN IF EXISTS attempts;
