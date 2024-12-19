-- +goose Up
-- +goose StatementBegin
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted_calculated
ON public.contract_diffs (is_deleted, calculated_at DESC);

CREATE INDEX IF NOT EXISTS idx_contract_diffs_last_id
ON public.contract_diffs (last_id);

CREATE INDEX IF NOT EXISTS idx_contract_diffs_first_id
ON public.contract_diffs (first_id);

CREATE INDEX IF NOT EXISTS idx_contract_diffs_inclusive
ON public.contract_diffs (is_deleted, calculated_at)
INCLUDE (id, last_id, first_id, contract_sum_diff_percent, fakt_sum_diff_percent, customer_bin, supplier_bin, contract_count);

CREATE INDEX IF NOT EXISTS idx_contracts_id
ON public.contracts (id);

-- +goose StatementEnd


-- +goose Down
-- +goose StatementBegin

DROP INDEX IF EXISTS idx_contract_diffs_is_deleted_calculated;
DROP INDEX IF EXISTS idx_contract_diffs_last_id;
DROP INDEX IF EXISTS idx_contract_diffs_first_id;
DROP INDEX IF EXISTS idx_contract_diffs_inclusive;
DROP INDEX IF EXISTS idx_contracts_id;

-- +goose StatementEnd
