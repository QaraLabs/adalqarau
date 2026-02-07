-- +goose Up
-- +goose NO TRANSACTION

-- Drop INVALID index (broken, takes 1176 MB, 0 scans)
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_pairs_month_optimized;

-- Drop unused indexes (0 scans in pg_stat_user_indexes)
-- idx_contracts_process_pairs_optimization: 1854 MB, 0 scans
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_process_pairs_optimization;

-- idx_contracts_leaf_lookup: 782 MB, 0 scans
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_leaf_lookup;

-- idx_contracts_bin_grouping: 670 MB, 0 scans
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_bin_grouping;

-- idx_contracts_trd_buy_id: 231 MB, 0 scans
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_trd_buy_id;

-- +goose Down
-- Indexes dropped permanently - recreate manually if needed
