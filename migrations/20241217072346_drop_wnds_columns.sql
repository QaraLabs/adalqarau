-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts
DROP COLUMN contract_sum_wnds
DROP COLUMN fakt_sum_wnds;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts
ADD COLUMN contract_sum_wnds NUMERIC,
ADD COLUMN fakt_sum_wnds NUMERIC;
-- +goose StatementEnd
