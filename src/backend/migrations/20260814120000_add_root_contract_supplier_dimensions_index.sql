-- +goose NO TRANSACTION

-- +goose Up
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_supplier_dimensions;
CREATE INDEX CONCURRENTLY idx_contracts_root_supplier_dimensions
    ON contracts (supplier_bin, fin_year, region_id)
    INCLUDE (fakt_trade_name, crdate)
    WHERE id = root_id AND parent_id = 0;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_supplier_dimensions;
