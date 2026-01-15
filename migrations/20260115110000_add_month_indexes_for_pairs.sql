-- +goose Up
-- +goose StatementBegin

-- Optimized index for customer_supplier_pairs processing query with month grouping.
-- This index covers all columns needed for the base_contracts CTE:
-- - WHERE: id = root_id, parent_id = 0, is_active = true, ref_contract_year_type_id = 1,
--          ref_contract_type_id = 1, customer_bin IS NOT NULL, supplier_bin IS NOT NULL, fin_year >= 2016
-- - SELECT: customer_bin, supplier_bin, region_id, fin_year, crdate (for month extraction)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_pairs_month_optimized
ON contracts (fin_year, customer_bin, supplier_bin, region_id, crdate)
WHERE id = root_id
  AND parent_id = 0
  AND is_active = true
  AND ref_contract_year_type_id = 1
  AND ref_contract_type_id = 1
  AND customer_bin IS NOT NULL
  AND supplier_bin IS NOT NULL;

-- Index for customer_supplier_pairs table lookups by year and month
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_year_month
ON customer_supplier_pairs (customer_bin, supplier_bin, year, month);

-- Index for hidden status updates
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_hidden_lookup
ON customer_supplier_pairs (customer_bin, supplier_bin, year, month, hidden)
WHERE hidden = false;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_pairs_month_optimized;
DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_year_month;
DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_hidden_lookup;
-- +goose StatementEnd
