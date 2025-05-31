-- +goose Up
-- +goose StatementBegin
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

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_year ON dumping_contracts (year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status ON dumping_contracts (status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_fakt_trade_name ON dumping_contracts (fakt_trade_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_customer_bin ON dumping_contracts (customer_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_supplier_bin ON dumping_contracts (supplier_bin);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
--
-- DROP TABLE IF EXISTS dumping_contracts;
-- ALTER TABLE contracts DROP COLUMN IF EXISTS plan_sum;
--
-- +goose StatementEnd
