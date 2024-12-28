-- +goose Up
-- +goose StatementBegin
ALTER TABLE contract_diffs
ADD COLUMN region_id integer default 0;

CREATE INDEX idx_contract_diffs_region_id ON contract_diffs(region_id);

ALTER TABLE problematic_contracts
ADD COLUMN region_id integer default 0;

CREATE INDEX idx_problematic_contracts_region_id ON problematic_contracts(region_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contract_diffs
DROP COLUMN region_id;

DROP INDEX idx_contract_diffs_region_id;

ALTER TABLE problematic_contracts
DROP COLUMN region_id;

DROP INDEX idx_problematic_contracts_region_id;
-- +goose StatementEnd
