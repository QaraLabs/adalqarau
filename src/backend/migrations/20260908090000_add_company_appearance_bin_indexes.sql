-- +goose NO TRANSACTION
-- +goose Up
-- Company pages search both roles across all years. A year-first index scans
-- unrelated companies before it can return even the first page for a BIN.
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_customer_bin
    ON indicators.anomalous_prices (customer_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_supplier_bin
    ON indicators.anomalous_prices (supplier_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_customer_bin
    ON indicators.unit_quantity_anomalies (customer_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_supplier_bin
    ON indicators.unit_quantity_anomalies (supplier_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_partnership_intensity_years_customer_bin
    ON partnerships.partnership_intensity_years (customer_bin, year DESC, id)
    WHERE hidden = false;
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_partnership_intensity_years_supplier_bin
    ON partnerships.partnership_intensity_years (supplier_bin, year DESC, id)
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_years_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_partnership_intensity_years_customer_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_customer_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_supplier_bin;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_customer_bin;
