-- The current reference price of every catalogue code, unit, and year: the
-- most recently ingested one. Rows with the same hash hold the same values,
-- so the table is read without FINAL.
CREATE OR REPLACE TABLE ${build}.reference_prices
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year)
AS
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    argMax(record_count, (ingested_at, snapshot_hash)) AS record_count,
    argMax(median_price, (ingested_at, snapshot_hash)) AS median_price
FROM ${base}.reference_price_snapshots
GROUP BY ref_enstru_code, ref_units_code, year
SETTINGS optimize_aggregation_in_order = 1
