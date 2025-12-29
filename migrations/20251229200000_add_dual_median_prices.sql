-- +goose Up
-- Rename median_price to enstru_median_price
ALTER TABLE anomalous_prices
RENAME COLUMN median_price TO enstru_median_price;

-- Add goszakup median price (can be NULL if no data)
ALTER TABLE anomalous_prices
ADD COLUMN goszakup_median_price NUMERIC;

-- Rename deviation_percentage to enstru_deviation_pct
ALTER TABLE anomalous_prices
RENAME COLUMN deviation_percentage TO enstru_deviation_pct;

-- Add goszakup deviation percentage
ALTER TABLE anomalous_prices
ADD COLUMN goszakup_deviation_pct NUMERIC;

-- Add ENS-TRU item name for tooltip display
ALTER TABLE anomalous_prices
ADD COLUMN ref_enstru_name TEXT;

-- Allow enstru columns to be NULL (for records with only goszakup median)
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
DROP COLUMN ref_enstru_name;

ALTER TABLE anomalous_prices
DROP COLUMN goszakup_deviation_pct;

ALTER TABLE anomalous_prices
RENAME COLUMN enstru_deviation_pct TO deviation_percentage;

ALTER TABLE anomalous_prices
DROP COLUMN goszakup_median_price;

ALTER TABLE anomalous_prices
RENAME COLUMN enstru_median_price TO median_price;
