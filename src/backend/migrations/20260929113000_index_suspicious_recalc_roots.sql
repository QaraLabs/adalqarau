-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_suspicious_recalc_roots
    ON contracts (id)
    WHERE id = root_id AND parent_id = 0 AND deleted = 0;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_suspicious_recalc_roots;
