-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS contract_diffs (
  id SERIAL PRIMARY KEY,
  last_id BIGINT NOT NULL,
  first_id BIGINT NOT NULL,
  customer_bin TEXT NOT NULL,
  supplier_bin TEXT NOT NULL,
  contract_sum_diff_percent NUMERIC DEFAULT 0,
  fakt_sum_diff_percent NUMERIC DEFAULT 0,
  calculated_at TIMESTAMP NOT NULL DEFAULT NOW(),
  is_deleted BOOLEAN DEFAULT false,
  contract_count INT NOT NULL DEFAULT 2,
  region_id INT NOT NULL DEFAULT 0,
  "year" INT NOT NULL DEFAULT 0,
  UNIQUE(last_id, first_id)
);

CREATE UNIQUE INDEX IF NOT EXISTS idx_contract_diffs_unique ON contract_diffs(last_id, first_id);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted ON contract_diffs(is_deleted);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_calculated_at ON contract_diffs(calculated_at);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_last_id ON contract_diffs(last_id);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_first_id ON contract_diffs(first_id);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted_calculated ON contract_diffs(is_deleted, calculated_at DESC);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_inclusive ON contract_diffs(is_deleted, calculated_at)
INCLUDE (id, last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent, customer_bin, supplier_bin, contract_count);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_contract_diffs_unique;
DROP INDEX IF EXISTS idx_contract_diffs_is_deleted;
DROP INDEX IF EXISTS idx_contract_diffs_calculated_at;
DROP INDEX IF EXISTS idx_contract_diffs_last_id;
DROP INDEX IF EXISTS idx_contract_diffs_first_id;
DROP INDEX IF EXISTS idx_contract_diffs_is_deleted_calculated;
DROP INDEX IF EXISTS idx_contract_diffs_inclusive;
DROP TABLE IF EXISTS contract_diffs;
-- +goose StatementEnd
