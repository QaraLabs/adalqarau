-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts ADD COLUMN customer_legal_address TEXT DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts DROP COLUMN customer_legal_address;
-- +goose StatementEnd
