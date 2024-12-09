-- +goose Up
-- +goose StatementBegin
ALTER TABLE problematic_contracts ADD CONSTRAINT unique_contract_number_sys UNIQUE (contract_number_sys);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE problematic_contracts DROP CONSTRAINT unique_contract_number_sys;
-- +goose StatementEnd
