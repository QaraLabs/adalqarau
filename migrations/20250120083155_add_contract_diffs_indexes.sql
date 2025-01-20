-- +goose Up
-- +goose StatementBegin

-- Create index for calculated_at column
CREATE INDEX IF NOT EXISTS idx_contract_diffs_calculated_at
ON public.contract_diffs USING btree (calculated_at);

-- Create index for first_id column
CREATE INDEX IF NOT EXISTS idx_contract_diffs_first_id
ON public.contract_diffs USING btree (first_id);

-- Create inclusive index for is_deleted and calculated_at columns
CREATE INDEX IF NOT EXISTS idx_contract_diffs_inclusive
ON public.contract_diffs USING btree (is_deleted, calculated_at)
INCLUDE (id, last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent, customer_bin, supplier_bin, contract_count);

-- Create index for is_deleted column
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted
ON public.contract_diffs USING btree (is_deleted);

-- Create index for is_deleted and calculated_at columns with descending order
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted_calculated
ON public.contract_diffs USING btree (is_deleted, calculated_at DESC);

-- Create index for last_id column
CREATE INDEX IF NOT EXISTS idx_contract_diffs_last_id
ON public.contract_diffs USING btree (last_id);

-- Create unique index for last_id and first_id columns
CREATE UNIQUE INDEX IF NOT EXISTS idx_contract_diffs_unique
ON public.contract_diffs USING btree (last_id, first_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop index for calculated_at column
DROP INDEX IF EXISTS idx_contract_diffs_calculated_at;

-- Drop index for first_id column
DROP INDEX IF EXISTS idx_contract_diffs_first_id;

-- Drop inclusive index for is_deleted and calculated_at columns
DROP INDEX IF EXISTS idx_contract_diffs_inclusive;

-- Drop index for is_deleted column
DROP INDEX IF EXISTS idx_contract_diffs_is_deleted;

-- Drop index for is_deleted and calculated_at columns with descending order
DROP INDEX IF EXISTS idx_contract_diffs_is_deleted_calculated;

-- Drop index for last_id column
DROP INDEX IF EXISTS idx_contract_diffs_last_id;

-- Drop unique index for last_id and first_id columns
DROP INDEX IF EXISTS idx_contract_diffs_unique;

-- +goose StatementEnd
