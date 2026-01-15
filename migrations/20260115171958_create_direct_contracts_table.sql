-- +goose Up
-- +goose NO TRANSACTION
CREATE TABLE
  IF NOT EXISTS direct_contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT,
    customer_bin TEXT,
    supplier_bin TEXT,
    supplier_legal_address TEXT DEFAULT '',
    customer_legal_address TEXT DEFAULT '',
    region_id INT NOT NULL DEFAULT 0,
    contract_sum NUMERIC,
    fakt_sum NUMERIC,
    plan_sum NUMERIC,
    root_id BIGINT,
    parent_id BIGINT,
    crdate TIMESTAMP,
    last_update_date TIMESTAMP,
    fin_year INTEGER,
    ref_contract_year_type_id BIGINT,
    ref_contract_status_id BIGINT,
    ref_subject_type_id BIGINT,
    ref_contract_type_id BIGINT,
    organizer BOOLEAN,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    trd_buy_id BIGINT DEFAULT 0,
    trd_buy_number_anno TEXT DEFAULT ''
  );

-- +goose Down
DROP TABLE IF EXISTS direct_contracts;
