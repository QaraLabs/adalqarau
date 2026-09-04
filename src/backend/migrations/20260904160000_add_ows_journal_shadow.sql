-- +goose Up
CREATE TABLE IF NOT EXISTS public.ows_journal_shadow_daily (
    observed_date DATE PRIMARY KEY,
    fetched_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    pages INTEGER NOT NULL CHECK (pages > 0),
    events BIGINT NOT NULL CHECK (events >= 0),
    contract_events BIGINT NOT NULL CHECK (contract_events >= 0),
    invalid_contract_events BIGINT NOT NULL CHECK (invalid_contract_events >= 0),
    updated_contracts BIGINT NOT NULL CHECK (updated_contracts >= 0),
    deleted_contracts BIGINT NOT NULL CHECK (deleted_contracts >= 0),
    current_contracts BIGINT NOT NULL CHECK (current_contracts >= 0),
    stale_contracts BIGINT NOT NULL CHECK (stale_contracts >= 0),
    missing_contracts BIGINT NOT NULL CHECK (missing_contracts >= 0),
    unreconciled_deletions BIGINT NOT NULL CHECK (unreconciled_deletions >= 0),
    network_retries INTEGER NOT NULL CHECK (network_retries >= 0),
    timeout_retries INTEGER NOT NULL CHECK (timeout_retries >= 0),
    rate_limit_retries INTEGER NOT NULL CHECK (rate_limit_retries >= 0),
    server_retries INTEGER NOT NULL CHECK (server_retries >= 0),
    decode_retries INTEGER NOT NULL CHECK (decode_retries >= 0)
);

COMMENT ON TABLE public.ows_journal_shadow_daily IS
    'Daily metadata-only comparison of OWS journal contract changes with lastUpdateDate ingestion; never drives ingestion.';

-- +goose Down
-- The migration is forward-only. Restore from backup or repair forward.
SELECT 1;
