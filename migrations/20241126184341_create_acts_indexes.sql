-- +goose Up
-- +goose NO TRANSACTION
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_acts_contract_id_type_act ON acts (contract_id, type_act);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_acts_contract_id_type_act;
