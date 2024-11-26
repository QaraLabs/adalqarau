-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS contracts (
  id BIGINT PRIMARY KEY,
  contract_sum NUMERIC,
  contract_sum_wnds NUMERIC,
  fakt_sum NUMERIC,
  fakt_sum_wnds NUMERIC,
  root_id BIGINT,
  parent_id BIGINT,
  customer_bin TEXT,
  supplier_bin TEXT,
  crdate TIMESTAMP,
  last_update_date TIMESTAMP,
  fin_year INTEGER,
  ref_contract_year_type_id BIGINT,
  ref_contract_status_id BIGINT,
  ref_subject_type_id BIGINT,
  ref_contract_type_id BIGINT,
  organizer BOOLEAN,
  contract_number_sys TEXT
);
CREATE INDEX idx_contracts_supplier_bin ON contracts(supplier_bin);
CREATE INDEX idx_contracts_customer_bin ON contracts(customer_bin);
CREATE INDEX idx_contracts_root_id ON contracts(root_id);
CREATE INDEX idx_contracts_parent_id ON contracts(parent_id);
CREATE INDEX idx_contracts_ref_contract_year_type_id ON contracts(ref_contract_year_type_id);
CREATE INDEX idx_contracts_ref_contract_type_id ON contracts(ref_contract_type_id);
CREATE INDEX idx_contracts_crdate ON contracts(crdate);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_contracts_supplier_bin;
DROP INDEX IF EXISTS idx_contracts_customer_bin;
DROP INDEX IF EXISTS idx_contracts_root_id;
DROP INDEX IF EXISTS idx_contracts_parent_id;
DROP INDEX IF EXISTS idx_contracts_ref_contract_year_type_id;
DROP INDEX IF EXISTS idx_contracts_ref_contract_type_id;
DROP INDEX IF EXISTS idx_contracts_crdate;
DROP TABLE IF EXISTS contracts;
-- +goose StatementEnd
