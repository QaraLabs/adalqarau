-- +goose Up
-- +goose NO TRANSACTION

-- Optimized indexes for sorted queries with filters
-- These indexes include the sort column to avoid separate sort operation

-- joint_bidders_2_years: ORDER BY id DESC with region/year filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_jb2_years_region_year_id
ON partnerships.joint_bidders_2_years(region_id, year, id DESC)
WHERE hidden = false;

-- joint_bidders_3_years: ORDER BY id DESC with region/year filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_jb3_years_region_year_id
ON partnerships.joint_bidders_3_years(region_id, year, id DESC)
WHERE hidden = false;

-- minimal_dumping: ORDER BY dumping_percentage DESC with region/year filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_region_year_pct
ON indicators.minimal_dumping(region_id, year, dumping_percentage DESC)
WHERE hidden = false;

-- contract_fragmentation: ORDER BY total_sum DESC with region/year filter
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_cf_region_year_total_sum
ON indicators.contract_fragmentation(region_id, year, total_sum DESC)
WHERE hidden = false;

-- +goose Down
-- +goose NO TRANSACTION
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_jb2_years_region_year_id;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_jb3_years_region_year_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_minimal_dumping_region_year_pct;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_cf_region_year_total_sum;
