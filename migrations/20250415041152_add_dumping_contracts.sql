-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
    IF NOT EXISTS dumping_contracts (
        id SERIAL PRIMARY KEY,
        dumping_percentage NUMERIC NOT NULL,
        total_planned_sum NUMERIC NOT NULL,
        total_contract_sum NUMERIC NOT NULL,
        fakt_trade_name TEXT NOT NULL DEFAULT '',
        customer_bin TEXT NOT NULL,
        supplier_bin TEXT NOT NULL,
        region_id INTEGER NOT NULL,
        year INTEGER NOT NULL,
        status INTEGER NOT NULL DEFAULT 1,
        reason TEXT
    );

ALTER TABLE contracts
ADD COLUMN IF NOT EXISTS plan_sum NUMERIC;

-- +goose Down
DROP TABLE IF EXISTS dumping_contracts;
-- ALTER TABLE contracts DROP COLUMN IF EXISTS plan_sum;
