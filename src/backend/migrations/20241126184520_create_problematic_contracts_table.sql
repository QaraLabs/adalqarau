-- +goose Up
-- +goose NO TRANSACTION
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

-- +goose Down
DROP TABLE IF EXISTS problematic_contracts;
