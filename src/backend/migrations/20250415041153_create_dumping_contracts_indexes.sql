-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_year ON dumping_contracts (year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status ON dumping_contracts (status);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_fakt_trade_name ON dumping_contracts (fakt_trade_name);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_customer_bin ON dumping_contracts (customer_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_supplier_bin ON dumping_contracts (supplier_bin);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_year;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_fakt_trade_name;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_customer_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_supplier_bin;
