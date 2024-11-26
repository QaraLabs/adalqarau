-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS contract_diffs (
  id SERIAL PRIMARY KEY,
  last_id BIGINT,
  first_id BIGINT,
  contract_sum_diff_percent NUMERIC,
  contract_sum_wnds_diff_percent NUMERIC,
  fakt_sum_diff_percent NUMERIC,
  fakt_sum_wnds_diff_percent NUMERIC,
  calculated_at TIMESTAMP DEFAULT NOW(),
  customer_bin TEXT,
  supplier_bin TEXT,
  is_deleted BOOLEAN DEFAULT false,
  UNIQUE(last_id, first_id)
);
CREATE UNIQUE INDEX idx_contract_diffs_unique ON contract_diffs(last_id, first_id);
CREATE INDEX idx_contract_diffs_is_deleted ON contract_diffs(is_deleted);
CREATE INDEX idx_contract_diffs_calculated_at ON contract_diffs(calculated_at);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_contract_diffs_unique;
DROP INDEX IF EXISTS idx_contract_diffs_is_deleted;
DROP INDEX IF EXISTS idx_contract_diffs_calculated_at;
DROP TABLE IF EXISTS contract_diffs;
-- +goose StatementEnd
