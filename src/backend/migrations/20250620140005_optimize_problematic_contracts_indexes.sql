-- +goose Up
-- +goose NO TRANSACTION
--
-- OPTIMIZATION STRATEGY FOR GetProblematicContracts FUNCTION
--
-- This migration creates indexes specifically optimized for the GetProblematicContracts query patterns:
-- 1. Main query filters: status, region_id, year, fakt_trade_name
-- 2. Text search: ILIKE on customer_bin, supplier_bin, CAST(id AS TEXT)
-- 3. Sorting: Default is pay_date DESC (from tools.go)
-- 4. Pagination: LIMIT/OFFSET with various sort criteria
-- 5. Count queries: GetTotalProblematicContractsCount optimization
-- 6. Distinct queries: GetAvailableYears, GetAvailableFaktTradeMethods
--
-- Each index is designed for specific query patterns to maximize performance
-- while minimizing index maintenance overhead.
--
-- Enable trigram extension for text search optimization (safe if already exists)
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- CRITICAL: Primary composite index matching the most common query pattern
-- This handles the main filter combinations in order of selectivity
-- status is most selective, then region_id, year, fakt_trade_name
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_main_filter ON problematic_contracts(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL AND region_id > 0;

-- Enhanced status-only index with covering optimization
-- This replaces the existing idx_problematic_contracts_inclusive with better coverage
-- Including all frequently accessed columns to avoid heap lookups
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status_covering_enhanced ON problematic_contracts(status) INCLUDE (id, contract_number_sys, crdate, pay_date, pay_sum, act_types, customer_bin, supplier_bin, fakt_trade_name, region_id, year, reason)
WHERE
  status = 1;

-- InReview status
-- Composite index for region filtering with status
-- Second most common pattern
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status_regions ON problematic_contracts(status, region_id, id)
WHERE
  status = 1 AND region_id > 0;

-- Composite index for year filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status_year ON problematic_contracts(status, year, id)
WHERE
  status = 1 AND year > 0;

-- Composite index for fakt_trade_name filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_status_trade_method ON problematic_contracts(status, fakt_trade_name, id)
WHERE
  status = 1 AND fakt_trade_name != '';

-- Text search optimization indexes
-- GIN indexes for ILIKE operations on text fields
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_customer_bin_trgm ON problematic_contracts USING GIN(customer_bin gin_trgm_ops)
WHERE
  customer_bin IS NOT NULL AND customer_bin != '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_supplier_bin_trgm ON problematic_contracts USING GIN(supplier_bin gin_trgm_ops)
WHERE
  supplier_bin IS NOT NULL AND supplier_bin != '';

-- Functional index for ID text search (handles CAST(id AS TEXT) ILIKE operations)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_id_text_trgm ON problematic_contracts USING GIN((id::text) gin_trgm_ops);

-- Combined text search index for when all three search fields are used together
-- This avoids multiple index scans when doing AND operations on text searches
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_text_search_combined ON problematic_contracts(status,(customer_bin || '|' || supplier_bin || '|' || id::text))
WHERE
  status = 1;

-- PERFORMANCE CRITICAL: Index for sorting by pay_date (default sort)
-- This supports ORDER BY pay_date DESC efficiently
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_pay_date_sort ON problematic_contracts(status, pay_date DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by crdate
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_crdate_sort ON problematic_contracts(status, crdate DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by pay_sum
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_pay_sum_sort ON problematic_contracts(status, pay_sum DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by ID (used as fallback sort)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_id_sort ON problematic_contracts(status, id DESC)
WHERE
  status = 1;

-- Index for GetTotalProblematicContractsCount function optimization
-- This function uses the same WHERE conditions but only needs COUNT(*)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_count_optimized ON problematic_contracts(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL;

-- Index for GetAvailableYears function optimization
-- DISTINCT year with ORDER BY year ASC
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_years_distinct ON problematic_contracts(year)
WHERE
  year > 0;

-- Index for GetAvailableFaktTradeMethods function optimization
-- DISTINCT fakt_trade_name with ORDER BY fakt_trade_name ASC
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_trade_methods_distinct ON problematic_contracts(fakt_trade_name)
WHERE
  fakt_trade_name IS NOT NULL AND fakt_trade_name != '';

-- Composite index for complex filtering scenarios
-- This supports multi-filter queries with pagination and pay_date sorting
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_pagination_complex ON problematic_contracts(status, region_id, year, fakt_trade_name, pay_date DESC, id)
WHERE
  status = 1 AND region_id > 0 AND year > 0 AND fakt_trade_name != '';

-- Index for dashboard/analytics queries
-- Supports aggregate queries on problematic contracts
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_analytics ON problematic_contracts(status, region_id, year, pay_date, pay_sum)
WHERE
  status = 1;

-- Enhanced index for contract_number_sys searches
-- Since contract_number_sys has a UNIQUE constraint, optimize lookups
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_contract_number_search ON problematic_contracts(contract_number_sys, status)
WHERE
  contract_number_sys IS NOT NULL AND contract_number_sys != '';

-- Index for act_types array operations (if needed for filtering in the future)
-- This supports array operations on act_types column
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_act_types_gin ON problematic_contracts USING GIN(act_types)
WHERE
  act_types IS NOT NULL AND array_length(act_types, 1) > 0;

-- +goose Down
-- Remove the indexes in reverse order
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_act_types_gin;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_contract_number_search;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_analytics;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_pagination_complex;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_trade_methods_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_years_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_count_optimized;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_id_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_pay_sum_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_crdate_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_pay_date_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_text_search_combined;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_id_text_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_supplier_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_customer_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status_trade_method;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status_year;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status_regions;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_status_covering_enhanced;

DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_main_filter;
