-- +goose Up
-- +goose NO TRANSACTION
-- Revert month column from customer_supplier_pairs - query takes >1 hour with month grouping

-- Truncate table first (data will be repopulated by cronjob)
TRUNCATE TABLE customer_supplier_pairs RESTART IDENTITY CASCADE;

-- Drop month-based indexes and constraints
DROP INDEX IF EXISTS idx_customer_supplier_pairs_year_month;
DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_supplier_year_month;

-- Create year-only unique index
CREATE UNIQUE INDEX IF NOT EXISTS idx_customer_supplier_pairs_customer_supplier_year
    ON customer_supplier_pairs(customer_bin, supplier_bin, year);

-- Drop month column
ALTER TABLE customer_supplier_pairs DROP COLUMN IF EXISTS month;

-- +goose Down
-- +goose NO TRANSACTION
-- Re-add month column if needed
ALTER TABLE customer_supplier_pairs ADD COLUMN IF NOT EXISTS month INTEGER NOT NULL DEFAULT 0;

DROP INDEX IF EXISTS idx_customer_supplier_pairs_customer_supplier_year;

CREATE UNIQUE INDEX idx_customer_supplier_pairs_customer_supplier_year_month
    ON customer_supplier_pairs(customer_bin, supplier_bin, year, month);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_year_month
    ON customer_supplier_pairs(year, month);
