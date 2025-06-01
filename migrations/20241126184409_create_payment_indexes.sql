-- +goose Up
-- +goose NO TRANSACTION
CREATE UNIQUE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_payments_contract_id_pay_date ON contract_payments (contract_id, pay_date);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_payments_contract_id_pay_date;
