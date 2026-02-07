-- +goose NO TRANSACTION

-- +goose Up

-- Partial index for frequent_cobidders - only visible records
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_frequent_cobidders_visible
    ON frequent_cobidders (participant_bin_1, participant_bin_2, year)
    WHERE hidden = false AND status = 1;

-- Partial index for customer_supplier_pairs - only visible records
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_customer_supplier_pairs_visible
    ON customer_supplier_pairs (customer_bin, supplier_bin)
    WHERE hidden = false AND status = 1;

-- Index for problematic_contracts lookup by contract_number_sys
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_problematic_contracts_number_sys
    ON problematic_contracts (contract_number_sys);

-- Index for contract_diffs composite key lookup
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contract_diffs_lookup
    ON contract_diffs (last_id, first_id);

-- Index for dumping_contracts status filtering
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_dumping_contracts_status
    ON dumping_contracts (id) WHERE status = 1;

-- Index for minimal_dumping_contracts status filtering
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_minimal_dumping_contracts_status
    ON minimal_dumping_contracts (id) WHERE status = 1;

-- Indexes for contracts table used in indicator processing
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_processing
    ON contracts (id, root_id, parent_id, ref_contract_year_type_id)
    WHERE id = root_id AND parent_id = 0;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_leaf_lookup
    ON contracts (root_id, parent_id)
    WHERE parent_id IS NOT NULL;

-- +goose Down

DROP INDEX CONCURRENTLY IF EXISTS idx_frequent_cobidders_visible;
DROP INDEX CONCURRENTLY IF EXISTS idx_customer_supplier_pairs_visible;
DROP INDEX CONCURRENTLY IF EXISTS idx_problematic_contracts_number_sys;
DROP INDEX CONCURRENTLY IF EXISTS idx_contract_diffs_lookup;
DROP INDEX CONCURRENTLY IF EXISTS idx_dumping_contracts_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_minimal_dumping_contracts_status;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_processing;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_leaf_lookup;
