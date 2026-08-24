-- +goose Up
CREATE TABLE cron_jobs (
    job_name TEXT PRIMARY KEY,
    schedule TEXT,
    enabled BOOLEAN NOT NULL,
    max_attempts INTEGER NOT NULL,
    next_run_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT cron_jobs_schedule_check
        CHECK ((enabled AND schedule IS NOT NULL AND next_run_at IS NOT NULL)
            OR (NOT enabled AND next_run_at IS NULL)),
    CONSTRAINT cron_jobs_max_attempts_check CHECK (max_attempts > 0)
);

UPDATE scheduled_runs
SET status = 'failed',
    attempts = max_attempts,
    lease_owner = NULL,
    lease_expires_at = NULL,
    heartbeat_at = NOW(),
    last_error = 'superseded by cron_jobs scheduler migration',
    finished_at = NOW()
WHERE status IN ('pending', 'running');

-- +goose Down
-- Intentionally irreversible: cron execution history must be preserved.
SELECT 1;
