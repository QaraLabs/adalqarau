-- +goose Up
-- +goose NO TRANSACTION
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_unique ON contract_diffs (last_id, first_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_calculated_at ON contract_diffs (calculated_at);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_last_id ON contract_diffs (last_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_first_id ON contract_diffs (first_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_calculated ON contract_diffs (status, calculated_at DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_inclusive ON contract_diffs (status, calculated_at) INCLUDE (
  id,
  last_id,
  first_id,
  contract_sum_diff_percent,
  fakt_sum_diff_percent,
  customer_bin,
  supplier_bin,
  contract_count
);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_unique;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_calculated_at;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_last_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_first_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_calculated;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_inclusive;
