-- +goose Up
-- +goose NO TRANSACTION
--
-- OPTIMIZATION STRATEGY FOR GetDumpingContracts FUNCTION
--
-- This migration creates indexes specifically optimized for the GetDumpingContracts query patterns:
-- 1. Main query filters: status, region_id, year, fakt_trade_name
-- 2. Text search: ILIKE on customer_bin, supplier_bin, CAST(id AS TEXT)
-- 3. Sorting: Default is dumping_percentage DESC (from tools.go)
-- 4. Pagination: LIMIT/OFFSET with various sort criteria
-- 5. Count queries: GetTotalDumpingContractsCount optimization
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
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_main_filter ON dumping_contracts(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL AND region_id > 0;

-- Specialized index for status-only queries (when Hidden=false)
-- This is the most common case and needs to be fast
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_only_covering ON dumping_contracts(status) INCLUDE (id, dumping_percentage, total_planned_sum, total_contract_sum, fakt_trade_name, customer_bin, supplier_bin, region_id, year, reason)
WHERE
  status = 1;

-- InReview status
-- Composite index for region filtering with status
-- Second most common pattern
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_regions ON dumping_contracts(status, region_id, id)
WHERE
  status = 1 AND region_id > 0;

-- Composite index for year filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_year ON dumping_contracts(status, year, id)
WHERE
  status = 1 AND year > 0;

-- Composite index for fakt_trade_name filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_trade_method ON dumping_contracts(status, fakt_trade_name, id)
WHERE
  status = 1 AND fakt_trade_name != '';

-- Text search optimization indexes
-- GIN indexes for ILIKE operations on text fields
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_customer_bin_trgm ON dumping_contracts USING GIN(customer_bin gin_trgm_ops)
WHERE
  customer_bin IS NOT NULL AND customer_bin != '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_supplier_bin_trgm ON dumping_contracts USING GIN(supplier_bin gin_trgm_ops)
WHERE
  supplier_bin IS NOT NULL AND supplier_bin != '';

-- Functional index for ID text search (handles CAST(id AS TEXT) ILIKE operations)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_id_text_trgm ON dumping_contracts USING GIN((id::text) gin_trgm_ops);

-- Combined text search index for when all three search fields are used together
-- This avoids multiple index scans when doing AND operations on text searches
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_text_search_combined ON dumping_contracts(status,(customer_bin || '|' || supplier_bin || '|' || id::text))
WHERE
  status = 1;

-- PERFORMANCE CRITICAL: Index for sorting by dumping_percentage (default sort)
-- This supports ORDER BY dumping_percentage DESC efficiently
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_dumping_percentage_sort ON dumping_contracts(status, dumping_percentage DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by total_planned_sum
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_planned_sum_sort ON dumping_contracts(status, total_planned_sum DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by total_contract_sum
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_contract_sum_sort ON dumping_contracts(status, total_contract_sum DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by ID (used as fallback sort)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_id_sort ON dumping_contracts(status, id DESC)
WHERE
  status = 1;

-- Index for GetTotalDumpingContractsCount function optimization
-- This function uses the same WHERE conditions but only needs COUNT(*)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_count_optimized ON dumping_contracts(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL;

-- Index for GetAvailableYears function optimization
-- DISTINCT year with ORDER BY year ASC
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_years_distinct ON dumping_contracts(year)
WHERE
  year > 0;

-- Index for GetAvailableFaktTradeMethods function optimization
-- DISTINCT fakt_trade_name with ORDER BY fakt_trade_name ASC
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_trade_methods_distinct ON dumping_contracts(fakt_trade_name)
WHERE
  fakt_trade_name IS NOT NULL AND fakt_trade_name != '';

-- Composite index for complex filtering scenarios
-- This supports multi-filter queries with pagination
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_pagination_complex ON dumping_contracts(status, region_id, year, fakt_trade_name, dumping_percentage DESC, id)
WHERE
  status = 1 AND region_id > 0 AND year > 0 AND fakt_trade_name != '';

-- Index for dashboard/analytics queries
-- Supports aggregate queries on dumping statistics
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_analytics ON dumping_contracts(status, region_id, year, dumping_percentage, total_planned_sum, total_contract_sum)
WHERE
  status = 1;

-- Index for filtering by customer_bin and supplier_bin patterns
-- This optimizes queries that filter by specific BIN patterns
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_bins_search ON dumping_contracts(status, customer_bin, supplier_bin)
WHERE
  status = 1 AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL;

-- Partial index for high-value dumping contracts (common dashboard query)
-- This supports queries filtering by high dumping percentages
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_high_dumping ON dumping_contracts(status, dumping_percentage DESC, total_contract_sum DESC, id)
WHERE
  status = 1 AND dumping_percentage >= 20.0;

-- Configurable threshold
-- Index for time-based queries (year-based filtering with sorting)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_year_based ON dumping_contracts(year, status, dumping_percentage DESC, id)
WHERE
  year > 0 AND status = 1;

-- Index for region-based queries (region-based filtering with sorting)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_region_based ON dumping_contracts(region_id, status, dumping_percentage DESC, id)
WHERE
  region_id > 0 AND status = 1;

-- Index for UpdateDumpingContract operations
-- Optimizes status updates and related indicator_events insertions
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status_updates ON dumping_contracts(id, status)
WHERE
  status IN (1, 2, 3, 4);

-- InReview, InProgress, Done, Cancelled
-- Index for bulk operations and data integrity checks
-- Supports ProcessContractsForDumping bulk operations
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_bulk_operations ON dumping_contracts(customer_bin, supplier_bin, region_id, year, status)
WHERE
  status = 1;

-- +goose Down
-- Remove the indexes in reverse order
DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_bulk_operations;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_updates;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_region_based;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_year_based;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_high_dumping;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_bins_search;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_analytics;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_pagination_complex;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_trade_methods_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_years_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_count_optimized;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_id_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_contract_sum_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_planned_sum_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_dumping_percentage_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_text_search_combined;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_id_text_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_supplier_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_customer_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_trade_method;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_year;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_regions;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status_only_covering;

DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_main_filter;
