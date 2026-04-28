-- +goose Up
-- +goose NO TRANSACTION

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_pi_years_status_review_sort_active
ON partnerships.partnership_intensity_years (
    status,
    (CASE WHEN customer_bin IS NULL OR TRIM(customer_bin) = '' OR supplier_bin IS NULL OR TRIM(supplier_bin) = '' THEN 1 ELSE 0 END),
    customer_percentage DESC
)
WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_cf_status_default_sort_active
ON indicators.contract_fragmentation (status, has_invalid_bins, total_sum DESC, id)
WHERE hidden = false;

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_suspicious_preventive_id
ON contracts (id)
WHERE ref_contract_status_id IN (190, 290, 310, 345, 450, 455);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_status_id
ON contracts (ref_contract_status_id, id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_unload_requests_updated_at_desc
ON unload_requests (updated_at DESC);

-- +goose Down
-- +goose NO TRANSACTION

DROP INDEX CONCURRENTLY IF EXISTS idx_unload_requests_updated_at_desc;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_status_id;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_suspicious_preventive_id;
DROP INDEX CONCURRENTLY IF EXISTS indicators.idx_cf_status_default_sort_active;
DROP INDEX CONCURRENTLY IF EXISTS partnerships.idx_pi_years_status_review_sort_active;
