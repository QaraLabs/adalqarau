-- +goose Up
-- River owns the tables in this schema; its migrator runs after Goose.
CREATE SCHEMA IF NOT EXISTS river;

-- One row per nightly analysis pipeline. Its steps are scheduled_runs rows.
CREATE TABLE analysis_runs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    scheduled_at TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'running',
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    finished_at TIMESTAMPTZ,
    CONSTRAINT analysis_runs_scheduled_at_key UNIQUE (scheduled_at),
    CONSTRAINT analysis_runs_status_check
        CHECK (status IN ('running', 'completed', 'partial'))
);

-- Bumped before every ingestion write so analysis can tell whether its inputs
-- could have changed since the last successful step.
CREATE TABLE ingestion_generation (
    singleton BOOLEAN PRIMARY KEY DEFAULT TRUE,
    generation BIGINT NOT NULL DEFAULT 0,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT ingestion_generation_singleton_check CHECK (singleton)
);

INSERT INTO ingestion_generation (singleton) VALUES (TRUE);

-- scheduled_runs stays the durable record of every job occurrence. River
-- executes the work; river_job_id binds a run to the job currently working it.
ALTER TABLE scheduled_runs
    ADD COLUMN river_job_id BIGINT,
    ADD COLUMN analysis_run_id BIGINT REFERENCES analysis_runs (id),
    ADD COLUMN depends_on TEXT[] NOT NULL DEFAULT '{}',
    ADD COLUMN input_fingerprint TEXT;

ALTER TABLE scheduled_runs DROP CONSTRAINT scheduled_runs_status_check;
ALTER TABLE scheduled_runs ADD CONSTRAINT scheduled_runs_status_check
    CHECK (status IN ('pending', 'running', 'completed', 'failed', 'skipped'));

-- No worker runs during a migration, so every running row is an orphan of the
-- lease-based executor. Hand them back for dispatch without spending an attempt.
UPDATE scheduled_runs
SET status = 'pending',
    attempts = GREATEST(attempts - 1, 0),
    lease_owner = NULL,
    lease_expires_at = NULL,
    available_at = NOW()
WHERE status = 'running';

-- A job runs one occurrence at a time. The index replaces the session advisory
-- lock, which pinned a connection for the whole run.
CREATE UNIQUE INDEX scheduled_runs_one_running_per_job_key
    ON scheduled_runs (job_name)
    WHERE status = 'running';

-- The lease-based claim loop is gone; River fetches work.
DROP INDEX scheduled_runs_claim_idx;
DROP INDEX scheduled_runs_expired_lease_idx;

CREATE INDEX scheduled_runs_dispatch_idx
    ON scheduled_runs (available_at, id)
    WHERE status = 'pending' AND river_job_id IS NULL;

CREATE INDEX scheduled_runs_running_idx
    ON scheduled_runs (heartbeat_at)
    WHERE status = 'running';

CREATE UNIQUE INDEX scheduled_runs_river_job_key
    ON scheduled_runs (river_job_id)
    WHERE river_job_id IS NOT NULL;

CREATE INDEX scheduled_runs_analysis_run_idx
    ON scheduled_runs (analysis_run_id)
    WHERE analysis_run_id IS NOT NULL;

-- The scheduler and sync worker are one job engine now.
DELETE FROM operational_process_heartbeats
WHERE process_name IN ('cron_scheduler', 'sync_worker');

-- OWS removed TrdApp.isDeleted while the query still asked for it, which
-- failed every tender participant job until it exhausted its attempts. The
-- query no longer asks for the field, so those jobs can run again.
UPDATE tender_participant_sync_queue
SET status = 'pending',
    attempts = 0,
    lease_owner = NULL,
    leased_until = NULL,
    last_error = NULL,
    updated_at = NOW()
WHERE status = 'error'
    AND last_error LIKE '%Cannot query field "isDeleted" on type "TrdApp"%';

-- +goose Down
-- Intentionally irreversible: run history and River state must be preserved.
SELECT 1;
