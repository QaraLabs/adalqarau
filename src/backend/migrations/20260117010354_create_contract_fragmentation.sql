-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE IF NOT EXISTS indicators.contract_fragmentation (
    id SERIAL PRIMARY KEY,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    ref_enstru_code TEXT NOT NULL,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    region_id INTEGER NOT NULL,
    year INTEGER NOT NULL,
    month_start INTEGER NOT NULL,
    month_end INTEGER NOT NULL,
    total_sum NUMERIC NOT NULL,
    avg_month_sum NUMERIC NOT NULL,
    months_count INTEGER NOT NULL,
    contract_count INTEGER NOT NULL,
    month_sums JSONB NOT NULL DEFAULT '{}'::jsonb,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    assigned_to TEXT,
    assigned_at TIMESTAMP,
    calculated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW(),
    UNIQUE (customer_bin, supplier_bin, ref_enstru_code, region_id, year, month_start, month_end, fakt_trade_name)
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_customer_bin
    ON indicators.contract_fragmentation(customer_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_supplier_bin
    ON indicators.contract_fragmentation(supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_enstru_code
    ON indicators.contract_fragmentation(ref_enstru_code);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_region_year
    ON indicators.contract_fragmentation(region_id, year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_fakt_trade_name
    ON indicators.contract_fragmentation(fakt_trade_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_status
    ON indicators.contract_fragmentation(status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_assigned_to
    ON indicators.contract_fragmentation(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_status_region
    ON indicators.contract_fragmentation(status, region_id);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_assigned_to;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_fakt_trade_name;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_region_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_enstru_code;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_customer_bin;
DROP TABLE IF EXISTS indicators.contract_fragmentation;
