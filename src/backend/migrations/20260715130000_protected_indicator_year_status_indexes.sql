-- +goose NO TRANSACTION
-- +goose Up

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_seasonal_year_end_spike_year_status;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_seasonal_year_end_spike_year_status
    ON indicators.seasonal_year_end_spike (year, status)
    WHERE hidden = false;

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_duplicate_plan_costs_year_status;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_duplicate_plan_costs_year_status
    ON indicators.duplicate_plan_costs (year, status)
    WHERE hidden = false;

DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_year_status;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_year_status
    ON indicators.unit_quantity_anomalies (year, status)
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_duplicate_plan_costs_year_status;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_seasonal_year_end_spike_year_status;
