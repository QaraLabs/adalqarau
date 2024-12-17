-- +goose Up
-- +goose StatementBegin
ALTER TABLE problematic_contracts
ADD COLUMN IF NOT EXISTS customer_bin TEXT NOT NULL DEFAULT '',
ADD COLUMN IF NOT EXISTS supplier_bin TEXT NOT NULL DEFAULT '';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE problematic_contracts
DROP COLUMN IF EXISTS customer_bin,
DROP COLUMN IF EXISTS supplier_bin;
-- +goose StatementEnd
