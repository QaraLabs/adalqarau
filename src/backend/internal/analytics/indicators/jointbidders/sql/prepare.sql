-- Joint bidders: suppliers that apply to the same tenders unusually often.
--
-- This file runs once per step. It creates every table the step fills in
-- parts empty, so a retried step replaces what an earlier attempt wrote.
-- contract_months.sql fills the contract side of the membership one range of
-- contracts at a time, collusion_membership.sql the collusion window, and
-- batch.sql the monthly tables one year-month at a time: all pairs of all
-- tenders of every period do not fit in memory at once.

-- Every contract of a tender that has participants, keyed by the period it
-- counts in: its financial year and the month it was created in (0 when the
-- creation date is missing). Sorting by period lets a period read only its own
-- rows.
CREATE OR REPLACE TABLE ${build}.joint_bidders_contract_months
(
    year UInt16,
    month UInt8,
    trd_buy_id Int64,
    region_id UInt16,
    fakt_trade_name LowCardinality(String),
    trd_buy_number_anno String
)
ENGINE = MergeTree
ORDER BY (year, month, trd_buy_id);

-- The membership: per period, the tenders that have a contract in it and the
-- distinct suppliers that applied to each.
CREATE OR REPLACE TABLE ${build}.joint_bidders_tenders
(
    year UInt16,
    month UInt8,
    trd_buy_id Int64,
    members Array(String),
    -- Regions of the tender's contracts in the period, and the most frequent
    -- of them (the lowest identifier on a tie).
    regions Array(UInt16),
    tender_region_id UInt16,
    trade_methods Array(String),
    tender_numbers Array(String)
)
ENGINE = MergeTree
ORDER BY (year, month, trd_buy_id);

-- In how many tenders of the period each supplier took part.
CREATE OR REPLACE TABLE ${build}.joint_bidders_supplier_totals
(
    year UInt16,
    month UInt8,
    bin String,
    total UInt32
)
ENGINE = MergeTree
ORDER BY (year, month, bin);

-- Pairs that pass the rule, before evidence is attached. Triples are derived
-- from them. Percentages are kept in tenths of a percent as integers, so that
-- rounding and the threshold comparison are exact.
CREATE OR REPLACE TABLE ${build}.joint_bidders_pair_stats
(
    year UInt16,
    month UInt8,
    bin1 String,
    bin2 String,
    joint UInt32,
    total1 UInt32,
    total2 UInt32,
    permille1 UInt32,
    permille2 UInt32
)
ENGINE = MergeTree
ORDER BY (year, month, bin1, bin2);

CREATE OR REPLACE TABLE ${build}.joint_bidders_pairs
(
    id Int64,
    participant_bin_1 String,
    participant_bin_2 String,
    participant_name_1 String,
    participant_name_2 String,
    year UInt16,
    month UInt8,
    joint_tender_count UInt32,
    participant_1_total UInt32,
    participant_2_total UInt32,
    participant_1_percentage Float64,
    participant_2_percentage Float64,
    max_percentage Float64,
    region_id UInt16,
    joint_tender_ids Array(Int64),
    joint_tender_numbers Array(String),
    trade_methods Array(String),
    collusion_distinct_winner_count Nullable(UInt32),
    collusion_winner_switch_count Nullable(UInt32),
    collusion_distinct_customer_count Nullable(UInt32),
    collusion_single_customer Nullable(Bool),
    collusion_market_enstru_family Nullable(String),
    collusion_market_tender_count Nullable(UInt32),
    collusion_market_supplier_count Nullable(UInt32)
)
ENGINE = MergeTree
ORDER BY (year, month, participant_bin_1, participant_bin_2);

CREATE OR REPLACE TABLE ${build}.joint_bidders_triples
(
    id Int64,
    participant_bin_1 String,
    participant_bin_2 String,
    participant_bin_3 String,
    participant_name_1 String,
    participant_name_2 String,
    participant_name_3 String,
    year UInt16,
    month UInt8,
    joint_tender_count UInt32,
    participant_1_total UInt32,
    participant_2_total UInt32,
    participant_3_total UInt32,
    participant_1_percentage Float64,
    participant_2_percentage Float64,
    participant_3_percentage Float64,
    max_percentage Float64,
    region_id UInt16,
    joint_tender_ids Array(Int64),
    joint_tender_numbers Array(String),
    trade_methods Array(String),
    collusion_distinct_winner_count Nullable(UInt32),
    collusion_winner_switch_count Nullable(UInt32),
    collusion_distinct_customer_count Nullable(UInt32),
    collusion_single_customer Nullable(Bool),
    collusion_market_enstru_family Nullable(String),
    collusion_market_tender_count Nullable(UInt32),
    collusion_market_supplier_count Nullable(UInt32)
)
ENGINE = MergeTree
ORDER BY (year, month, participant_bin_1, participant_bin_2, participant_bin_3);

-- The collusion window, filled by collusion_membership.sql: its tenders with
-- their region, date, and members, what each of them buys, and in how many
-- of them each supplier took part.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_tenders
(
    trd_buy_id Int64,
    tender_region_id UInt16,
    tender_date DateTime('UTC'),
    members Array(String)
)
ENGINE = MergeTree
ORDER BY trd_buy_id;

CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_families
(
    trd_buy_id Int64,
    family String
)
ENGINE = MergeTree
ORDER BY (trd_buy_id, family);

CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_totals
(
    bin String,
    total UInt32
)
ENGINE = MergeTree
ORDER BY bin;

-- Filled by collusion_pairs.sql.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_pairs
(
    bin1 String,
    bin2 String,
    joint UInt32,
    total1 UInt32,
    total2 UInt32
)
ENGINE = MergeTree
ORDER BY (bin1, bin2)
