-- +goose Up
-- +goose NO TRANSACTION
--
-- OPTIMIZATION STRATEGY FOR customer_supplier repository
--
-- This migration creates indexes specifically optimized for the customer_supplier repository:
-- 1. Enhanced BIN lookups with covering indexes
-- 2. Support for type-based filtering (customer/supplier)
-- 3. Optimized batch processing patterns
-- 4. Statistical query support
--
-- Enhanced covering index for BIN lookups (replaces existing idx_company_inclusive)
-- This index is optimized for the most common query patterns
DROP INDEX CONCURRENTLY IF EXISTS idx_company_inclusive;

-- New optimized covering index with better column ordering
-- BIN is the primary lookup field, other frequently accessed fields are included
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_covering_optimized ON company(bin) INCLUDE (pid, name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier)
WHERE
  bin IS NOT NULL AND bin != '';

-- Index for customer/supplier type filtering
-- Supports GetCompaniesByType function
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_customer_supplier_type ON company(customer, supplier, name_ru)
WHERE
  customer = 1 OR supplier = 1;

-- Separate indexes for pure customer and supplier lookups for better selectivity
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_customers_only ON company(customer, name_ru) INCLUDE (pid, bin, full_name_ru)
WHERE
  customer = 1;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_suppliers_only ON company(supplier, name_ru) INCLUDE (pid, bin, full_name_ru)
WHERE
  supplier = 1;

-- Index for name-based searches (case-insensitive)
-- Supports future text search functionality
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_name_search ON company USING GIN(to_tsvector('russian', name_ru || ' ' || COALESCE(full_name_ru, '')));

-- Index for year-based filtering (useful for temporal analysis)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_year_type ON company(year, customer, supplier)
WHERE
  year > 0;

-- Statistics index for count operations
-- Optimizes GetCompaniesCount and related statistical queries
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_stats ON company(customer, supplier)
WHERE
  customer IS NOT NULL AND supplier IS NOT NULL;

-- Index for BIN prefix searches (if needed for autocomplete functionality)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_bin_prefix ON company(bin text_pattern_ops)
WHERE
  bin IS NOT NULL AND length(bin) >= 3;

-- Ensure the primary key constraint is properly set (if it doesn't exist)
-- Note: This will fail if the constraint already exists, which is expected behavior
DO $$
BEGIN
  IF NOT EXISTS(
    SELECT
      1
    FROM
      information_schema.table_constraints
    WHERE
      constraint_name = 'pk_company_pid'
      AND table_name = 'company') THEN
  ALTER TABLE company
    ADD CONSTRAINT pk_company_pid PRIMARY KEY(pid);
END IF;
END
$$;

-- Add constraints to ensure data quality
DO $$
BEGIN
  IF NOT EXISTS(
    SELECT
      1
    FROM
      information_schema.table_constraints
    WHERE
      constraint_name = 'chk_company_bin_not_empty'
      AND table_name = 'company') THEN
  ALTER TABLE company
    ADD CONSTRAINT chk_company_bin_not_empty CHECK(bin IS NOT NULL AND bin != '') NOT VALID;
  -- Validate the constraint without blocking
  ALTER TABLE company VALIDATE CONSTRAINT chk_company_bin_not_empty;
END IF;
END
$$;

-- +goose Down
-- Remove the indexes and constraints in reverse order
ALTER TABLE company
  DROP CONSTRAINT IF EXISTS chk_company_bin_not_empty;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_bin_prefix;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_stats;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_year_type;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_name_search;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_suppliers_only;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_customers_only;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_customer_supplier_type;

DROP INDEX CONCURRENTLY IF EXISTS idx_company_bin_covering_optimized;

-- Recreate the original index
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_company_inclusive ON company(bin) INCLUDE (name_ru, full_name_ru, email, phone, website, country_code, qvazi, customer, organizer, mark_national_company, year, supplier, type_supplier, company_type);
