CREATE TABLE IF NOT EXISTS lots (
  id BIGINT PRIMARY KEY,
  lot_number TEXT,
  ref_lot_status_id INT,
  last_update_date TIMESTAMP,
  union_lots BOOLEAN,
  count NUMERIC,
  amount NUMERIC,
  name_ru TEXT,
  name_kz TEXT,
  description_ru TEXT,
  description_kz TEXT,
  customer_id BIGINT,
  customer_bin TEXT,
  customer_name_ru TEXT,
  customer_name_kz TEXT,
  trd_buy_number_anno TEXT,
  trd_buy_id BIGINT,
  dumping BOOLEAN,
  psd_sign INT,
  consulting_services BOOLEAN,
  point_list INT [],
  index_date TIMESTAMP,
  system_id INT
);

CREATE TABLE IF NOT EXISTS contracts (
  id BIGINT PRIMARY KEY,
  contract_sum NUMERIC,
  contract_sum_wnds NUMERIC,
  fakt_sum NUMERIC,
  fakt_sum_wnds NUMERIC,
  root_id BIGINT,
  parent_id BIGINT
);

CREATE TABLE IF NOT EXISTS cron_info (
  id SERIAL PRIMARY KEY,
  entity_type TEXT UNIQUE,
  last_processed_id BIGINT
);

CREATE TABLE IF NOT EXISTS subjects (
  id SERIAL PRIMARY KEY,
  bin TEXT,
  iin TEXT,
  name_ru TEXT
);

CREATE TABLE IF NOT EXISTS customer_supplier_pairs (
  customer_bin TEXT,
  supplier_bin TEXT,
  count INTEGER,
  PRIMARY KEY (customer_bin, supplier_bin)
);

CREATE INDEX idx_contracts_parent_root ON contracts (root_id, parent_id);
CREATE INDEX idx_contracts_id ON contracts (id);
CREATE INDEX idx_contracts_parent_id ON contracts (parent_id);
