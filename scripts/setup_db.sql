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
  mark_national_company BOOLEAN,
  contract_number_sys TEXT
);

CREATE TABLE IF NOT EXISTS acts (
  id SERIAL PRIMARY KEY,
  contract_id BIGINT REFERENCES contracts(id),
  type_act TEXT,
  UNIQUE(contract_id, type_act)
);

CREATE TABLE IF NOT EXISTS contract_payments (
  id SERIAL PRIMARY KEY,
  contract_id BIGINT REFERENCES contracts(id),
  pay_date TIMESTAMP,
  UNIQUE(contract_id, pay_date)
);

CREATE TABLE IF NOT EXISTS cron_info (
  id SERIAL PRIMARY KEY,
  entity_type TEXT UNIQUE,
  last_processed_id BIGINT
);

CREATE TABLE IF NOT EXISTS customer_supplier_pairs (
  id SERIAL PRIMARY KEY,
  customer_bin TEXT,
  supplier_bin TEXT,
  count INTEGER,
  supplier_percentage NUMERIC,
  customer_percentage NUMERIC,
  is_deleted BOOLEAN DEFAULT false,
  hidden BOOLEAN DEFAULT false,
  UNIQUE(customer_bin, supplier_bin)
);

CREATE TABLE IF NOT EXISTS contract_diffs (
  id SERIAL PRIMARY KEY,
  last_id BIGINT,
  first_id BIGINT,
  contract_sum_diff_percent NUMERIC,
  contract_sum_wnds_diff_percent NUMERIC,
  fakt_sum_diff_percent NUMERIC,
  fakt_sum_wnds_diff_percent NUMERIC,
  calculated_at TIMESTAMP DEFAULT NOW(),
  is_deleted BOOLEAN DEFAULT false,
  UNIQUE(last_id, first_id)
);

CREATE TABLE IF NOT EXISTS problematic_contracts (
  id BIGINT PRIMARY KEY,
  contract_number_sys TEXT,
  crdate TIMESTAMP,
  pay_date TIMESTAMP,
  act_types TEXT[],
  is_deleted BOOLEAN DEFAULT false
);


CREATE INDEX IF NOT EXISTS idx_contracts_customer_bin ON contracts(customer_bin);
CREATE INDEX IF NOT EXISTS idx_contracts_supplier_bin ON contracts(supplier_bin);
CREATE INDEX IF NOT EXISTS idx_contracts_root_id ON contracts(root_id);
CREATE INDEX IF NOT EXISTS idx_contracts_parent_id ON contracts(parent_id);
CREATE INDEX IF NOT EXISTS idx_customer_supplier_pairs_is_deleted ON customer_supplier_pairs(is_deleted);
CREATE INDEX IF NOT EXISTS idx_contract_diffs_is_deleted ON contract_diffs(is_deleted);
CREATE INDEX IF NOT EXISTS idx_contract_payments_contract_id ON contract_payments(contract_id);
CREATE INDEX IF NOT EXISTS idx_acts_contract_id ON acts(contract_id);
