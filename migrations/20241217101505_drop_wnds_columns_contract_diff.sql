-- +goose Up
-- +goose StatementBegin
ALTER TABLE contract_diffs
DROP COLUMN IF EXISTS contract_sum_wnds_diff_percent,
DROP COLUMN IF EXISTS fakt_sum_wnds_diff_percent;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contract_diffs
ADD COLUMN IF NOT EXISTS contract_sum_wnds_diff_percent NUMERIC,
ADD COLUMN IF NOT EXISTS fakt_sum_wnds_diff_percent NUMERIC;
-- +goose StatementEnd
