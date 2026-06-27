-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

CREATE INDEX IF NOT EXISTS idx_anomalous_prices_year_status_region ON indicators.anomalous_prices (year, status, region_id) WHERE hidden = false;

-- +goose Down
DROP INDEX IF EXISTS indicators.idx_anomalous_prices_year_status_region;
