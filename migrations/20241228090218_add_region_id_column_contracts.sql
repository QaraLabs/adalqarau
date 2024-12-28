-- +goose Up
-- +goose StatementBegin
ALTER TABLE contracts
ADD COLUMN region_id integer default 0;

CREATE INDEX idx_contracts_region_id ON contracts(region_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE contracts
DROP COLUMN region_id;

DROP INDEX idx_contracts_region_id;
-- +goose StatementEnd
