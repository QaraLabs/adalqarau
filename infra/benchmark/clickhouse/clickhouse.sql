CREATE DATABASE IF NOT EXISTS adalqarau_benchmark;

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.contracts
(
    id Int64,
    trd_buy_id Nullable(Int64),
    fin_year Int32,
    month UInt8,
    region_id Int32,
    trade_method_id Nullable(Int64),
    trade_method_name String,
    contract_sum Decimal(38, 9),
    fakt_sum Decimal(38, 9),
    customer_bin String,
    supplier_bin String,
    event_at Nullable(DateTime64(6, 'UTC'))
)
ENGINE = MergeTree
PARTITION BY fin_year
ORDER BY id;

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.contract_plans
(
    id Int64,
    contract_id Int64,
    price Decimal(38, 9),
    amount Nullable(Decimal(38, 9))
)
ENGINE = MergeTree
ORDER BY (contract_id, id);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.acts
(
    contract_id Int64,
    type_act String
)
ENGINE = MergeTree
ORDER BY (contract_id, type_act);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.contract_payments
(
    contract_id Int64,
    pay_date DateTime64(6, 'UTC'),
    pay_sum Decimal(38, 9)
)
ENGINE = MergeTree
ORDER BY (contract_id, pay_date);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.tender_participants
(
    id Int64,
    trd_buy_id Int64,
    supplier_bin String
)
ENGINE = MergeTree
ORDER BY (trd_buy_id, supplier_bin, id);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.companies
(
    bin String,
    name String
)
ENGINE = MergeTree
ORDER BY bin;

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.regions
(
    region_id Int32,
    name String
)
ENGINE = MergeTree
ORDER BY region_id;

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.trade_methods
(
    id Int64,
    name String
)
ENGINE = MergeTree
ORDER BY id;

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.indicator_signals
(
    indicator LowCardinality(String),
    signal_id Int64,
    year Int32,
    month UInt8,
    region_id Int32,
    company_bin String
)
ENGINE = MergeTree
PARTITION BY year
ORDER BY (indicator, region_id, year, signal_id);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.anomalous_prices
(
    id Int64,
    contract_id Int64,
    contract_plan_id Int64,
    year Int32,
    month UInt8,
    region_id Int32,
    customer_bin String,
    supplier_bin String,
    ref_enstru_code String,
    actual_price Decimal(38, 9),
    enstru_deviation_pct Nullable(Decimal(38, 9)),
    goszakup_deviation_pct Nullable(Decimal(38, 9))
)
ENGINE = MergeTree
PARTITION BY year
ORDER BY (region_id, year, ref_enstru_code, id);

CREATE TABLE IF NOT EXISTS adalqarau_benchmark.joint_bidder_pairs_result
(
    participant_bin_1 String,
    participant_bin_2 String,
    joint_tender_count Int64
)
ENGINE = MergeTree
ORDER BY (participant_bin_1, participant_bin_2);
