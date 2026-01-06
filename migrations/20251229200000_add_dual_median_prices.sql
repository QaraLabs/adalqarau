-- +goose Up
-- Rename median_price to enstru_median_price
-- Add new columns for dual median tracking
-- Allow NULL values for records with only one median source
ALTER TABLE anomalous_prices
    RENAME COLUMN median_price TO enstru_median_price,
    ADD COLUMN IF NOT EXISTS goszakup_median_price NUMERIC,
    RENAME COLUMN deviation_percentage TO enstru_deviation_pct,
    ADD COLUMN IF NOT EXISTS goszakup_deviation_pct NUMERIC,
    ADD COLUMN IF NOT EXISTS ref_enstru_name TEXT,
    ALTER COLUMN enstru_median_price DROP NOT NULL,
    ALTER COLUMN enstru_deviation_pct DROP NOT NULL;

-- +goose Down
ALTER TABLE anomalous_prices
    ALTER COLUMN enstru_deviation_pct SET NOT NULL,
    ALTER COLUMN enstru_median_price SET NOT NULL,
    DROP COLUMN IF EXISTS ref_enstru_name,
    DROP COLUMN IF EXISTS goszakup_deviation_pct,
    RENAME COLUMN enstru_deviation_pct TO deviation_percentage,
    DROP COLUMN IF EXISTS goszakup_median_price,
    RENAME COLUMN enstru_median_price TO median_price;
