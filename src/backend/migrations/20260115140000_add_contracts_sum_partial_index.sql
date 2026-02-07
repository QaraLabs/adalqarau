-- +goose Up
-- +goose NO TRANSACTION

-- Partial index for contracts >= 10M tenge (indicator_sum_threshold).
-- Used by contract_diff, problematic_contracts, dumping_contracts, minimal_dumping_contracts.
-- This index covers contracts where either contract_sum or fakt_sum meets the threshold.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_high_value
ON contracts (id, root_id, fin_year, customer_bin, supplier_bin, region_id)
WHERE contract_sum >= 10000000 OR fakt_sum >= 10000000;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_high_value;
