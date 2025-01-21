-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS problematic_contracts (
  id BIGINT PRIMARY KEY,
  contract_number_sys TEXT UNIQUE,
  crdate TIMESTAMP,
  pay_date TIMESTAMP,
  act_types TEXT[],
  is_deleted BOOLEAN DEFAULT false,
  pay_sum NUMERIC DEFAULT 0,
  customer_bin TEXT NOT NULL DEFAULT '',
  supplier_bin TEXT NOT NULL DEFAULT '',
  "year" INT NOT NULL DEFAULT 0,
  region_id INT NOT NULL DEFAULT 0
);

CREATE INDEX IF NOT EXISTS idx_problematic_contracts_is_deleted ON problematic_contracts(is_deleted);
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_customer_supplier_bin ON problematic_contracts(customer_bin, supplier_bin, is_deleted);
CREATE INDEX IF NOT EXISTS idx_problematic_contracts_inclusive ON problematic_contracts(is_deleted)
INCLUDE (contract_number_sys, crdate, pay_date, pay_sum, customer_bin, supplier_bin);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_problematic_contracts_is_deleted;
DROP INDEX IF EXISTS idx_problematic_contracts_customer_supplier_bin;
DROP INDEX IF EXISTS idx_problematic_contracts_inclusive;
DROP TABLE IF EXISTS problematic_contracts;
-- +goose StatementEnd
