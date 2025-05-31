-- +goose Up
-- +goose StatementBegin
CREATE TABLE
  IF NOT EXISTS contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT,
    customer_bin TEXT,
    supplier_bin TEXT,
    supplier_legal_address TEXT DEFAULT '',
    customer_legal_address TEXT DEFAULT '',
    region_id INT NOT NULL DEFAULT 0,
    contract_sum NUMERIC,
    fakt_sum NUMERIC,
    root_id BIGINT,
    parent_id BIGINT,
    crdate TIMESTAMP,
    last_update_date TIMESTAMP,
    fin_year INTEGER,
    ref_contract_year_type_id BIGINT,
    organizer BOOLEAN,
    fakt_trade_name TEXT NOT NULL DEFAULT ''
  );

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_customer_supplier_bin ON contracts (customer_bin, supplier_bin);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_root_id_parent_id ON contracts (root_id, parent_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_ref_type_id ON contracts (ref_contract_year_type_id, ref_contract_type_id);

CREATE INDEX CONCURRENTLY IF NOT EXISTS idx_contracts_crdate ON contracts (crdate);

-- +goose StatementEnd
-- +goose Down
-- +goose StatementBegin
DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_customer_supplier_bin;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_root_id_parent_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_ref_type_id;

DROP INDEX CONCURRENTLY IF EXISTS idx_contracts_crdate;

--
-- DROP TABLE IF EXISTS contracts;
--
-- +goose StatementEnd
