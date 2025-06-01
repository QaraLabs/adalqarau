-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS contract_payments (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL REFERENCES contracts (id),
    pay_date TIMESTAMP NOT NULL,
    pay_sum NUMERIC NOT NULL DEFAULT 0,
    UNIQUE (contract_id, pay_date)
  );

-- +goose Down
DROP TABLE IF EXISTS contract_payments;
