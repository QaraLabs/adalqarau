-- +goose Up
-- +goose StatementBegin

ALTER TABLE contract_diffs
ADD COLUMN "year" INT NOT NULL DEFAULT 0;

ALTER TABLE customer_supplier_pairs
ADD COLUMN "year" INT NOT NULL DEFAULT 0;

ALTER TABLE problematic_contracts
ADD COLUMN "year" INT NOT NULL DEFAULT 0;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

ALTER TABLE problematic_contracts
DROP COLUMN "year";

ALTER TABLE customer_supplier_pairs
DROP COLUMN "year";

ALTER TABLE contract_diffs
DROP COLUMN "year";

-- +goose StatementEnd
