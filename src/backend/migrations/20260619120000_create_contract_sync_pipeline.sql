-- +goose Up
-- +goose NO TRANSACTION

CREATE TABLE IF NOT EXISTS contract_sync_runs (
    id BIGSERIAL PRIMARY KEY,
    mode TEXT NOT NULL CHECK (mode IN ('incremental', 'backfill')),
    sync_from TIMESTAMPTZ NOT NULL,
    sync_to TIMESTAMPTZ NOT NULL,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'error')),
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS contract_sync_chunks (
    id BIGSERIAL PRIMARY KEY,
    run_id BIGINT NOT NULL REFERENCES contract_sync_runs(id) ON DELETE CASCADE,
    sync_from TIMESTAMPTZ NOT NULL,
    sync_to TIMESTAMPTZ NOT NULL,
    cursor_after BIGINT NOT NULL DEFAULT 0,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'error')),
    attempts INT NOT NULL DEFAULT 0,
    lease_owner TEXT,
    leased_until TIMESTAMPTZ,
    contracts_synced INT NOT NULL DEFAULT 0,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ,
    UNIQUE (run_id, sync_from, sync_to)
);

CREATE TABLE IF NOT EXISTS tender_participant_sync_queue (
    trd_buy_id BIGINT PRIMARY KEY,
    status TEXT NOT NULL DEFAULT 'pending' CHECK (status IN ('pending', 'running', 'completed', 'error')),
    attempts INT NOT NULL DEFAULT 0,
    lease_owner TEXT,
    leased_until TIMESTAMPTZ,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    completed_at TIMESTAMPTZ
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sync_runs_status
    ON contract_sync_runs (status, created_at);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sync_chunks_claim
    ON contract_sync_chunks (status, leased_until, id)
    WHERE status IN ('pending', 'error', 'running');

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_sync_chunks_run_status
    ON contract_sync_chunks (run_id, status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participant_sync_queue_claim
    ON tender_participant_sync_queue (status, leased_until, trd_buy_id)
    WHERE status IN ('pending', 'error', 'running');

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_last_update_id
    ON contracts (last_update_date, id);

INSERT INTO service_config (key, value, value_type, description) VALUES
    ('contract_sync_pipeline_enabled', 'false', 'bool', 'Enable durable DB-backed contract sync pipeline'),
    ('contract_sync_chunk_days', '1', 'int', 'Date range size in days for contract sync chunks'),
    ('contract_sync_worker_count', '2', 'int', 'Number of contract sync chunks claimed per sync worker loop'),
    ('contract_sync_tender_worker_count', '4', 'int', 'Number of tender participant jobs claimed per sync worker loop')
ON CONFLICT (key) DO NOTHING;

-- +goose Down
-- +goose NO TRANSACTION

DELETE FROM service_config
WHERE key IN (
    'contract_sync_pipeline_enabled',
    'contract_sync_chunk_days',
    'contract_sync_worker_count',
    'contract_sync_tender_worker_count'
);

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_last_update_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_tender_participant_sync_queue_claim;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_sync_chunks_run_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_sync_chunks_claim;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_sync_runs_status;

DROP TABLE IF EXISTS tender_participant_sync_queue;
DROP TABLE IF EXISTS contract_sync_chunks;
DROP TABLE IF EXISTS contract_sync_runs;
