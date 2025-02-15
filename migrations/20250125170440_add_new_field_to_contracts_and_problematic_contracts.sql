-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts ADD COLUMN fakt_trade_name TEXT NOT NULL DEFAULT '';
ALTER TABLE problematic_contracts ADD COLUMN fakt_trade_name TEXT NOT NULL DEFAULT '';
ALTER TABLE contract_diffs ADD COLUMN fakt_trade_name TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts DROP COLUMN fakt_trade_name;
ALTER TABLE problematic_contracts DROP COLUMN fakt_trade_name;
ALTER TABLE contract_diffs DROP COLUMN fakt_trade_name;
-- +goose StatementEnd
