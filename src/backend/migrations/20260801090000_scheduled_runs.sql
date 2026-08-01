-- +goose Up
CREATE TABLE scheduled_runs (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_name TEXT NOT NULL,
    scheduled_at TIMESTAMPTZ NOT NULL,
    available_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    status TEXT NOT NULL DEFAULT 'pending',
    attempts INTEGER NOT NULL DEFAULT 0,
    max_attempts INTEGER NOT NULL DEFAULT 3,
    lease_owner TEXT,
    lease_expires_at TIMESTAMPTZ,
    heartbeat_at TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    started_at TIMESTAMPTZ,
    finished_at TIMESTAMPTZ,
    CONSTRAINT scheduled_runs_job_occurrence_key UNIQUE (job_name, scheduled_at),
    CONSTRAINT scheduled_runs_status_check
        CHECK (status IN ('pending', 'running', 'completed', 'failed')),
    CONSTRAINT scheduled_runs_attempts_check
        CHECK (attempts >= 0 AND max_attempts > 0 AND attempts <= max_attempts)
);

CREATE INDEX scheduled_runs_claim_idx
    ON scheduled_runs (available_at, scheduled_at, id)
    WHERE status = 'pending';

CREATE INDEX scheduled_runs_expired_lease_idx
    ON scheduled_runs (lease_expires_at, id)
    WHERE status = 'running';

CREATE TABLE operational_process_heartbeats (
    process_name TEXT PRIMARY KEY,
    instance_id TEXT NOT NULL,
    heartbeat_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose Down
-- Intentionally irreversible: scheduled run history is operational audit data.
SELECT 1;
