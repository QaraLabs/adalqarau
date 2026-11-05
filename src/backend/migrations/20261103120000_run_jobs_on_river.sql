-- +goose Up
-- River now records every job: when it is due, its attempts, its errors, and
-- its result. The tables that kept the same for the job engine and for the
-- contract sync go; what is left is the progress that belongs to the domain.

-- The archival backfill keeps how far each financial year reached. Leases,
-- attempts, and errors are River's.
CREATE TABLE archival_contract_sync_progress (
    fin_year INTEGER PRIMARY KEY,
    cursor_after BIGINT NOT NULL DEFAULT 0,
    contracts_synced BIGINT NOT NULL DEFAULT 0,
    completed_at TIMESTAMPTZ,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

INSERT INTO archival_contract_sync_progress (
    fin_year, cursor_after, contracts_synced, completed_at, updated_at
)
SELECT fin_year,
    cursor_after,
    contracts_synced,
    CASE WHEN status = 'completed' THEN COALESCE(completed_at, updated_at) END,
    updated_at
FROM archival_contract_sync_tasks;

-- +goose StatementBegin
DO $$
BEGIN
    -- River's migrator runs after Goose, so on a fresh database its tables do
    -- not exist yet and there is nothing to carry over.
    IF to_regclass('river.river_job') IS NULL THEN
        RETURN;
    END IF;

    -- Jobs of the removed dispatcher and drains have no worker any more.
    DELETE FROM river.river_job WHERE kind IN ('scheduled_run', 'drain');

    -- Tenders still waiting for their participants become River jobs. Raw
    -- inserts carry no unique key; a later observation of the same tender
    -- may fetch it once more, which is harmless.
    INSERT INTO river.river_job (args, kind, max_attempts, queue)
    SELECT jsonb_build_object('trd_buy_id', trd_buy_id)
            || CASE
                WHEN source_updated_at IS NULL THEN '{}'::jsonb
                ELSE jsonb_build_object('source_updated_at', source_updated_at)
            END,
        'sync_tender_participants',
        3,
        'sync_tenders'
    FROM tender_participant_sync_queue
    WHERE status IN ('pending', 'running')
        OR (status = 'error' AND attempts < 3);

    -- A paused contract sync stays paused: pausing is now a River queue
    -- pause. River keeps paused_at when a client registers the queue. The
    -- setting was read with strconv.ParseBool and defaulted to disabled, so
    -- only a true value leaves it running.
    IF NOT EXISTS (
        SELECT 1 FROM service_config
        WHERE key = 'contract_sync_pipeline_enabled'
            AND value IN ('1', 't', 'T', 'TRUE', 'true', 'True')
    ) THEN
        INSERT INTO river.river_queue (name, paused_at, updated_at)
        VALUES ('sync', NOW(), NOW()), ('sync_tenders', NOW(), NOW())
        ON CONFLICT (name) DO UPDATE SET paused_at = NOW();
    END IF;
END
$$;
-- +goose StatementEnd

DELETE FROM service_config
WHERE key IN (
    'contract_sync_pipeline_enabled',
    'contract_sync_worker_count',
    'contract_sync_tender_worker_count'
);

DROP TABLE archival_contract_sync_tasks;
DROP TABLE contract_sync_chunks;
DROP TABLE contract_sync_runs;
DROP TABLE tender_participant_sync_queue;
DROP TABLE scheduled_runs;
DROP TABLE analysis_runs;
DROP TABLE cron_jobs;

-- +goose Down
-- Intentionally irreversible: the dropped tables held job state River now owns.
SELECT 1;
