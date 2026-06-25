-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS public.archival_contract_sync_tasks (
    id BIGSERIAL PRIMARY KEY,
    fin_year INT NOT NULL,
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
    UNIQUE (fin_year)
);

CREATE INDEX IF NOT EXISTS idx_archival_contract_sync_tasks_claim ON public.archival_contract_sync_tasks (status, leased_until, fin_year)
    WHERE status IN ('pending', 'error', 'running');
CREATE INDEX IF NOT EXISTS idx_archival_contract_sync_tasks_fin_year ON public.archival_contract_sync_tasks (fin_year, status);
-- +goose StatementEnd

-- +goose Down
DROP INDEX IF EXISTS idx_archival_contract_sync_tasks_fin_year;
DROP INDEX IF EXISTS idx_archival_contract_sync_tasks_claim;
DROP TABLE IF EXISTS public.archival_contract_sync_tasks;
