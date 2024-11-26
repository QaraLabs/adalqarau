-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS problematic_contracts (
  id BIGINT PRIMARY KEY,
  contract_number_sys TEXT,
  crdate TIMESTAMP,
  pay_date TIMESTAMP,
  act_types TEXT[],
  is_deleted BOOLEAN DEFAULT false
);
CREATE INDEX idx_problematic_contracts_is_deleted ON problematic_contracts(is_deleted);
CREATE INDEX idx_problematic_contracts_supplier_bin ON problematic_contracts(id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_problematic_contracts_is_deleted;
DROP INDEX IF EXISTS idx_problematic_contracts_supplier_bin;
DROP TABLE IF EXISTS problematic_contracts;
-- +goose StatementEnd
