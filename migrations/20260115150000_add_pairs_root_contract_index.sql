-- +goose Up
-- +goose StatementBegin

-- This index optimizes the customer_supplier_pairs query by including
-- the exact WHERE condition used: id = root_id (not just root_id IS NOT NULL)
-- The existing idx_contracts_bin_grouping uses root_id IS NOT NULL which doesn't help
-- when the query filters by id = root_id

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_pairs_root
ON contracts (customer_bin, supplier_bin, fin_year, region_id)
WHERE id = root_id
  AND parent_id = 0
  AND ref_contract_year_type_id = 1
  AND ref_contract_type_id = 1
  AND customer_bin IS NOT NULL
  AND supplier_bin IS NOT NULL
  AND fin_year >= 2016;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_pairs_root;
-- +goose StatementEnd
