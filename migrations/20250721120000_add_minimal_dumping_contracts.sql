-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
    IF NOT EXISTS minimal_dumping_contracts (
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
        reason TEXT,
        created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW()
    );

-- +goose Down
DROP TABLE IF EXISTS minimal_dumping_contracts;