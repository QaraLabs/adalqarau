-- +goose Up
-- Rename median_price to enstru_median_price
-- Add new columns for dual median tracking
-- Allow NULL values for records with only one median source
ALTER TABLE anomalous_prices
    RENAME COLUMN median_price TO enstru_median_price;

ALTER TABLE anomalous_prices
    RENAME COLUMN deviation_percentage TO enstru_deviation_pct;

ALTER TABLE anomalous_prices
    ADD COLUMN IF NOT EXISTS goszakup_median_price NUMERIC;

ALTER TABLE anomalous_prices
    ADD COLUMN IF NOT EXISTS goszakup_deviation_pct NUMERIC;

ALTER TABLE anomalous_prices
    ADD COLUMN IF NOT EXISTS ref_enstru_name TEXT;

ALTER TABLE anomalous_prices
    ALTER COLUMN enstru_median_price DROP NOT NULL;

ALTER TABLE anomalous_prices
    ALTER COLUMN enstru_deviation_pct DROP NOT NULL;

-- +goose Down
ALTER TABLE anomalous_prices
    ALTER COLUMN enstru_deviation_pct SET NOT NULL;

ALTER TABLE anomalous_prices
    ALTER COLUMN enstru_median_price SET NOT NULL;

ALTER TABLE anomalous_prices
    DROP COLUMN IF EXISTS ref_enstru_name;

ALTER TABLE anomalous_prices
    DROP COLUMN IF EXISTS goszakup_deviation_pct;

ALTER TABLE anomalous_prices
    DROP COLUMN IF EXISTS goszakup_median_price;

ALTER TABLE anomalous_prices
    RENAME COLUMN enstru_deviation_pct TO deviation_percentage;

ALTER TABLE anomalous_prices
    RENAME COLUMN enstru_median_price TO median_price;
