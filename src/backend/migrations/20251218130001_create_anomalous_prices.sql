-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE IF NOT EXISTS anomalous_prices (
    id SERIAL PRIMARY KEY,
    contract_id BIGINT NOT NULL,
    contract_plan_id BIGINT NOT NULL,
    ref_enstru_code TEXT NOT NULL,
    ref_units_code TEXT NOT NULL,
    actual_price NUMERIC NOT NULL,
    median_price NUMERIC NOT NULL,
    deviation_percentage NUMERIC NOT NULL,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    region_id INTEGER NOT NULL,
    year INTEGER NOT NULL,
    status INTEGER NOT NULL DEFAULT 1,
    reason TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(contract_id, contract_plan_id)
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_contract
    ON anomalous_prices(contract_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_lookup
    ON anomalous_prices(customer_bin, supplier_bin, region_id, year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_deviation
    ON anomalous_prices(deviation_percentage DESC);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_year
    ON anomalous_prices(year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_status
    ON anomalous_prices(status);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_deviation;
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_lookup;
DROP INDEX CONCURRENTLY IF EXISTS idx_anomalous_prices_contract;
DROP TABLE IF EXISTS anomalous_prices;
