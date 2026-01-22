-- +goose Up
-- +goose NO TRANSACTION

-- Indexes for UPDATE queries in process_contracts_for_pairs
-- These queries aggregate by (supplier_bin, year) and (customer_bin, year)

-- For supplier_percentage calculation (GROUP BY supplier_bin, year)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_supplier_year
ON partnerships.partnership_intensity_years(supplier_bin, year)
WHERE year > 0;

-- For customer_percentage calculation (GROUP BY customer_bin, year)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_customer_year
ON partnerships.partnership_intensity_years(customer_bin, year)
WHERE year > 0;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_supplier_year;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_customer_year;
