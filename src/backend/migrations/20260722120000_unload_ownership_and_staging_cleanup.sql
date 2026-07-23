-- +goose Up
ALTER TABLE public.unload_requests
    ADD COLUMN IF NOT EXISTS owner_user_id INTEGER,
    ADD COLUMN IF NOT EXISTS staging_bucket TEXT,
    ADD COLUMN IF NOT EXISTS staging_key TEXT,
    ADD COLUMN IF NOT EXISTS staging_worker_id TEXT,
    ADD COLUMN IF NOT EXISTS staging_lease_token TEXT,
    ADD COLUMN IF NOT EXISTS staging_created_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS staging_cleanup_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS staging_cleanup_retry_not_before TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS staging_cleanup_locked_by TEXT,
    ADD COLUMN IF NOT EXISTS staging_cleanup_lease_token TEXT,
    ADD COLUMN IF NOT EXISTS staging_cleanup_lease_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS staging_cleanup_last_error TEXT;

ALTER TABLE public.unload_requests
    DROP CONSTRAINT IF EXISTS unload_requests_staging_state_chk,
    ADD CONSTRAINT unload_requests_staging_state_chk CHECK (
        (staging_bucket IS NULL
            AND staging_key IS NULL
            AND staging_worker_id IS NULL
            AND staging_lease_token IS NULL
            AND staging_created_at IS NULL)
        OR
        (staging_bucket IS NOT NULL
            AND staging_key IS NOT NULL
            AND staging_worker_id IS NOT NULL
            AND staging_lease_token IS NOT NULL
            AND staging_created_at IS NOT NULL)
    ) NOT VALID;

ALTER TABLE public.unload_requests
    VALIDATE CONSTRAINT unload_requests_staging_state_chk;

CREATE INDEX IF NOT EXISTS idx_unload_requests_owner_user_id
    ON public.unload_requests (owner_user_id, id DESC)
    WHERE owner_user_id IS NOT NULL;

CREATE INDEX IF NOT EXISTS idx_unload_requests_staging_cleanup
    ON public.unload_requests (staging_cleanup_retry_not_before, staging_created_at, id)
    WHERE staging_key IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS public.idx_unload_requests_staging_cleanup;
DROP INDEX IF EXISTS public.idx_unload_requests_owner_user_id;
ALTER TABLE public.unload_requests
    DROP CONSTRAINT IF EXISTS unload_requests_staging_state_chk,
    DROP COLUMN IF EXISTS staging_cleanup_last_error,
    DROP COLUMN IF EXISTS staging_cleanup_lease_expires_at,
    DROP COLUMN IF EXISTS staging_cleanup_lease_token,
    DROP COLUMN IF EXISTS staging_cleanup_locked_by,
    DROP COLUMN IF EXISTS staging_cleanup_retry_not_before,
    DROP COLUMN IF EXISTS staging_cleanup_attempts,
    DROP COLUMN IF EXISTS staging_created_at,
    DROP COLUMN IF EXISTS staging_lease_token,
    DROP COLUMN IF EXISTS staging_worker_id,
    DROP COLUMN IF EXISTS staging_key,
    DROP COLUMN IF EXISTS staging_bucket,
    DROP COLUMN IF EXISTS owner_user_id;
