-- +goose Up
-- +goose NO TRANSACTION
--
-- OPTIMIZATION STRATEGY FOR get_contract_diffs FUNCTION
--
-- This migration creates indexes specifically optimized for the GetContractDiffs query patterns:
-- 1. Main query filters: status, region_id, year, fakt_trade_name
-- 2. Text search: ILIKE on customer_bin, supplier_bin, CAST(id AS TEXT)
-- 3. JOINs: LEFT JOIN contracts ON first_id=id and last_id=id
-- 4. Sorting: Most common is c_last.contract_sum DESC (from tools.go)
-- 5. Pagination: LIMIT/OFFSET with various sort criteria
--
-- Each index is designed for specific query patterns to maximize performance
-- while minimizing index maintenance overhead.
--
-- Enable trigram extension for text search optimization (safe if already exists)
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- CRITICAL: Primary composite index matching the most common query pattern
-- This handles the main filter combinations in order of selectivity
-- status is most selective, then region_id, year, and fakt_trade_name
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_main_filter ON contract_diffs(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL AND region_id > 0;

-- Specialized index for status-only queries (when Hidden=false)
-- This is the most common case and needs to be fast
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_only ON contract_diffs(status) INCLUDE (id, last_id, first_id, customer_bin, supplier_bin, contract_count, contract_sum_diff_percent, fakt_sum_diff_percent, fakt_trade_name, reason)
WHERE
  status = 1;

-- InReview status
-- Composite index for region filtering with status
-- Second most common pattern
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_regions ON contract_diffs(status, region_id, id)
WHERE
  status = 1 AND region_id > 0;

-- Composite index for year filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_year ON contract_diffs(status, year, id)
WHERE
  status = 1 AND year > 0;

-- Composite index for fakt_trade_name filtering with status
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_status_trade_method ON contract_diffs(status, fakt_trade_name, id)
WHERE
  status = 1 AND fakt_trade_name != '';

-- Text search optimization indexes
-- GIN indexes for ILIKE operations on text fields
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_customer_bin_trgm ON contract_diffs USING GIN(customer_bin gin_trgm_ops)
WHERE
  customer_bin IS NOT NULL AND customer_bin != '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_supplier_bin_trgm ON contract_diffs USING GIN(supplier_bin gin_trgm_ops)
WHERE
  supplier_bin IS NOT NULL AND supplier_bin != '';

-- Functional index for ID text search (handles CAST(cd.id AS TEXT) ILIKE operations)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_id_text_trgm ON contract_diffs USING GIN((id::text) gin_trgm_ops);

-- Combined text search index for when all three search fields are used together
-- This avoids multiple index scans when doing AND operations on text searches
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_text_search_combined ON contract_diffs(status,(customer_bin || '|' || supplier_bin || '|' || id::text))
WHERE
  status = 1;

-- Optimize the contracts table JOINs
-- The query does LEFT JOIN on first_id and last_id, so we need efficient lookup
-- Primary key index already exists, but we need covering indexes for the selected columns
-- Covering index for contracts to avoid heap lookups during JOINs
-- This includes all columns selected from contracts table
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_join_covering ON contracts(id) INCLUDE (contract_sum, fakt_sum);

-- Index for sorting by joined contract_sum (most common sort from tools.go)
-- This supports ORDER BY c_last.contract_sum DESC
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_contract_sum_sort ON contracts(contract_sum DESC NULLS LAST, id);

-- Index for sorting by joined fakt_sum
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_fakt_sum_sort ON contracts(fakt_sum DESC NULLS LAST, id);

-- PERFORMANCE CRITICAL: Composite index for pagination with most common sorting
-- Default sort is by c_last.contract_sum, so we need an index that supports
-- filtering + joining + sorting efficiently
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_pagination_contract_sum ON contract_diffs(status, last_id)
WHERE
  status = 1;

-- Additional pagination index for fakt_sum sorting
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_pagination_fakt_sum ON contract_diffs(status, last_id)
WHERE
  status = 1;

-- Index for GetTotalContractDiffsCount function optimization
-- This function uses similar WHERE conditions but only needs COUNT(*)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_count_optimized ON contract_diffs(status, region_id, year, fakt_trade_name)
WHERE
  status IS NOT NULL;

-- Specialized index for GetContractDiffByRootID function
-- This has a very specific WHERE clause: first_id = ? AND status = InReview
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_by_root_id ON contract_diffs(first_id, status)
WHERE
  status = 1;

-- Index for GetAvailableYears function
-- Already has DISTINCT year but can be optimized
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_years_distinct ON contract_diffs(year)
WHERE
  year > 0;

-- Index for GetAvailableFaktTradeMethods function
-- Already has DISTINCT fakt_trade_name but can be optimized
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_trade_methods_distinct ON contract_diffs(fakt_trade_name)
WHERE
  fakt_trade_name IS NOT NULL AND fakt_trade_name != '';

-- +goose Down
-- Remove the indexes in reverse order
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_trade_methods_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_years_distinct;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_by_root_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_count_optimized;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_pagination_fakt_sum;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_pagination_contract_sum;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_fakt_sum_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_contract_sum_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_join_covering;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_text_search_combined;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_id_text_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_supplier_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_customer_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_trade_method;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_year;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_regions;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_status_only;

DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_main_filter;
