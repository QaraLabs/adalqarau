-- +goose NO TRANSACTION
-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_year_id_desc;
CREATE INDEX CONCURRENTLY idx_anomalous_prices_year_id_desc
    ON indicators.anomalous_prices (year, id DESC)
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_year_id_desc;
