-- +goose Up
ALTER TABLE public.unload_requests
    ADD COLUMN IF NOT EXISTS publication_bucket TEXT,
    ADD COLUMN IF NOT EXISTS publication_key TEXT,
    ADD COLUMN IF NOT EXISTS publication_token TEXT,
    ADD COLUMN IF NOT EXISTS publication_worker_id TEXT,
    ADD COLUMN IF NOT EXISTS publication_lease_token TEXT,
    ADD COLUMN IF NOT EXISTS publication_created_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS publication_cleanup_attempts INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS publication_cleanup_retry_not_before TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS publication_cleanup_locked_by TEXT,
    ADD COLUMN IF NOT EXISTS publication_cleanup_lease_token TEXT,
    ADD COLUMN IF NOT EXISTS publication_cleanup_lease_expires_at TIMESTAMPTZ,
    ADD COLUMN IF NOT EXISTS publication_cleanup_last_error TEXT;

ALTER TABLE public.unload_requests
    DROP CONSTRAINT IF EXISTS unload_requests_publication_state_chk,
    ADD CONSTRAINT unload_requests_publication_state_chk CHECK (
        (publication_bucket IS NULL
            AND publication_key IS NULL
            AND publication_token IS NULL
            AND publication_worker_id IS NULL
            AND publication_lease_token IS NULL
            AND publication_created_at IS NULL)
        OR
        (publication_bucket IS NOT NULL
            AND publication_key IS NOT NULL
            AND publication_token IS NOT NULL
            AND publication_worker_id IS NOT NULL
            AND publication_lease_token IS NOT NULL
            AND publication_created_at IS NOT NULL)
    ) NOT VALID;

ALTER TABLE public.unload_requests
    VALIDATE CONSTRAINT unload_requests_publication_state_chk;

CREATE INDEX IF NOT EXISTS idx_unload_requests_publication_cleanup
    ON public.unload_requests (publication_cleanup_retry_not_before, publication_created_at, id)
    WHERE publication_key IS NOT NULL;

-- +goose Down
DROP INDEX IF EXISTS public.idx_unload_requests_publication_cleanup;
ALTER TABLE public.unload_requests
    DROP CONSTRAINT IF EXISTS unload_requests_publication_state_chk,
    DROP COLUMN IF EXISTS publication_cleanup_last_error,
    DROP COLUMN IF EXISTS publication_cleanup_lease_expires_at,
    DROP COLUMN IF EXISTS publication_cleanup_lease_token,
    DROP COLUMN IF EXISTS publication_cleanup_locked_by,
    DROP COLUMN IF EXISTS publication_cleanup_retry_not_before,
    DROP COLUMN IF EXISTS publication_cleanup_attempts,
    DROP COLUMN IF EXISTS publication_created_at,
    DROP COLUMN IF EXISTS publication_lease_token,
    DROP COLUMN IF EXISTS publication_worker_id,
    DROP COLUMN IF EXISTS publication_token,
    DROP COLUMN IF EXISTS publication_key,
    DROP COLUMN IF EXISTS publication_bucket;
