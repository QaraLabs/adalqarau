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
  ref_contract_year_type_id BIGINT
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
  is_deleted BOOLEAN DEFAULT false,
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
