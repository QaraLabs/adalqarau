-- +goose NO TRANSACTION
-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_shared_supplier_contact_dimensions_year_region_signal
    ON indicators.shared_supplier_contact_dimensions (year, region_id, signal_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_anomalous_prices_year_region_deviation_desc
    ON indicators.anomalous_prices (
        year,
        region_id,
        (CASE compared_to_source
            WHEN 'goszakup' THEN goszakup_deviation_pct
            WHEN 'enstru' THEN enstru_deviation_pct
            ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
        END) DESC NULLS LAST,
        id
    )
    WHERE hidden = false;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_anomalous_prices_year_region_deviation_desc;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_shared_supplier_contact_dimensions_year_region_signal;
