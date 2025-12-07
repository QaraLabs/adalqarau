-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE IF NOT EXISTS tender_participants (
    id BIGINT PRIMARY KEY,
    trd_buy_id BIGINT NOT NULL,
    supplier_id BIGINT NOT NULL,
    supplier_bin TEXT NOT NULL,
    supplier_name TEXT NOT NULL DEFAULT '',
    supplier_full_name TEXT DEFAULT '',
    date_apply TIMESTAMP,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participants_trd_buy_id ON tender_participants (trd_buy_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_tender_participants_supplier_bin ON tender_participants (supplier_bin);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_tender_participants_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS idx_tender_participants_trd_buy_id;
DROP TABLE IF EXISTS tender_participants;
