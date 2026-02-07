-- +goose Up
-- +goose NO TRANSACTION
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_customer_bin ON minimal_dumping_contracts(customer_bin);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_supplier_bin ON minimal_dumping_contracts(supplier_bin);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_region_id ON minimal_dumping_contracts(region_id);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_year ON minimal_dumping_contracts(year);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_fakt_trade_name ON minimal_dumping_contracts(fakt_trade_name);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_status ON minimal_dumping_contracts(status);
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_dumping_percentage ON minimal_dumping_contracts(dumping_percentage);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_customer_bin;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_region_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_fakt_trade_name;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_dumping_percentage;