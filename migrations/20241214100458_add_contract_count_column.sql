-- +goose Up
-- +goose StatementBegin
ALTER TABLE contract_diffs ADD COLUMN contract_count INT NOT NULL DEFAULT 2;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contract_diffs DROP COLUMN contract_count;
-- +goose StatementEnd
