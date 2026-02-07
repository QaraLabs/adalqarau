-- +goose Up
-- +goose NO TRANSACTION

-- Optimized index for customer_supplier_pairs processing query with month grouping.
-- This covering index includes crdate for EXTRACT(MONTH) operation.
-- Matches the base_contracts CTE WHERE clause exactly.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_pairs_month_optimized
ON contracts (fin_year, customer_bin, supplier_bin, region_id, crdate)
WHERE id = root_id
  AND parent_id = 0
  AND ref_contract_year_type_id = 1
  AND ref_contract_type_id = 1
  AND customer_bin IS NOT NULL
  AND supplier_bin IS NOT NULL;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_pairs_month_optimized;
