-- +goose Up
-- +goose StatementBegin
ALTER TABLE indicators.contract_fragmentation ADD COLUMN IF NOT EXISTS ref_enstru_name TEXT DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE indicators.contract_fragmentation DROP COLUMN IF EXISTS ref_enstru_name;
-- +goose StatementEnd
