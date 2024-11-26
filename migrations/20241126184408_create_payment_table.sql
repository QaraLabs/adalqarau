-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS contract_payments (
  id SERIAL PRIMARY KEY,
  contract_id BIGINT REFERENCES contracts(id),
  pay_date TIMESTAMP,
  UNIQUE(contract_id, pay_date)
);
CREATE UNIQUE INDEX idx_contract_payments_unique ON contract_payments(contract_id, pay_date);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_contract_payments_unique;
DROP TABLE IF EXISTS contract_payments;
-- +goose StatementEnd
