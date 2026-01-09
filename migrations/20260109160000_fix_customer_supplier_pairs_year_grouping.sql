-- +goose Up
-- Fix customer_supplier_pairs to store data per year instead of aggregating across all years

-- Drop old unique constraints that don't include year
ALTER TABLE customer_supplier_pairs DROP CONSTRAINT IF EXISTS customer_supplier_pairs_customer_bin_supplier_bin_key;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_unique;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_unique_active;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_visible;

-- Truncate the table to remove incorrectly aggregated data
-- Data will be repopulated by the cronjob with correct per-year grouping
TRUNCATE TABLE customer_supplier_pairs RESTART IDENTITY CASCADE;

-- Create new unique constraint that includes year
CREATE UNIQUE INDEX idx_customer_supplier_pairs_customer_supplier_year
    ON customer_supplier_pairs (customer_bin, supplier_bin, year);

-- Recreate other useful indexes
CREATE INDEX idx_customer_supplier_pairs_visible
    ON customer_supplier_pairs (customer_bin, supplier_bin)
    WHERE hidden = false AND status = 1;

-- +goose Down
-- Restore original structure (data will be lost anyway)
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_supplier_year;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_visible;

CREATE UNIQUE INDEX customer_supplier_pairs_customer_bin_supplier_bin_key
    ON customer_supplier_pairs (customer_bin, supplier_bin);
CREATE UNIQUE INDEX idx_customer_supplier_pairs_unique
    ON customer_supplier_pairs (customer_bin, supplier_bin);
CREATE INDEX idx_customer_supplier_pairs_unique_active
    ON customer_supplier_pairs (customer_bin, supplier_bin)
    WHERE status = 1;
CREATE INDEX idx_customer_supplier_pairs_visible
    ON customer_supplier_pairs (customer_bin, supplier_bin)
    WHERE hidden = false AND status = 1;
