-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS problematic_contracts (
  id BIGINT PRIMARY KEY,
  contract_number_sys TEXT UNIQUE,
  crdate TIMESTAMP,
  pay_date TIMESTAMP,
  act_types TEXT[],
  status INTEGER NOT NULL DEFAULT 1,
  pay_sum NUMERIC DEFAULT 0,
  customer_bin TEXT NOT NULL DEFAULT '',
  supplier_bin TEXT NOT NULL DEFAULT '',
  "year" INT NOT NULL DEFAULT 0,
  region_id INT NOT NULL DEFAULT 0,
  fakt_trade_name TEXT NOT NULL DEFAULT '',
  reason TEXT
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status ON problematic_contracts(status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_customer_supplier_bin ON problematic_contracts(customer_bin, supplier_bin, status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_inclusive ON problematic_contracts(status)
INCLUDE (contract_number_sys, crdate, pay_date, pay_sum, customer_bin, supplier_bin);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_customer_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_inclusive;
--
-- DROP TABLE IF EXISTS problematic_contracts;
--
-- +goose StatementEnd
