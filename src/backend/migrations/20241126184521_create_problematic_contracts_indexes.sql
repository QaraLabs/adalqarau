-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status ON problematic_contracts (status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_customer_supplier_bin ON problematic_contracts (customer_bin, supplier_bin, status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_inclusive ON problematic_contracts (status) INCLUDE (
  contract_number_sys,
  crdate,
  pay_date,
  pay_sum,
  customer_bin,
  supplier_bin
);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_customer_supplier_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_inclusive;
