-- +goose Up
-- +goose NO TRANSACTION

-- CRITICAL: contract_plans has no index on contract_id
-- This causes full table scans (30.5M rows) on every query with:
-- - JOIN ... ON contract_id
-- - GROUP BY contract_id
-- - WHERE contract_id = ?
-- Current stats: 47.5 BILLION rows read via sequential scan

-- Main index for JOINs and GROUP BY (most critical)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_contract_id
ON contract_plans(contract_id);

-- Covering index for super_dumping, minimal_dumping queries
-- These filter WHERE amount > 0 and GROUP BY contract_id
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_contract_amount
ON contract_plans(contract_id, amount) WHERE amount > 0;

-- Index for anomalous_prices queries that join on ref_enstru_code
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_plans_enstru_code
ON contract_plans(ref_enstru_code) WHERE ref_enstru_code IS NOT NULL;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_contract_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_contract_amount;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_plans_enstru_code;
