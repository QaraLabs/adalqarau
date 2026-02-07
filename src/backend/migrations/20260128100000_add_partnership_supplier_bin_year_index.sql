-- +goose Up
-- +goose NO TRANSACTION
-- Add index for efficient supplier_bin + year lookups (especially year=0)
-- This fixes slow queries on partnership_intensity_years table
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_supplier_bin_year
ON partnerships.partnership_intensity_years (supplier_bin, year);

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_supplier_bin_year;
