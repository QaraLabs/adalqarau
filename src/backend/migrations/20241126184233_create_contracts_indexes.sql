-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_customer_supplier_bin ON contracts (customer_bin, supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_id_parent_id ON contracts (root_id, parent_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_ref_year_type_id ON contracts (ref_contract_year_type_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_crdate ON contracts (crdate);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_customer_supplier_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_id_parent_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_ref_year_type_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_crdate;
