-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE IF NOT EXISTS enstru_price_data (
    id SERIAL PRIMARY KEY,
    ref_enstru_code TEXT NOT NULL,
    ref_units_code TEXT NOT NULL,
    year INTEGER NOT NULL,
    data JSONB NOT NULL,
    median_price NUMERIC,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    UNIQUE(ref_enstru_code, ref_units_code, year)
);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_enstru_price_data_lookup
    ON enstru_price_data(ref_enstru_code, ref_units_code, year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_enstru_price_data_year
    ON enstru_price_data(year);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_enstru_price_data_median
    ON enstru_price_data(median_price) WHERE median_price IS NOT NULL;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS idx_enstru_price_data_median;
DROP INDEX CONCURRENTLY IF EXISTS idx_enstru_price_data_year;
DROP INDEX CONCURRENTLY IF EXISTS idx_enstru_price_data_lookup;
DROP TABLE IF EXISTS enstru_price_data;
