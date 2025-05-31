-- +goose Up
-- +goose StatementBegin
CREATE TABLE
  IF NOT EXISTS contract_payments (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts (id),
    pay_date TIMESTAMP NOT NULL,
    pay_sum NUMERIC NOT NULL DEFAULT 0,
    UNIQUE (contract_id, pay_date)
  );

CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_payments_contract_id_pay_date ON contract_payments (contract_id, pay_date);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_payments_contract_id_pay_date;

--
-- DROP TABLE IF EXISTS contract_payments;
--
-- +goose StatementEnd
