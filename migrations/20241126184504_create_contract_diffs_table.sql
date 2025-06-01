-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS contract_diffs (
    id SERIAL PRIMARY KEY,
    last_id BIGINT NOT NULL,
    first_id BIGINT NOT NULL,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    contract_sum_diff_percent NUMERIC DEFAULT 0,
    fakt_sum_diff_percent NUMERIC DEFAULT 0,
    calculated_at TIMESTAMP NOT NULL DEFAULT NOW (),
    is_deleted BOOLEAN DEFAULT false,
    contract_count INT NOT NULL DEFAULT 2,
    status INTEGER NOT NULL DEFAULT 1,
    UNIQUE (last_id, first_id)
  );

-- +goose Down
DROP TABLE IF EXISTS contract_diffs;

--
-- DROP TABLE IF EXISTS contract_diffs;
--
