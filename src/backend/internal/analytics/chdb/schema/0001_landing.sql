-- Landing tables hold every distinct snapshot the source returned. Nothing is
-- updated or deleted: a contract's current state is its snapshot with the
-- greatest (last_update_date, ingested_at), and its children are the rows
-- carrying that snapshot's hash. Re-ingesting an identical snapshot collapses
-- into the stored one.
--
-- Money is Decimal(18, 2): amounts are tenge with tiyn, and indicator
-- thresholds are compared exactly. In binary floating point a contract
-- exactly 20% below its plan computes as 19.999999999999996% and is missed.

CREATE TABLE contract_snapshots (
    id Int64,
    last_update_date DateTime64(3, 'UTC'),
    snapshot_hash UInt64,
    ingested_at DateTime64(3, 'UTC'),
    root_id Int64,
    parent_id Int64,
    trd_buy_id Int64,
    trd_buy_number_anno String,
    contract_number_sys String,
    fin_year UInt16,
    region_id UInt16,
    customer_bin String,
    supplier_bin String,
    customer_legal_address String,
    supplier_legal_address String,
    contract_sum Decimal(18, 2),
    fakt_sum Decimal(18, 2),
    deleted Bool,
    ref_contract_status_id Int64,
    ref_contract_year_type_id Int64,
    ref_subject_type_id Int64,
    ref_contract_type_id Int64,
    ref_contract_cancel_id Int64,
    fakt_trade_name LowCardinality(String),
    fakt_trade_name_kk LowCardinality(String),
    ref_contract_status_name LowCardinality(String),
    ref_contract_status_name_kk LowCardinality(String),
    ref_contract_cancel_name LowCardinality(String),
    ref_contract_cancel_name_kk LowCardinality(String),
    crdate Nullable(DateTime('UTC')),
    sign_date Nullable(DateTime('UTC')),
    ec_end_date Nullable(DateTime('UTC')),
    plan_exec_date Nullable(DateTime('UTC')),
    fakt_exec_date Nullable(DateTime('UTC')),
    contract_end_date Nullable(DateTime('UTC')),
    ref_currency_code LowCardinality(String),
    exchange_rate Float64
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (id, last_update_date, snapshot_hash);

-- ordinal is the row's position in its snapshot. It keeps rows the source
-- repeats or leaves without an identifier distinct.
CREATE TABLE contract_plan_snapshots (
    contract_id Int64,
    snapshot_hash UInt64,
    ordinal UInt32,
    ingested_at DateTime64(3, 'UTC'),
    id Int64,
    rootrecord_id Int64,
    ref_trade_methods_id Int64,
    ref_enstru_code String,
    ref_units_code LowCardinality(String),
    code_gu String,
    count Float64,
    price Decimal(18, 2),
    amount Decimal(18, 2),
    sum1 Decimal(18, 2),
    prepayment Decimal(18, 2),
    ref_months_id Int64,
    ref_pln_point_status_id Int64,
    ref_subject_type_id Int64,
    ref_enstru_id Int64,
    ref_point_type_id Int64,
    ref_justification_id Int64,
    ref_amendment_agreem_type_id Int64,
    ref_amendm_agreem_justif_id Int64,
    createdin_act_id Int64,
    active_act_id Int64,
    is_active Bool,
    is_deleted Bool,
    pln_point_year UInt16,
    desc_ru String,
    extra_desc_ru String,
    desc_kk String,
    extra_desc_kk String,
    supply_date_ru String,
    date_create Nullable(DateTime('UTC')),
    timestamp Nullable(DateTime('UTC'))
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (contract_id, snapshot_hash, ordinal);

CREATE TABLE contract_act_snapshots (
    contract_id Int64,
    snapshot_hash UInt64,
    ordinal UInt32,
    ingested_at DateTime64(3, 'UTC'),
    id Int64,
    type_act Int64,
    number_act String,
    status_id Int64,
    status_name_ru LowCardinality(String),
    status_name_kk LowCardinality(String),
    is_deleted Bool,
    day_overdue Int32,
    sum_avans Decimal(18, 2),
    sum_beginning Decimal(18, 2),
    sum_fine Decimal(18, 2),
    sum_previously Decimal(18, 2),
    akt_date Nullable(DateTime('UTC')),
    approve_date Nullable(DateTime('UTC')),
    revoke_date Nullable(DateTime('UTC')),
    create_date_act Nullable(DateTime('UTC'))
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (contract_id, snapshot_hash, ordinal);

CREATE TABLE contract_payment_snapshots (
    contract_id Int64,
    snapshot_hash UInt64,
    ordinal UInt32,
    ingested_at DateTime64(3, 'UTC'),
    id Int64,
    act_id Int64,
    pay_sum Decimal(18, 2),
    currency LowCardinality(String),
    rate Float64,
    pay_date Nullable(DateTime('UTC')),
    create_date Nullable(DateTime('UTC'))
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (contract_id, snapshot_hash, ordinal);

-- A tender's current participants are the rows carrying the hash of its
-- snapshot with the greatest ingested_at. The header row exists so that a
-- tender whose participant list became empty is still represented.
CREATE TABLE tender_snapshots (
    trd_buy_id Int64,
    snapshot_hash UInt64,
    ingested_at DateTime64(3, 'UTC'),
    participant_count UInt32
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (trd_buy_id, snapshot_hash);

CREATE TABLE tender_participant_snapshots (
    trd_buy_id Int64,
    snapshot_hash UInt64,
    ordinal UInt32,
    ingested_at DateTime64(3, 'UTC'),
    id Int64,
    supplier_id Int64,
    supplier_bin String,
    supplier_name String,
    supplier_full_name String,
    date_apply Nullable(DateTime('UTC'))
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (trd_buy_id, snapshot_hash, ordinal);

-- The latest card per source identifier wins.
CREATE TABLE companies (
    bin String,
    pid Int64,
    ingested_at DateTime64(3, 'UTC'),
    name_ru String,
    full_name_ru String,
    name_kk String,
    full_name_kk String,
    email String,
    phone String,
    website String,
    country_code LowCardinality(String),
    qvazi Bool,
    customer Bool,
    organizer Bool,
    mark_national_company Bool,
    supplier Bool,
    year UInt16,
    type_supplier Int32
) ENGINE = ReplacingMergeTree(ingested_at)
ORDER BY (bin, pid);
