-- +goose Up
-- +goose NO TRANSACTION
DROP TABLE IF EXISTS indicators.contract_fragmentation_contracts;

ALTER TABLE indicators.contract_fragmentation
    ADD COLUMN IF NOT EXISTS contracts JSONB NOT NULL DEFAULT '[]'::jsonb;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_fragmentation_contracts_json
    ON indicators.contract_fragmentation USING GIN (contracts);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_fragmentation_contracts_json;
ALTER TABLE indicators.contract_fragmentation
    DROP COLUMN IF EXISTS contracts;
