-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts DROP COLUMN IF EXISTS plan_sum;
TRUNCATE TABLE dumping_contracts;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts ADD COLUMN plan_sum NUMERIC;
-- +goose StatementEnd
