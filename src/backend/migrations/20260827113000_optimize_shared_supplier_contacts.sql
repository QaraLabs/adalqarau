-- +goose NO TRANSACTION

-- +goose Up
CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_supplier_address_latest
    ON contracts (supplier_bin, (COALESCE(last_update_date, crdate)) DESC, id DESC)
    INCLUDE (supplier_legal_address)
    WHERE id = root_id
        AND parent_id = 0
        AND supplier_bin <> ''
        AND supplier_legal_address <> '';

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_supplier_customer
    ON contracts (supplier_bin, customer_bin)
    WHERE id = root_id AND parent_id = 0;

-- +goose Down
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_supplier_customer;
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_supplier_address_latest;
