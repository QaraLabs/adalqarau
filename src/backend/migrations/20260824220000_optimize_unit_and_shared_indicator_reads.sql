-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_default_score
    ON indicators.unit_quantity_anomalies (ABS(zscore) DESC, id)
    WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_visible_id
    ON indicators.unit_quantity_anomalies (id)
    WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unit_quantity_anomalies_trade_method
    ON indicators.unit_quantity_anomalies (fakt_trade_name)
    WHERE hidden = false AND TRIM(fakt_trade_name) <> '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_shared_supplier_contact_dimensions_year
    ON indicators.shared_supplier_contact_dimensions (year);

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_shared_supplier_contact_dimensions_year;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_trade_method;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_visible_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_unit_quantity_anomalies_default_score;
