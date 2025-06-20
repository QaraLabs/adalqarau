-- +goose Up
-- +goose NO TRANSACTION
--
-- OPTIMIZATION STRATEGY FOR GetCustomerSupplierPairs FUNCTION
--
-- This migration creates indexes specifically optimized for the GetCustomerSupplierPairs query patterns:
-- 1. Main query filters: status, hidden, region_id, year
-- 2. Text search: ILIKE on customer_bin, supplier_bin, CAST(id AS TEXT)
-- 3. Sorting: Default is customer_percentage DESC (from tools.go)
-- 4. Pagination: LIMIT/OFFSET with various sort criteria
-- 5. Count queries: GetTotalCustomerSupplierPairsCount optimization
--
-- Each index is designed for specific query patterns to maximize performance
-- while minimizing index maintenance overhead.
--
-- Enable trigram extension for text search optimization (safe if already exists)
CREATE EXTENSION IF NOT EXISTS pg_trgm;

-- CRITICAL: Primary composite index matching the most common query pattern
-- This handles the main filter combinations in order of selectivity
-- status and hidden are most selective, then region_id, year
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_main_filter ON customer_supplier_pairs(status, hidden, region_id, year)
WHERE
  status = 1;

-- Specialized index for status + hidden only queries (most common case)
-- This covers the basic filtering when no regions/year are specified
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_status_hidden_covering ON customer_supplier_pairs(status, hidden) INCLUDE (id, customer_bin, supplier_bin, count, customer_percentage, supplier_percentage)
WHERE
  status = 1;

-- Composite index for region filtering with status and hidden
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_status_hidden_regions ON customer_supplier_pairs(status, hidden, region_id, id)
WHERE
  status = 1 AND region_id > 0;

-- Composite index for year filtering with status and hidden
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_status_hidden_year ON customer_supplier_pairs(status, hidden, year, id)
WHERE
  status = 1 AND year > 0;

-- Text search optimization indexes
-- GIN indexes for ILIKE operations on text fields
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_customer_bin_trgm ON customer_supplier_pairs USING GIN(customer_bin gin_trgm_ops)
WHERE
  customer_bin IS NOT NULL AND customer_bin != '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_supplier_bin_trgm ON customer_supplier_pairs USING GIN(supplier_bin gin_trgm_ops)
WHERE
  supplier_bin IS NOT NULL AND supplier_bin != '';

-- Functional index for ID text search (handles CAST(id AS TEXT) ILIKE operations)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_id_text_trgm ON customer_supplier_pairs USING GIN(id::text gin_trgm_ops);

-- Combined text search index for when all three search fields are used together
-- This avoids multiple index scans when doing AND operations on text searches
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_text_search_combined ON customer_supplier_pairs(status, hidden,(customer_bin || '|' || supplier_bin || '|' || id::text))
WHERE
  status = 1;

-- PERFORMANCE CRITICAL: Index for sorting by customer_percentage (default sort)
-- This supports ORDER BY customer_percentage DESC efficiently
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_customer_percentage_sort ON customer_supplier_pairs(status, hidden, customer_percentage DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by supplier_percentage
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_supplier_percentage_sort ON customer_supplier_pairs(status, hidden, supplier_percentage DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for sorting by count
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_count_sort ON customer_supplier_pairs(status, hidden, count DESC NULLS LAST, id)
WHERE
  status = 1;

-- Index for GetTotalCustomerSupplierPairsCount function optimization
-- This function uses the same WHERE conditions but only needs COUNT(*)
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_count_optimized ON customer_supplier_pairs(status, hidden, region_id, year)
WHERE
  status = 1;

-- Specialized index for unique constraint optimization
-- The existing unique index on (customer_bin, supplier_bin) is good but can be enhanced
-- with a partial index to exclude deleted/inactive records
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_unique_active ON customer_supplier_pairs(customer_bin, supplier_bin)
WHERE
  status = 1;

-- Index for pagination optimization when filtering by regions and year
-- This supports complex filtering scenarios with efficient pagination
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_pagination_complex ON customer_supplier_pairs(status, hidden, region_id, year, customer_percentage DESC, id)
WHERE
  status = 1 AND region_id > 0 AND year > 0;

-- Index for searching by customer_bin and supplier_bin patterns
-- This optimizes queries that filter by specific BIN patterns
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_bins_search ON customer_supplier_pairs(status, hidden, customer_bin, supplier_bin)
WHERE
  status = 1 AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL;

-- Statistical index for aggregate queries
-- Useful for dashboard/reporting queries
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_stats ON customer_supplier_pairs(status, hidden, region_id, year, customer_percentage, supplier_percentage)
WHERE
  status = 1;

-- Index to optimize ProcessContractsForPairs bulk operations
-- This supports the ON CONFLICT (customer_bin, supplier_bin) DO UPDATE operations
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_bulk_upsert ON customer_supplier_pairs(customer_bin, supplier_bin, status)
WHERE
  status = 1;

-- Index for UpdateCustomerSupplierPair operations
-- Optimizes status updates and related indicator_events insertions
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_status_updates ON customer_supplier_pairs(id, status)
WHERE
  status IN (1, 2, 3, 4);

-- InReview, InProgress, Done, Cancelled
-- ADDITIONAL OPTIMIZATION: Index on contracts table for ProcessContractsForPairs
-- This optimizes the complex CTE queries in ProcessContractsForPairs function
-- NOTE: This assumes the contracts table doesn't already have this specific index
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_process_pairs_optimization ON contracts(root_id, parent_id, ref_contract_year_type_id, ref_contract_type_id, customer_bin, supplier_bin)
WHERE
  root_id IS NOT NULL AND parent_id = 0 AND ref_contract_year_type_id = 1 AND ref_contract_type_id = 1 AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL;

-- Additional index for supplier/customer bin grouping in ProcessContractsForPairs
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_bin_grouping ON contracts(supplier_bin, customer_bin, region_id, fin_year)
WHERE
  root_id IS NOT NULL AND parent_id = 0 AND ref_contract_year_type_id = 1 AND ref_contract_type_id = 1 AND customer_bin IS NOT NULL AND supplier_bin IS NOT NULL;

-- +goose Down
-- Remove the indexes in reverse order
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_bin_grouping;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_process_pairs_optimization;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_status_updates;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_bulk_upsert;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_stats;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_bins_search;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_pagination_complex;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_unique_active;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_count_optimized;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_count_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_supplier_percentage_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_customer_percentage_sort;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_text_search_combined;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_id_text_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_supplier_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_customer_bin_trgm;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_status_hidden_year;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_status_hidden_regions;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_status_hidden_covering;

DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_main_filter;
