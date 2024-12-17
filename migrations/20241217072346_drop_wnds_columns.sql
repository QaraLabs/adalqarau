-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts
DROP COLUMN IF EXISTS contract_sum_wnds,
DROP COLUMN IF EXISTS fakt_sum_wnds;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts
ADD COLUMN IF NOT EXISTS contract_sum_wnds NUMERIC,
ADD COLUMN IF NOT EXISTS fakt_sum_wnds NUMERIC;
-- +goose StatementEnd
