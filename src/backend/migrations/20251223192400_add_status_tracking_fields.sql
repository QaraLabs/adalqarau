-- +goose Up
-- +goose NO TRANSACTION
-- Add fields to track who is working on each indicator record
-- assigned_to: login of user who took this record in progress
-- assigned_at: when they took it in progress

-- contract_diffs table
ALTER TABLE contract_diffs
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_assigned_to
    ON contract_diffs(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_region
    ON contract_diffs(status, region_id);

-- dumping_contracts table
ALTER TABLE dumping_contracts
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_assigned_to
    ON dumping_contracts(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_region
    ON dumping_contracts(status, region_id);

-- minimal_dumping_contracts table
ALTER TABLE minimal_dumping_contracts
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_assigned_to
    ON minimal_dumping_contracts(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_status_region
    ON minimal_dumping_contracts(status, region_id);

-- problematic_contracts table
ALTER TABLE problematic_contracts
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_assigned_to
    ON problematic_contracts(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status_region
    ON problematic_contracts(status, region_id);

-- customer_supplier_pairs table
ALTER TABLE customer_supplier_pairs
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_assigned_to
    ON customer_supplier_pairs(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_status_region
    ON customer_supplier_pairs(status, region_id);

-- frequent_cobidders table
ALTER TABLE frequent_cobidders
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_assigned_to
    ON frequent_cobidders(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_status_region
    ON frequent_cobidders(status, region_id);

-- anomalous_prices table
ALTER TABLE anomalous_prices
    ADD COLUMN IF NOT EXISTS assigned_to TEXT,
    ADD COLUMN IF NOT EXISTS assigned_at TIMESTAMP;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_assigned_to
    ON anomalous_prices(assigned_to) WHERE assigned_to IS NOT NULL;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_status_region
    ON anomalous_prices(status, region_id);

-- Add composite index on indicator_events for efficient activity queries
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_indicator_events_login_created
    ON indicator_events(login, created_at DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_indicator_events_status_created
    ON indicator_events(status, created_at DESC);

-- +goose Down
-- +goose NO TRANSACTION
-- Remove indexes first
DROP INDEX CONCURRENTLY IF EXISTS idx_indicator_events_status_created;
DROP INDEX CONCURRENTLY IF EXISTS idx_indicator_events_login_created;

DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_assigned_to;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_region;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_assigned_to;

-- Remove columns
ALTER TABLE anomalous_prices DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE frequent_cobidders DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE customer_supplier_pairs DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE problematic_contracts DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE minimal_dumping_contracts DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE dumping_contracts DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
ALTER TABLE contract_diffs DROP COLUMN IF EXISTS assigned_to, DROP COLUMN IF EXISTS assigned_at;
