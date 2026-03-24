CREATE SCHEMA IF NOT EXISTS indicators;

CREATE TABLE IF NOT EXISTS ref_trade_methods (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS users (
    username TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS company (
    bin TEXT PRIMARY KEY,
    name_ru TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT NOT NULL DEFAULT '',
    crdate TIMESTAMPTZ,
    last_update_date TIMESTAMPTZ,
    contract_sum NUMERIC NOT NULL DEFAULT 0,
    fakt_sum NUMERIC NOT NULL DEFAULT 0,
    root_id BIGINT NOT NULL DEFAULT 0,
    parent_id BIGINT NOT NULL DEFAULT 0,
    fin_year INTEGER NOT NULL DEFAULT 0,
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    customer_legal_address TEXT NOT NULL DEFAULT '',
    supplier_legal_address TEXT NOT NULL DEFAULT '',
    region_id INTEGER NOT NULL DEFAULT 0,
    trade_method_id BIGINT,
    fakt_trade_name TEXT NOT NULL DEFAULT ''
);

CREATE TABLE IF NOT EXISTS contract_payments (
    contract_id BIGINT NOT NULL,
    pay_date TIMESTAMPTZ,
    pay_sum NUMERIC NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS indicators.accelerated_payments (
    id BIGINT PRIMARY KEY,
    contract_number_sys TEXT NOT NULL DEFAULT '',
    crdate TIMESTAMPTZ,
    pay_date TIMESTAMPTZ,
    pay_sum NUMERIC NOT NULL DEFAULT 0,
    act_types TEXT[],
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    status INTEGER NOT NULL DEFAULT 0,
    reason TEXT,
    assigned_to TEXT,
    hidden BOOLEAN NOT NULL DEFAULT false,
    year INTEGER NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    trade_method_id BIGINT
);

CREATE TABLE IF NOT EXISTS indicators.super_dumping (
    id BIGINT PRIMARY KEY,
    dumping_percentage NUMERIC NOT NULL DEFAULT 0,
    total_planned_sum NUMERIC NOT NULL DEFAULT 0,
    total_contract_sum NUMERIC NOT NULL DEFAULT 0,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    region_id INTEGER NOT NULL DEFAULT 0,
    year INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 0,
    reason TEXT,
    assigned_to TEXT,
    hidden BOOLEAN NOT NULL DEFAULT false,
    trade_method_id BIGINT,
    last_contract_date TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS indicators.minimal_dumping (
    id BIGINT PRIMARY KEY,
    dumping_percentage NUMERIC NOT NULL DEFAULT 0,
    total_planned_sum NUMERIC NOT NULL DEFAULT 0,
    total_contract_sum NUMERIC NOT NULL DEFAULT 0,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    region_id INTEGER NOT NULL DEFAULT 0,
    year INTEGER NOT NULL DEFAULT 0,
    status INTEGER NOT NULL DEFAULT 0,
    reason TEXT,
    assigned_to TEXT,
    created_at TIMESTAMPTZ,
    hidden BOOLEAN NOT NULL DEFAULT false,
    trade_method_id BIGINT,
    last_contract_date TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS indicators.contract_sum_increase (
    id BIGINT PRIMARY KEY,
    last_id BIGINT NOT NULL DEFAULT 0,
    first_id BIGINT NOT NULL DEFAULT 0,
    contract_sum_diff_percent NUMERIC,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    contract_count INTEGER NOT NULL DEFAULT 0,
    first_contract_sum NUMERIC,
    last_contract_sum NUMERIC,
    status INTEGER NOT NULL DEFAULT 0,
    reason TEXT,
    assigned_to TEXT,
    hidden BOOLEAN NOT NULL DEFAULT false,
    year INTEGER NOT NULL DEFAULT 0,
    region_id INTEGER NOT NULL DEFAULT 0,
    trade_method_id BIGINT,
    last_contract_date TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS indicators.contract_sum_increase_contracts (
    contract_id BIGINT PRIMARY KEY,
    contract_sum NUMERIC NOT NULL DEFAULT 0,
    fakt_sum NUMERIC NOT NULL DEFAULT 0,
    root_id BIGINT NOT NULL DEFAULT 0,
    parent_id BIGINT NOT NULL DEFAULT 0,
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    crdate TIMESTAMPTZ,
    last_update_date TIMESTAMPTZ,
    fin_year INTEGER NOT NULL DEFAULT 0
);

CREATE TABLE IF NOT EXISTS indicators.contract_fragmentation (
    id BIGINT PRIMARY KEY,
    customer_bin TEXT NOT NULL DEFAULT '',
    supplier_bin TEXT NOT NULL DEFAULT '',
    ref_enstru_code TEXT NOT NULL DEFAULT '',
    ref_enstru_name TEXT,
    ref_enstru_desc TEXT,
    ref_enstru_extra_desc TEXT,
    fakt_trade_name TEXT NOT NULL DEFAULT '',
    region_id INTEGER NOT NULL DEFAULT 0,
    year INTEGER NOT NULL DEFAULT 0,
    month_start INTEGER NOT NULL DEFAULT 0,
    month_end INTEGER NOT NULL DEFAULT 0,
    total_sum NUMERIC NOT NULL DEFAULT 0,
    avg_month_sum NUMERIC NOT NULL DEFAULT 0,
    months_count INTEGER NOT NULL DEFAULT 0,
    contract_count INTEGER NOT NULL DEFAULT 0,
    month_sums JSONB,
    status INTEGER NOT NULL DEFAULT 0,
    reason TEXT,
    assigned_to TEXT,
    assigned_at TIMESTAMPTZ,
    hidden BOOLEAN NOT NULL DEFAULT false,
    trade_method_id BIGINT,
    contracts JSONB
);
