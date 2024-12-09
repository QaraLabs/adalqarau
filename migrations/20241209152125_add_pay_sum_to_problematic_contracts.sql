-- +goose Up
-- +goose StatementBegin
ALTER TABLE problematic_contracts ADD COLUMN pay_sum NUMERIC DEFAULT 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
