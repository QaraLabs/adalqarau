-- +goose Up
-- +goose NO TRANSACTION
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS trd_buy_id BIGINT DEFAULT 0;
ALTER TABLE contracts ADD COLUMN IF NOT EXISTS trd_buy_number_anno TEXT DEFAULT '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_trd_buy_id ON contracts (trd_buy_id) WHERE trd_buy_id > 0;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_trd_buy_id;
ALTER TABLE contracts DROP COLUMN IF EXISTS trd_buy_number_anno;
ALTER TABLE contracts DROP COLUMN IF EXISTS trd_buy_id;
