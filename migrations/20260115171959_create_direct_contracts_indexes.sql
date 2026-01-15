-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_direct_contracts_customer_supplier_bin
  ON direct_contracts (customer_bin, supplier_bin);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_direct_contracts_root_id_parent_id
  ON direct_contracts (root_id, parent_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_direct_contracts_ref_year_type_id
  ON direct_contracts (ref_contract_year_type_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_direct_contracts_crdate
  ON direct_contracts (crdate);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_direct_contracts_trd_buy_id
  ON direct_contracts (trd_buy_id) WHERE trd_buy_id > 0;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_direct_contracts_trd_buy_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_direct_contracts_crdate;
DROP INDEX CONCURRENTLY IF EXISTS idx_direct_contracts_ref_year_type_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_direct_contracts_root_id_parent_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_direct_contracts_customer_supplier_bin;
