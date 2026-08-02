CREATE SCHEMA IF NOT EXISTS benchmark;

CREATE TABLE IF NOT EXISTS benchmark.contracts (
    id BIGINT PRIMARY KEY,
    trd_buy_id BIGINT,
    fin_year INTEGER NOT NULL,
    month INTEGER NOT NULL,
    region_id INTEGER NOT NULL,
    trade_method_id BIGINT,
    trade_method_name TEXT NOT NULL,
    contract_sum NUMERIC(38, 9) NOT NULL,
    fakt_sum NUMERIC(38, 9) NOT NULL,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    event_at TIMESTAMPTZ
);

CREATE TABLE IF NOT EXISTS benchmark.contract_plans (
    id BIGINT,
    contract_id BIGINT,
    price NUMERIC(38, 9) NOT NULL,
    amount NUMERIC(38, 9)
);

CREATE TABLE IF NOT EXISTS benchmark.acts (
    contract_id BIGINT NOT NULL,
    type_act TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.contract_payments (
    contract_id BIGINT NOT NULL,
    pay_date TIMESTAMPTZ,
    pay_sum NUMERIC(38, 9) NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.tender_participants (
    id BIGINT NOT NULL,
    trd_buy_id BIGINT NOT NULL,
    supplier_bin TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.companies (
    bin TEXT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.regions (
    region_id INTEGER PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.trade_methods (
    id BIGINT PRIMARY KEY,
    name TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.indicator_signals (
    indicator TEXT NOT NULL,
    signal_id BIGINT NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL,
    region_id INTEGER NOT NULL,
    company_bin TEXT NOT NULL
);

CREATE TABLE IF NOT EXISTS benchmark.anomalous_prices (
    id BIGINT PRIMARY KEY,
    contract_id BIGINT NOT NULL,
    contract_plan_id BIGINT NOT NULL,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL,
    region_id INTEGER NOT NULL,
    customer_bin TEXT NOT NULL,
    supplier_bin TEXT NOT NULL,
    ref_enstru_code TEXT NOT NULL,
    actual_price NUMERIC(38, 9) NOT NULL,
    enstru_deviation_pct NUMERIC(38, 9),
    goszakup_deviation_pct NUMERIC(38, 9)
);

CREATE TABLE IF NOT EXISTS benchmark.joint_bidder_pairs_result (
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    joint_tender_count BIGINT NOT NULL,
    PRIMARY KEY (participant_bin_1, participant_bin_2)
);

CREATE INDEX IF NOT EXISTS benchmark_contracts_market_idx
    ON benchmark.contracts (fin_year, region_id, id);
CREATE INDEX IF NOT EXISTS benchmark_participants_tender_idx
    ON benchmark.tender_participants (trd_buy_id, supplier_bin);
CREATE INDEX IF NOT EXISTS benchmark_signals_company_idx
    ON benchmark.indicator_signals (company_bin, indicator);
CREATE INDEX IF NOT EXISTS benchmark_anomalous_filter_idx
    ON benchmark.anomalous_prices (year, region_id, id);
