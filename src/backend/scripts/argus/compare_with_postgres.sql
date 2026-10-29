-- Compares a published Argus build with the PostgreSQL analytics tables the
-- API reads today, before reads are routed to Argus.
--
-- Every comparison is an aggregate: rows and the sum of one measure per table,
-- per year and region where both sides have them, and the number of natural
-- keys present on one side only. Nothing is written outside the session: the
-- results are held in temporary tables and printed at the end.
--
-- Run it after the PostgreSQL nightly refresh and the Argus build of the same
-- night have both finished. Facts synced between the two show up as small
-- differences.
--
-- Find the published build (ARGUS_CLICKHOUSE_DATABASE is the base database,
-- `argus` by default; a build lives in the database <base>_build_<build_id>):
--
--   docker compose exec -T clickhouse clickhouse-client \
--     --user argus --password "$ARGUS_CLICKHOUSE_PASSWORD" --database argus \
--     -q "SELECT build_id FROM builds FINAL WHERE status = 'published'
--         ORDER BY published_at DESC, build_id DESC LIMIT 1"
--
-- Then compare it:
--
--   docker compose exec -T clickhouse clickhouse-client \
--     --user argus --password "$ARGUS_CLICKHOUSE_PASSWORD" --database argus \
--     --param_pg_addr=db:5432 --param_pg_db="$DB_NAME" \
--     --param_pg_user="$DB_USER" --param_pg_password="$DB_PASSWORD" \
--     --param_build=argus_build_<build_id> \
--     --multiquery --ignore-error --format PrettyCompactNoEscapesMonoBlock \
--     < src/backend/scripts/argus/compare_with_postgres.sql
--
-- Parameters:
--   pg_addr, pg_db, pg_user, pg_password  PostgreSQL, as for the backfill.
--   build                                 The build database to compare.
-- --database must be the base database: the score history is read from it.
-- --ignore-error lets the other checks finish when one fails; its error is
-- printed, and its table reports `no rows` below. ClickHouse cannot read an
-- empty PostgreSQL relation that has array columns ("relation containing
-- arrays cannot be empty"); such a table also reports `no rows`.
--
-- Output, four result sets, each with a `module` column (the Argus module, as
-- named in ARGUS_READ_MODULES) and a `tbl` column (the Argus table):
--   1. totals: rows and the measure on each side, per table, with its status.
--   2. groups: the (year, region_id, detail) groups whose rows, measure, or
--      checksum differ, at most 50 per table. NULL means the table is not
--      grouped by that column. detail is a key part for tables compared row by
--      row, such as the indicator or the month.
--   3. keys: natural keys present only in PostgreSQL or only in Argus.
--   4. summary: one line per module, `ok` or `differs`, with the tables that
--      differ and the known differences that apply to them.
-- `known` lists the numbers below that explain an expected difference; a
-- difference in a table with no number, or larger than its number explains,
-- needs investigating. A table with no rows on either side, or whose check
-- failed, reports `no rows`.
--
-- Measures: money is rounded to tiyn on both sides and compared exactly
-- (Argus serves money as Float64 converted from Decimal(18, 2); PostgreSQL
-- computes some amounts in float). Counts and scores are integers and also
-- compared exactly. checksum is an order-free hash of the other compared
-- columns, for the small projections and the company tables; 0 where not
-- computed.
--
-- PostgreSQL rows the API does not read are left out: indicator rows with
-- hidden = true (they are replaced signals, kept only because PostgreSQL
-- updates in place), and scores of algorithm versions before 2.
--
-- Known differences:
--   1. A company's risk score at exactly .5: PostgreSQL truncates down, Argus
--      rounds half up (company_risk checksums).
--   2. PostgreSQL keeps score history for 90 days only, so its history and
--      trends cover fewer months and fewer contracts.
--   3. PostgreSQL's yearly company counts and its company search leave out
--      nine standalone indicators (seasonal_year_end_spike,
--      duplicate_plan_costs, unit_quantity_anomalies,
--      direct_award_concentration, repeated_need, multi_supplier_fragmentation,
--      payment_without_act, shared_supplier_contacts, anomalous_prepayment).
--      The yearly counts are compared on the eight indicators both count.
--   4. PostgreSQL counts the empty BIN as a company. Its company tables are
--      read without the empty BIN here, so this difference is removed, not
--      shown.
--   5. PostgreSQL takes years and months of instants in UTC, Argus in
--      Asia/Almaty. Stored fin_year columns are the same on both sides; the
--      year or month of a date (contract fragmentation, multi-supplier
--      fragmentation, joint bidders, risk trends) and the year range of the
--      projections can differ near midnight of a month or year boundary.
--   6. Item and supplier display names may differ; names are not compared.
--   7. PostgreSQL serial row ids do not exist in Argus (Argus ids are hashes
--      of the natural key). Keys are natural keys; tables whose only key is a
--      PostgreSQL serial id are compared by groups only.
--   8. PostgreSQL counts joint-bidder triples by contract-region rows, not by
--      tenders.
-- Seven indicators do not exclude deleted contracts in PostgreSQL (sum
-- increase, fragmentation, shared contacts, prepayment, seasonal spike,
-- duplicates, unit quantity). Argus copies that, so no adjustment is made.
--
-- Memory: each statement streams both sides into an aggregation. Group keys
-- are a few thousand (year, region) pairs; key checks hold one entry per key
-- and spill to disk past half the memory limit, like the server profile in
-- clickhouse/users.d/argus.xml. The two joins (scores with their contracts,
-- company cards with their counts) build the smaller side and spill too.
-- Each table is read once for its groups and once for its keys.

SET max_memory_usage = 1610612736;
SET max_bytes_ratio_before_external_group_by = 0.5;
SET max_bytes_ratio_before_external_sort = 0.5;
SET max_threads = 2;
SET join_algorithm = 'grace_hash';
SET grace_hash_join_initial_buckets = 16;
SET max_bytes_in_join = 268435456;

-- What each compared table is, in output order.
CREATE TEMPORARY TABLE compare_tables
(
    ordinal UInt16,
    module String,
    tbl String,
    pg_source String,
    measure String,
    known String
);

-- Rows, measure, and checksum per side and group.
CREATE TEMPORARY TABLE compare_groups
(
    module String,
    tbl String,
    side String,
    year Nullable(Int32),
    region_id Nullable(Int32),
    detail String,
    rows UInt64,
    total Decimal(38, 6),
    checksum UInt64
);

-- Natural keys present on one side only.
CREATE TEMPORARY TABLE compare_keys
(
    module String,
    tbl String,
    key String,
    only_pg UInt64,
    only_argus UInt64
);

INSERT INTO compare_tables VALUES
    (1, 'super_dumping', 'super_dumping', 'indicators.super_dumping', 'total_contract_sum', ''),
    (2, 'minimal_dumping', 'minimal_dumping', 'indicators.minimal_dumping', 'total_contract_sum', ''),
    (3, 'accelerated_payments', 'accelerated_payments', 'indicators.accelerated_payments', 'pay_sum', ''),
    (4, 'contract_sum_increase', 'contract_sum_increase', 'indicators.contract_sum_increase', 'last_contract_sum', ''),
    (5, 'contract_sum_increase', 'contract_sum_increase_contracts', 'indicators.contract_sum_increase_contracts', 'contract_sum', ''),
    (6, 'partnership_intensity', 'partnership_intensity', 'partnerships.partnership_intensity_years', 'count', ''),
    (7, 'contract_fragmentation', 'contract_fragmentation', 'indicators.contract_fragmentation', 'total_sum', '5'),
    (8, 'direct_award_concentration', 'direct_award_concentration', 'indicators.direct_award_concentration', 'direct_amount', ''),
    (9, 'repeated_need', 'repeated_need', 'indicators.repeated_need', 'allocated_sum', ''),
    (10, 'multi_supplier_fragmentation', 'multi_supplier_fragmentation', 'indicators.multi_supplier_fragmentation', 'total_sum', '5'),
    (11, 'payment_without_act', 'payment_without_act', 'indicators.payment_without_act', 'paid_sum', ''),
    (12, 'shared_supplier_contacts', 'shared_supplier_contacts', 'indicators.shared_supplier_contacts', 'group_size', ''),
    (13, 'shared_supplier_contacts', 'shared_supplier_contact_dimensions', 'indicators.shared_supplier_contact_dimensions', '-', '7'),
    (14, 'anomalous_prepayment', 'anomalous_prepayment', 'indicators.anomalous_prepayment', 'plan_amount', ''),
    (15, 'seasonal_year_end_spike', 'seasonal_year_end_spike', 'indicators.seasonal_year_end_spike', 'total_sum', ''),
    (16, 'duplicate_plan_costs', 'duplicate_plan_costs', 'indicators.duplicate_plan_costs', 'duplicate_sum', ''),
    (17, 'unit_quantity_anomalies', 'unit_quantity_anomalies', 'indicators.unit_quantity_anomalies', 'amount', ''),
    (18, 'anomalous_prices', 'anomalous_prices', 'indicators.anomalous_prices', 'actual_price', ''),
    (19, 'joint_bidders', 'joint_bidders_pairs', 'partnerships.joint_bidders_2_active', 'joint_tender_count', '5'),
    (20, 'joint_bidders', 'joint_bidders_triples', 'partnerships.joint_bidders_3_active', 'joint_tender_count', '5, 8'),
    (21, 'joint_bidders', 'joint_bidders_collusion', 'partnerships.joint_bidders_collusion_active', 'joint_tender_count', ''),
    (22, 'suspicious_contracts', 'suspicious_contracts', 'suspicious_contract_scores', 'score', ''),
    (23, 'suspicious_contracts', 'suspicious_contract_score_history', 'suspicious_contract_score_history', 'latest score', '2'),
    (24, 'indicator_counts', 'indicator_counts_by_year', 'analytics_indicators_by_year', 'signal_count', '5'),
    (25, 'indicator_counts', 'indicator_counts_by_region', 'analytics_indicators_by_region', 'signal_count', '5'),
    (26, 'company_indicator_counts', 'company_indicator_counts', 'analytics_company_indicator_counts', 'total_count', '4'),
    (27, 'company_indicator_counts', 'company_indicator_yearly_counts', 'analytics_company_indicator_yearly_counts', 'eight-indicator count', '3, 4'),
    (28, 'company_indicator_counts', 'company_indicator_signals', 'analytics_company_regional_signals', '-', '7, 8'),
    (29, 'company_risk', 'company_risk', 'mv_company_risk, analytics_company_risk_yearly', 'suspicious_contracts_count', '1'),
    (30, 'company_risk', 'company_risk_trend', 'mv_company_risk_trend', 'contracts_count', '1, 2, 5'),
    (31, 'company_risk', 'company_regional_risk', 'analytics_company_regional_risk', 'score_sum', ''),
    (32, 'company_risk', 'company_regional_risk_trend', 'analytics_company_regional_risk_history', 'score_sum', '2, 5'),
    (33, 'company_search', 'company_search', 'company + analytics_company_indicator_counts', 'total_count', '3, 4'),
    (34, 'market_stats', 'market_stats', 'analytics_market_stats', 'contract_count', '5'),
    (35, 'market_stats', 'regional_trends', 'analytics_regional_trends', 'contracts_count', '5'),
    (36, 'tender_competition', 'tender_competition', 'analytics_tender_competition', 'total_tenders', '5'),
    (37, 'tender_competition', 'participant_distribution', 'analytics_participant_distribution', 'tender_count', '5'),
    (38, 'partnership_by_trade_method', 'partnership_by_trade_method', 'analytics_partnership_by_trade_method', 'pair_count', '5');

-- ---------------------------------------------------------------------------
-- Indicators. Rows of an indicator are signals; PostgreSQL rows with
-- hidden = true are not read by the API.
-- ---------------------------------------------------------------------------

-- super_dumping: one row per root contract, keyed by the contract id on both
-- sides (PostgreSQL's id is the contract id, not a serial).
INSERT INTO compare_groups
SELECT 'super_dumping', 'super_dumping', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(total_contract_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'super_dumping', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(total_contract_sum, 6), 2)
    FROM {build:Identifier}.super_dumping
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'super_dumping', 'super_dumping', 'id (contract)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'super_dumping', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT id, toUInt8(2) FROM {build:Identifier}.super_dumping
    )
    GROUP BY key
);

-- minimal_dumping: as super_dumping.
INSERT INTO compare_groups
SELECT 'minimal_dumping', 'minimal_dumping', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(total_contract_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'minimal_dumping', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(total_contract_sum, 6), 2)
    FROM {build:Identifier}.minimal_dumping
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'minimal_dumping', 'minimal_dumping', 'id (contract)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'minimal_dumping', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT id, toUInt8(2) FROM {build:Identifier}.minimal_dumping
    )
    GROUP BY key
);

-- accelerated_payments: one row per contract, keyed by the contract id.
INSERT INTO compare_groups
SELECT 'accelerated_payments', 'accelerated_payments', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(pay_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'accelerated_payments', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(pay_sum, 6), 2)
    FROM {build:Identifier}.accelerated_payments
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'accelerated_payments', 'accelerated_payments', 'id (contract)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'accelerated_payments', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT id, toUInt8(2) FROM {build:Identifier}.accelerated_payments
    )
    GROUP BY key
);

-- contract_sum_increase: one row per chain, keyed by its last and first
-- contract.
INSERT INTO compare_groups
SELECT 'contract_sum_increase', 'contract_sum_increase', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(coalesce(last_contract_sum, 0), 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_sum_increase', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(last_contract_sum, 6), 2)
    FROM {build:Identifier}.contract_sum_increase
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'contract_sum_increase', 'contract_sum_increase', '(last_id, first_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(last_id), toInt64(first_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_sum_increase', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (last_id, first_id), toUInt8(2) FROM {build:Identifier}.contract_sum_increase
    )
    GROUP BY key
);

-- The contracts of each chain. PostgreSQL stores no region with them, so they
-- are grouped by financial year only.
INSERT INTO compare_groups
SELECT 'contract_sum_increase', 'contract_sum_increase_contracts', side, year, NULL, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, round(toDecimal128(contract_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_sum_increase_contracts', {pg_user:String}, {pg_password:String}, 'indicators')
    UNION ALL
    SELECT 'argus', toInt32(fin_year), round(toDecimal128(contract_sum, 6), 2)
    FROM {build:Identifier}.contract_sum_increase_contracts
)
GROUP BY side, year;

INSERT INTO compare_keys
SELECT 'contract_sum_increase', 'contract_sum_increase_contracts', '(root_id, contract_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(root_id), toInt64(contract_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_sum_increase_contracts', {pg_user:String}, {pg_password:String}, 'indicators')
        UNION ALL
        SELECT (root_id, contract_id), toUInt8(2) FROM {build:Identifier}.contract_sum_increase_contracts
    )
    GROUP BY key
);

-- partnership_intensity: one row per customer, supplier, and financial year.
INSERT INTO compare_groups
SELECT 'partnership_intensity', 'partnership_intensity', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        toDecimal128(coalesce(count, 0), 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'partnership_intensity_years', {pg_user:String}, {pg_password:String}, 'partnerships')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toDecimal128(count, 6)
    FROM {build:Identifier}.partnership_intensity
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'partnership_intensity', 'partnership_intensity', '(customer_bin, supplier_bin, year)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (customer_bin, supplier_bin, toInt32(year)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'partnership_intensity_years', {pg_user:String}, {pg_password:String}, 'partnerships')
        WHERE hidden = false
        UNION ALL
        SELECT (customer_bin, supplier_bin, toInt32(year)), toUInt8(2) FROM {build:Identifier}.partnership_intensity
    )
    GROUP BY key
);

-- contract_fragmentation: keyed by PostgreSQL's unique constraint, which
-- Argus hashes into its id. year and the month range come from dates
-- (difference 5).
INSERT INTO compare_groups
SELECT 'contract_fragmentation', 'contract_fragmentation', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(total_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_fragmentation', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(total_sum, 6), 2)
    FROM {build:Identifier}.contract_fragmentation
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'contract_fragmentation', 'contract_fragmentation',
    '(customer, supplier, enstru, region, year, month_start, month_end, trade name)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (customer_bin, supplier_bin, ref_enstru_code, toInt32(region_id), toInt32(year),
                toInt32(month_start), toInt32(month_end), fakt_trade_name) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'contract_fragmentation', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (customer_bin, supplier_bin, ref_enstru_code, toInt32(region_id), toInt32(year),
                toInt32(month_start), toInt32(month_end), fakt_trade_name), toUInt8(2)
        FROM {build:Identifier}.contract_fragmentation
    )
    GROUP BY key
);

-- direct_award_concentration: PostgreSQL has no region column (a signal can
-- span regions), so it is grouped by financial year only.
INSERT INTO compare_groups
SELECT 'direct_award_concentration', 'direct_award_concentration', side, year, NULL, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, round(toDecimal128(direct_amount, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'direct_award_concentration', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(fin_year), round(toDecimal128(direct_amount, 6), 2)
    FROM {build:Identifier}.direct_award_concentration
)
GROUP BY side, year;

INSERT INTO compare_keys
SELECT 'direct_award_concentration', 'direct_award_concentration', 'evidence_key', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT evidence_key AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'direct_award_concentration', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT evidence_key, toUInt8(2) FROM {build:Identifier}.direct_award_concentration
    )
    GROUP BY key
);

-- repeated_need.
INSERT INTO compare_groups
SELECT 'repeated_need', 'repeated_need', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(allocated_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'repeated_need', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(allocated_sum, 6), 2)
    FROM {build:Identifier}.repeated_need
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'repeated_need', 'repeated_need', 'evidence_key', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT evidence_key AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'repeated_need', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT evidence_key, toUInt8(2) FROM {build:Identifier}.repeated_need
    )
    GROUP BY key
);

-- multi_supplier_fragmentation: year is the year of the window's last day
-- (difference 5).
INSERT INTO compare_groups
SELECT 'multi_supplier_fragmentation', 'multi_supplier_fragmentation', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(total_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'multi_supplier_fragmentation', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(total_sum, 6), 2)
    FROM {build:Identifier}.multi_supplier_fragmentation
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'multi_supplier_fragmentation', 'multi_supplier_fragmentation', 'evidence_key', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT evidence_key AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'multi_supplier_fragmentation', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT evidence_key, toUInt8(2) FROM {build:Identifier}.multi_supplier_fragmentation
    )
    GROUP BY key
);

-- payment_without_act: one row per contract.
INSERT INTO compare_groups
SELECT 'payment_without_act', 'payment_without_act', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(paid_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'payment_without_act', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(paid_sum, 6), 2)
    FROM {build:Identifier}.payment_without_act
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'payment_without_act', 'payment_without_act', 'contract_id', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(contract_id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'payment_without_act', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT contract_id, toUInt8(2) FROM {build:Identifier}.payment_without_act
    )
    GROUP BY key
);

-- shared_supplier_contacts: a signal has no year or region of its own.
INSERT INTO compare_groups
SELECT 'shared_supplier_contacts', 'shared_supplier_contacts', side, NULL, NULL, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toDecimal128(group_size, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'shared_supplier_contacts', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toDecimal128(group_size, 6)
    FROM {build:Identifier}.shared_supplier_contacts
)
GROUP BY side;

INSERT INTO compare_keys
SELECT 'shared_supplier_contacts', 'shared_supplier_contacts', 'evidence_key', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT evidence_key AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'shared_supplier_contacts', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT evidence_key, toUInt8(2) FROM {build:Identifier}.shared_supplier_contacts
    )
    GROUP BY key
);

-- The years and regions of each signal. PostgreSQL keys them by the serial id
-- of the signal (difference 7), so only the rows per year and region are
-- compared. The serial id is used within PostgreSQL only, to keep the
-- dimensions of signals the API reads.
INSERT INTO compare_groups
SELECT 'shared_supplier_contacts', 'shared_supplier_contact_dimensions', side, year, region_id, '', count(), 0, 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'shared_supplier_contact_dimensions', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE signal_id IN (
        SELECT id
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'shared_supplier_contacts', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
    )
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id)
    FROM {build:Identifier}.shared_supplier_contact_dimensions
)
GROUP BY side, year, region_id;

-- anomalous_prepayment: one row per planned item.
INSERT INTO compare_groups
SELECT 'anomalous_prepayment', 'anomalous_prepayment', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(plan_amount, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'anomalous_prepayment', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(plan_amount, 6), 2)
    FROM {build:Identifier}.anomalous_prepayment
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'anomalous_prepayment', 'anomalous_prepayment', '(contract_id, contract_plan_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(contract_id), toInt64(contract_plan_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'anomalous_prepayment', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (contract_id, contract_plan_id), toUInt8(2) FROM {build:Identifier}.anomalous_prepayment
    )
    GROUP BY key
);

-- seasonal_year_end_spike.
INSERT INTO compare_groups
SELECT 'seasonal_year_end_spike', 'seasonal_year_end_spike', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(total_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'seasonal_year_end_spike', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(total_sum, 6), 2)
    FROM {build:Identifier}.seasonal_year_end_spike
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'seasonal_year_end_spike', 'seasonal_year_end_spike', 'evidence_key', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT evidence_key AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'seasonal_year_end_spike', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT evidence_key, toUInt8(2) FROM {build:Identifier}.seasonal_year_end_spike
    )
    GROUP BY key
);

-- duplicate_plan_costs: PostgreSQL's evidence_key is its own hash, which Argus
-- does not have. Argus keys a group by its contract and the least planned
-- item of the group; PostgreSQL lists a group's items in its evidence ordered
-- by contract and item, so its first item is that key.
INSERT INTO compare_groups
SELECT 'duplicate_plan_costs', 'duplicate_plan_costs', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(duplicate_sum, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'duplicate_plan_costs', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(duplicate_sum, 6), 2)
    FROM {build:Identifier}.duplicate_plan_costs
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'duplicate_plan_costs', 'duplicate_plan_costs', '(contract_id, group_plan_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (JSONExtractInt(evidence, 1, 'contract_id'), JSONExtractInt(evidence, 1, 'contract_plan_id')) AS key,
            toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'duplicate_plan_costs', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (contract_id, group_plan_id), toUInt8(2) FROM {build:Identifier}.duplicate_plan_costs
    )
    GROUP BY key
);

-- unit_quantity_anomalies: one row per planned item.
INSERT INTO compare_groups
SELECT 'unit_quantity_anomalies', 'unit_quantity_anomalies', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(amount, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'unit_quantity_anomalies', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(amount, 6), 2)
    FROM {build:Identifier}.unit_quantity_anomalies
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'unit_quantity_anomalies', 'unit_quantity_anomalies', '(contract_id, contract_plan_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(contract_id), toInt64(contract_plan_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'unit_quantity_anomalies', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (contract_id, contract_plan_id), toUInt8(2) FROM {build:Identifier}.unit_quantity_anomalies
    )
    GROUP BY key
);

-- anomalous_prices: one row per planned item; actual_price is the item's
-- planned price.
INSERT INTO compare_groups
SELECT 'anomalous_prices', 'anomalous_prices', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        round(toDecimal128(actual_price, 6), 2) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'anomalous_prices', {pg_user:String}, {pg_password:String}, 'indicators')
    WHERE hidden = false
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), round(toDecimal128(actual_price, 6), 2)
    FROM {build:Identifier}.anomalous_prices
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'anomalous_prices', 'anomalous_prices', '(contract_id, contract_plan_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(contract_id), toInt64(contract_plan_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'anomalous_prices', {pg_user:String}, {pg_password:String}, 'indicators')
        WHERE hidden = false
        UNION ALL
        SELECT (contract_id, contract_plan_id), toUInt8(2) FROM {build:Identifier}.anomalous_prices
    )
    GROUP BY key
);

-- joint_bidders: PostgreSQL serves the rows of the active generation through
-- its *_active views. month is the month of the contract's creation
-- (difference 5).
INSERT INTO compare_groups
SELECT 'joint_bidders', 'joint_bidders_pairs', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        toDecimal128(joint_tender_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_2_active', {pg_user:String}, {pg_password:String}, 'partnerships')
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toDecimal128(joint_tender_count, 6)
    FROM {build:Identifier}.joint_bidders_pairs
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'joint_bidders', 'joint_bidders_pairs', '(year, month, bin_1, bin_2)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt32(year), toInt32(month), participant_bin_1, participant_bin_2) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_2_active', {pg_user:String}, {pg_password:String}, 'partnerships')
        UNION ALL
        SELECT (toInt32(year), toInt32(month), participant_bin_1, participant_bin_2), toUInt8(2)
        FROM {build:Identifier}.joint_bidders_pairs
    )
    GROUP BY key
);

-- Triples: PostgreSQL's counts are per contract-region row (difference 8).
INSERT INTO compare_groups
SELECT 'joint_bidders', 'joint_bidders_triples', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        toDecimal128(joint_tender_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_3_active', {pg_user:String}, {pg_password:String}, 'partnerships')
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toDecimal128(joint_tender_count, 6)
    FROM {build:Identifier}.joint_bidders_triples
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'joint_bidders', 'joint_bidders_triples', '(year, month, bin_1, bin_2, bin_3)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt32(year), toInt32(month), participant_bin_1, participant_bin_2, participant_bin_3) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_3_active', {pg_user:String}, {pg_password:String}, 'partnerships')
        UNION ALL
        SELECT (toInt32(year), toInt32(month), participant_bin_1, participant_bin_2, participant_bin_3), toUInt8(2)
        FROM {build:Identifier}.joint_bidders_triples
    )
    GROUP BY key
);

-- Collusion groups of the twelve-month window: national, one row per group.
-- participant_bin_3 is empty for pairs on both sides.
INSERT INTO compare_groups
SELECT 'joint_bidders', 'joint_bidders_collusion', side, NULL, NULL, detail, count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, concat('participants=', toString(participant_count)) AS detail,
        toDecimal128(joint_tender_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_collusion_active', {pg_user:String}, {pg_password:String}, 'partnerships')
    UNION ALL
    SELECT 'argus', concat('participants=', toString(participant_count)), toDecimal128(joint_tender_count, 6)
    FROM {build:Identifier}.joint_bidders_collusion
)
GROUP BY side, detail;

INSERT INTO compare_keys
SELECT 'joint_bidders', 'joint_bidders_collusion', '(participant_count, bin_1, bin_2, bin_3)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (toInt64(participant_count), participant_bin_1, participant_bin_2, participant_bin_3) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'joint_bidders_collusion_active', {pg_user:String}, {pg_password:String}, 'partnerships')
        UNION ALL
        SELECT (toInt64(participant_count), participant_bin_1, participant_bin_2, participant_bin_3), toUInt8(2)
        FROM {build:Identifier}.joint_bidders_collusion
    )
    GROUP BY key
);

-- ---------------------------------------------------------------------------
-- Scoring.
-- ---------------------------------------------------------------------------

-- suspicious_contracts: current scores of algorithm version 2, one per
-- contract. PostgreSQL stores no year or region with a score; both come from
-- the build's frozen contracts, the same facts the Argus rows carry. The join
-- holds the PostgreSQL scores; a score whose contract is not in the build is
-- grouped under year 0 and region 0.
INSERT INTO compare_groups
SELECT 'suspicious_contracts', 'suspicious_contracts', side, year, region_id, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(c.fin_year) AS year, toInt32(c.region_id) AS region_id,
        toDecimal128(s.score, 6) AS amount
    FROM {build:Identifier}.contracts AS c
    RIGHT JOIN (
        SELECT contract_id, score
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'suspicious_contract_scores', {pg_user:String}, {pg_password:String})
        WHERE algorithm_version = 2
    ) AS s ON c.id = s.contract_id
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toDecimal128(score, 6)
    FROM {build:Identifier}.suspicious_contracts
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'suspicious_contracts', 'suspicious_contracts', 'contract_id', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(contract_id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'suspicious_contract_scores', {pg_user:String}, {pg_password:String})
        WHERE algorithm_version = 2
        UNION ALL
        SELECT id, toUInt8(2) FROM {build:Identifier}.suspicious_contracts
    )
    GROUP BY key
);

-- Score history: the latest version-2 score of each contract with a history.
-- Argus keeps every build's changes in the base database; PostgreSQL keeps 90
-- days (difference 2), so contracts unchanged for longer are missing there.
INSERT INTO compare_groups
SELECT 'suspicious_contracts', 'suspicious_contract_score_history', side, NULL, NULL, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toDecimal128(argMax(score, (calculated_at, id)), 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'suspicious_contract_score_history', {pg_user:String}, {pg_password:String})
    WHERE algorithm_version = 2
    GROUP BY contract_id
    UNION ALL
    SELECT 'argus', toDecimal128(argMax(score, calculated_at), 6)
    FROM suspicious_contract_score_history
    WHERE algorithm_version = 2
    GROUP BY contract_id
)
GROUP BY side;

INSERT INTO compare_keys
SELECT 'suspicious_contracts', 'suspicious_contract_score_history', 'contract_id', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT toInt64(contract_id) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'suspicious_contract_score_history', {pg_user:String}, {pg_password:String})
        WHERE algorithm_version = 2
        UNION ALL
        SELECT contract_id, toUInt8(2)
        FROM suspicious_contract_score_history
        WHERE algorithm_version = 2
    )
    GROUP BY key
);

-- ---------------------------------------------------------------------------
-- Projections of indicators. These tables are small and compared row by row:
-- each row is a group, with the indicator in detail.
-- ---------------------------------------------------------------------------

-- Signals per indicator and year. PostgreSQL may keep rows with a count of
-- zero; Argus has no such rows.
INSERT INTO compare_groups
SELECT 'indicator_counts', 'indicator_counts_by_year', side, year, NULL, detail, count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, indicator AS detail, toDecimal128(pending_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_indicators_by_year', {pg_user:String}, {pg_password:String})
    WHERE pending_count > 0
    UNION ALL
    SELECT 'argus', toInt32(year), toString(indicator), toDecimal128(signal_count, 6)
    FROM {build:Identifier}.indicator_counts_by_year
)
GROUP BY side, year, detail;

INSERT INTO compare_groups
SELECT 'indicator_counts', 'indicator_counts_by_region', side, year, region_id, detail, count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, toInt32(region_id) AS region_id, indicator AS detail,
        toDecimal128(pending_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_indicators_by_region', {pg_user:String}, {pg_password:String})
    WHERE pending_count > 0
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toString(indicator), toDecimal128(signal_count, 6)
    FROM {build:Identifier}.indicator_counts_by_region
)
GROUP BY side, year, region_id, detail;

-- Signals per company. The empty BIN is left out of PostgreSQL (difference 4).
-- checksum covers every per-indicator count.
INSERT INTO compare_groups
SELECT 'company_indicator_counts', 'company_indicator_counts', side, NULL, NULL, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toDecimal128(total_count, 6) AS amount,
        cityHash64(bin, toInt64(contract_sum_increase), toInt64(partnership_intensity), toInt64(accelerated_payments),
            toInt64(super_dumping), toInt64(minimal_dumping), toInt64(joint_bidders), toInt64(joint_bidders_pairs),
            toInt64(joint_bidders_triples), toInt64(anomalous_prices), toInt64(contract_fragmentation),
            toInt64(seasonal_year_end_spike), toInt64(duplicate_plan_costs), toInt64(unit_quantity_anomalies),
            toInt64(direct_award_concentration), toInt64(repeated_need), toInt64(multi_supplier_fragmentation),
            toInt64(payment_without_act), toInt64(shared_supplier_contacts), toInt64(anomalous_prepayment)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_counts', {pg_user:String}, {pg_password:String})
    WHERE bin != ''
    UNION ALL
    SELECT 'argus', toDecimal128(total_count, 6),
        cityHash64(bin, toInt64(contract_sum_increase), toInt64(partnership_intensity), toInt64(accelerated_payments),
            toInt64(super_dumping), toInt64(minimal_dumping), toInt64(joint_bidders), toInt64(joint_bidders_pairs),
            toInt64(joint_bidders_triples), toInt64(anomalous_prices), toInt64(contract_fragmentation),
            toInt64(seasonal_year_end_spike), toInt64(duplicate_plan_costs), toInt64(unit_quantity_anomalies),
            toInt64(direct_award_concentration), toInt64(repeated_need), toInt64(multi_supplier_fragmentation),
            toInt64(payment_without_act), toInt64(shared_supplier_contacts), toInt64(anomalous_prepayment))
    FROM {build:Identifier}.company_indicator_counts
)
GROUP BY side;

INSERT INTO compare_keys
SELECT 'company_indicator_counts', 'company_indicator_counts', 'bin', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT bin AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_counts', {pg_user:String}, {pg_password:String})
        WHERE bin != ''
        UNION ALL
        SELECT bin, toUInt8(2) FROM {build:Identifier}.company_indicator_counts
    )
    GROUP BY key
);

-- Signals per company and year. PostgreSQL's yearly table counts only the
-- eight indicators below (difference 3), so both sides are compared on their
-- sum and on the companies with at least one of them. joint_bidders already
-- holds pairs and triples.
INSERT INTO compare_groups
SELECT 'company_indicator_counts', 'company_indicator_yearly_counts', side, year, NULL, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year,
        toDecimal128(contract_sum_increase + partnership_intensity + accelerated_payments + super_dumping
            + minimal_dumping + joint_bidders + anomalous_prices + contract_fragmentation, 6) AS amount,
        cityHash64(bin, toInt32(year), toInt64(contract_sum_increase), toInt64(partnership_intensity),
            toInt64(accelerated_payments), toInt64(super_dumping), toInt64(minimal_dumping), toInt64(joint_bidders),
            toInt64(anomalous_prices), toInt64(contract_fragmentation)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_yearly_counts', {pg_user:String}, {pg_password:String})
    WHERE bin != ''
    UNION ALL
    SELECT 'argus', toInt32(year),
        toDecimal128(contract_sum_increase + partnership_intensity + accelerated_payments + super_dumping
            + minimal_dumping + joint_bidders + anomalous_prices + contract_fragmentation, 6),
        cityHash64(bin, toInt32(year), toInt64(contract_sum_increase), toInt64(partnership_intensity),
            toInt64(accelerated_payments), toInt64(super_dumping), toInt64(minimal_dumping), toInt64(joint_bidders),
            toInt64(anomalous_prices), toInt64(contract_fragmentation))
    FROM {build:Identifier}.company_indicator_yearly_counts
)
WHERE amount > 0
GROUP BY side, year;

INSERT INTO compare_keys
SELECT 'company_indicator_counts', 'company_indicator_yearly_counts', '(bin, year)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (bin, toInt32(year)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_yearly_counts', {pg_user:String}, {pg_password:String})
        WHERE bin != ''
            AND contract_sum_increase + partnership_intensity + accelerated_payments + super_dumping
                + minimal_dumping + joint_bidders + anomalous_prices + contract_fragmentation > 0
        UNION ALL
        SELECT (bin, toInt32(year)), toUInt8(2)
        FROM {build:Identifier}.company_indicator_yearly_counts
        WHERE contract_sum_increase + partnership_intensity + accelerated_payments + super_dumping
            + minimal_dumping + joint_bidders + anomalous_prices + contract_fragmentation > 0
    )
    GROUP BY key
);

-- Each company's signals with their year and region. signal_id is a
-- PostgreSQL serial id for most indicators (difference 7), so rows are
-- compared per indicator, year, and region only.
INSERT INTO compare_groups
SELECT 'company_indicator_counts', 'company_indicator_signals', side, year, region_id, detail, count(), 0, 0
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id, indicator AS detail
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_regional_signals', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toString(indicator)
    FROM {build:Identifier}.company_indicator_signals
)
GROUP BY side, year, region_id, detail;

-- ---------------------------------------------------------------------------
-- Company risk. checksum covers the risk score and the per-level counts, so a
-- score at exactly .5 (difference 1) changes it.
-- ---------------------------------------------------------------------------

-- Argus year 0 is every financial year together, PostgreSQL's
-- mv_company_risk; other years are analytics_company_risk_yearly.
INSERT INTO compare_groups
SELECT 'company_risk', 'company_risk', side, year, NULL, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(0) AS year, toDecimal128(suspicious_contracts_count, 6) AS amount,
        cityHash64(company_bin, toInt32(0), toInt64(risk_score), toInt64(high_risk_contracts_count),
            toInt64(medium_risk_contracts_count), toInt64(low_risk_contracts_count)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'mv_company_risk', {pg_user:String}, {pg_password:String})
    WHERE company_bin != ''
    UNION ALL
    SELECT 'pg', toInt32(year), toDecimal128(suspicious_contracts_count, 6),
        cityHash64(bin, toInt32(year), toInt64(risk_score), toInt64(high_risk_contracts_count),
            toInt64(medium_risk_contracts_count), toInt64(low_risk_contracts_count))
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_risk_yearly', {pg_user:String}, {pg_password:String})
    WHERE bin != ''
    UNION ALL
    SELECT 'argus', toInt32(year), toDecimal128(suspicious_contracts_count, 6),
        cityHash64(bin, toInt32(year), toInt64(risk_score), toInt64(high_risk_contracts_count),
            toInt64(medium_risk_contracts_count), toInt64(low_risk_contracts_count))
    FROM {build:Identifier}.company_risk
)
GROUP BY side, year;

INSERT INTO compare_keys
SELECT 'company_risk', 'company_risk', '(bin, year)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (company_bin, toInt32(0)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'mv_company_risk', {pg_user:String}, {pg_password:String})
        WHERE company_bin != ''
        UNION ALL
        SELECT (bin, toInt32(year)), toUInt8(1)
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_risk_yearly', {pg_user:String}, {pg_password:String})
        WHERE bin != ''
        UNION ALL
        SELECT (bin, toInt32(year)), toUInt8(2) FROM {build:Identifier}.company_risk
    )
    GROUP BY key
);

-- The national trend: Argus year 0, months as YYYY-MM in Asia/Almaty;
-- PostgreSQL's months are UTC (difference 5). Argus covers the six months up
-- to its build; PostgreSQL is read for the same months, and has fewer of them
-- where its history was cut (difference 2).
INSERT INTO compare_groups
SELECT 'company_risk', 'company_risk_trend', side, NULL, NULL, detail, count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, period AS detail, toDecimal128(contracts_count, 6) AS amount,
        cityHash64(company_bin, period, toInt64(risk_score)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'mv_company_risk_trend', {pg_user:String}, {pg_password:String})
    WHERE company_bin != ''
        AND period IN (
            SELECT DISTINCT formatDateTime(toTimeZone(period, 'Asia/Almaty'), '%Y-%m')
            FROM {build:Identifier}.company_risk_trend
            WHERE year = 0
        )
    UNION ALL
    SELECT 'argus', formatDateTime(toTimeZone(period, 'Asia/Almaty'), '%Y-%m') AS month, toDecimal128(contracts_count, 6),
        cityHash64(bin, month, toInt64(risk_score))
    FROM {build:Identifier}.company_risk_trend
    WHERE year = 0
)
GROUP BY side, detail;

-- Per region and financial year. Argus year 0 (every year together) has no
-- PostgreSQL counterpart, and PostgreSQL year 0 (unknown year) is part of
-- Argus year 0 only, so year 0 is left out on both sides.
INSERT INTO compare_groups
SELECT 'company_risk', 'company_regional_risk', side, year, region_id, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id, toDecimal128(score_sum, 6) AS amount,
        cityHash64(bin, toInt32(year), toInt32(region_id), toInt64(score_max), toInt64(contracts_count),
            toInt64(high_count), toInt64(medium_count), toInt64(low_count)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_regional_risk', {pg_user:String}, {pg_password:String})
    WHERE year > 0 AND bin != ''
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id), toDecimal128(score_sum, 6),
        cityHash64(bin, toInt32(year), toInt32(region_id), toInt64(score_max), toInt64(contracts_count),
            toInt64(high_count), toInt64(medium_count), toInt64(low_count))
    FROM {build:Identifier}.company_regional_risk
    WHERE year > 0
)
GROUP BY side, year, region_id;

INSERT INTO compare_keys
SELECT 'company_risk', 'company_regional_risk', '(bin, year, region_id)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (bin, toInt32(year), toInt32(region_id)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_regional_risk', {pg_user:String}, {pg_password:String})
        WHERE year > 0 AND bin != ''
        UNION ALL
        SELECT (bin, toInt32(year), toInt32(region_id)), toUInt8(2)
        FROM {build:Identifier}.company_regional_risk
        WHERE year > 0
    )
    GROUP BY key
);

-- The regional trend, per month in detail, for the months Argus covers and
-- years other than 0 (as above). PostgreSQL's history view keeps every month
-- its 90-day history still has (difference 2).
INSERT INTO compare_groups
SELECT 'company_risk', 'company_regional_risk_trend', side, year, region_id, detail, count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(year) AS year, toInt32(region_id) AS region_id,
        formatDateTime(period, '%Y-%m') AS detail, toDecimal128(score_sum, 6) AS amount,
        cityHash64(bin, toInt32(year), toInt32(region_id), detail, toInt64(score_max), toInt64(contracts_count)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_regional_risk_history', {pg_user:String}, {pg_password:String})
    WHERE year > 0 AND bin != ''
        AND formatDateTime(period, '%Y-%m') IN (
            SELECT DISTINCT formatDateTime(toTimeZone(period, 'Asia/Almaty'), '%Y-%m')
            FROM {build:Identifier}.company_regional_risk_trend
        )
    UNION ALL
    SELECT 'argus', toInt32(year), toInt32(region_id),
        formatDateTime(toTimeZone(period, 'Asia/Almaty'), '%Y-%m') AS month, toDecimal128(score_sum, 6),
        cityHash64(bin, toInt32(year), toInt32(region_id), month, toInt64(score_max), toInt64(contracts_count))
    FROM {build:Identifier}.company_regional_risk_trend
    WHERE year > 0
)
GROUP BY side, year, region_id, detail;

-- ---------------------------------------------------------------------------
-- Company search: one row per company card that has signal counts, as
-- PostgreSQL joins company with analytics_company_indicator_counts at query
-- time. The empty BIN is left out (difference 4). The join holds the counts.
-- ---------------------------------------------------------------------------

INSERT INTO compare_groups
SELECT 'company_search', 'company_search', side, NULL, NULL, '', count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toDecimal128(ic.total_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'company', {pg_user:String}, {pg_password:String}) AS c
    INNER JOIN (
        SELECT bin, total_count
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_counts', {pg_user:String}, {pg_password:String})
        WHERE bin != ''
    ) AS ic ON ic.bin = c.bin
    UNION ALL
    SELECT 'argus', toDecimal128(total_count, 6)
    FROM {build:Identifier}.company_search
)
GROUP BY side;

INSERT INTO compare_keys
SELECT 'company_search', 'company_search', '(bin, pid)', countIf(sides = 1), countIf(sides = 2)
FROM (
    SELECT key, groupBitOr(side) AS sides
    FROM (
        SELECT (bin, toInt64(pid)) AS key, toUInt8(1) AS side
        FROM postgresql({pg_addr:String}, {pg_db:String}, 'company', {pg_user:String}, {pg_password:String})
        WHERE bin IN (
            SELECT bin
            FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_company_indicator_counts', {pg_user:String}, {pg_password:String})
            WHERE bin != ''
        )
        UNION ALL
        SELECT (bin, pid), toUInt8(2) FROM {build:Identifier}.company_search
    )
    GROUP BY key
);

-- ---------------------------------------------------------------------------
-- Projections of facts for the home page. A few hundred rows each, compared
-- row by row; checksum covers the other columns. Their year range is
-- bounded by the current year, UTC in PostgreSQL (difference 5).
-- ---------------------------------------------------------------------------

INSERT INTO compare_groups
SELECT 'market_stats', 'market_stats', side, year, NULL, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, toDecimal128(contract_count, 6) AS amount,
        cityHash64(toInt64(unique_suppliers), toInt64(unique_customers), toInt64(contracts_10m_count),
            toInt64(direct_contracts_count), toInt64(items_100k_count), toInt64(unique_pairs_count)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_market_stats', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus', toInt32(fin_year), toDecimal128(contract_count, 6),
        cityHash64(toInt64(unique_suppliers), toInt64(unique_customers), toInt64(contracts_10m_count),
            toInt64(direct_contracts_count), toInt64(items_100k_count), toInt64(unique_pairs_count))
    FROM {build:Identifier}.market_stats
)
GROUP BY side, year;

INSERT INTO compare_groups
SELECT 'market_stats', 'regional_trends', side, year, region_id, '', count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, toInt32(region_id) AS region_id,
        toDecimal128(contracts_count, 6) AS amount,
        cityHash64(toInt64(contracts_10m_count), toInt64(direct_contracts_count), toInt64(items_100k_count),
            toInt64(unique_pairs_count)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_regional_trends', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus', toInt32(fin_year), toInt32(region_id), toDecimal128(contracts_count, 6),
        cityHash64(toInt64(contracts_10m_count), toInt64(direct_contracts_count), toInt64(items_100k_count),
            toInt64(unique_pairs_count))
    FROM {build:Identifier}.regional_trends
)
GROUP BY side, year, region_id;

-- avg_participants is numeric(10, 4) in PostgreSQL and is compared at that
-- scale.
INSERT INTO compare_groups
SELECT 'tender_competition', 'tender_competition', side, year, NULL, detail, count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year,
        if(exclude_direct_procurement != 0, 'without direct', 'all') AS detail,
        toDecimal128(total_tenders, 6) AS amount,
        cityHash64(toString(round(toDecimal128(avg_participants, 6), 4))) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_tender_competition', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus', toInt32(fin_year), if(exclude_direct_procurement, 'without direct', 'all'),
        toDecimal128(total_tenders, 6),
        cityHash64(toString(round(toDecimal128(avg_participants, 6), 4)))
    FROM {build:Identifier}.tender_competition
)
GROUP BY side, year, detail;

INSERT INTO compare_groups
SELECT 'tender_competition', 'participant_distribution', side, NULL, NULL, detail, count(), sum(amount), sum(hash)
FROM (
    SELECT 'pg' AS side,
        concat(if(exclude_direct_procurement != 0, 'without direct', 'all'), ', participants=', toString(participant_count)) AS detail,
        toDecimal128(tender_count, 6) AS amount, cityHash64(toInt64(total_tenders)) AS hash
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_participant_distribution', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus',
        concat(if(exclude_direct_procurement, 'without direct', 'all'), ', participants=', toString(participant_count)),
        toDecimal128(tender_count, 6), cityHash64(toInt64(total_tenders))
    FROM {build:Identifier}.participant_distribution
)
GROUP BY side, detail;

INSERT INTO compare_groups
SELECT 'partnership_by_trade_method', 'partnership_by_trade_method', side, year, NULL, detail, count(), sum(amount), 0
FROM (
    SELECT 'pg' AS side, toInt32(fin_year) AS year, trade_method AS detail, toDecimal128(pair_count, 6) AS amount
    FROM postgresql({pg_addr:String}, {pg_db:String}, 'analytics_partnership_by_trade_method', {pg_user:String}, {pg_password:String})
    UNION ALL
    SELECT 'argus', toInt32(fin_year), trade_method, toDecimal128(pair_count, 6)
    FROM {build:Identifier}.partnership_by_trade_method
)
GROUP BY side, year, detail;

-- ---------------------------------------------------------------------------
-- Results.
-- ---------------------------------------------------------------------------

-- Each table's groups, one row per group with both sides side by side.
CREATE TEMPORARY TABLE compare_group_sides AS
SELECT
    module,
    tbl,
    year,
    region_id,
    detail,
    sumIf(rows, side = 'pg') AS pg_rows,
    sumIf(rows, side = 'argus') AS argus_rows,
    sumIf(total, side = 'pg') AS pg_total,
    sumIf(total, side = 'argus') AS argus_total,
    sumIf(checksum, side = 'pg') != sumIf(checksum, side = 'argus') AS checksum_differs,
    pg_rows != argus_rows OR pg_total != argus_total OR checksum_differs AS differs
FROM compare_groups
GROUP BY module, tbl, year, region_id, detail;

-- Each table's totals and status.
CREATE TEMPORARY TABLE compare_status AS
SELECT
    t.ordinal AS ordinal,
    t.module AS module,
    t.tbl AS tbl,
    t.pg_source AS pg_source,
    t.measure AS measure,
    g.pg_rows AS pg_rows,
    g.argus_rows AS argus_rows,
    g.pg_total AS pg_total,
    g.argus_total AS argus_total,
    multiIf(
        g.groups = 0, 'no rows',
        g.differing_groups > 0 OR k.only_pg + k.only_argus > 0, 'differs',
        'ok') AS status,
    t.known AS known
FROM compare_tables AS t
LEFT JOIN (
    SELECT
        module,
        tbl,
        count() AS groups,
        sum(pg_rows) AS pg_rows,
        sum(argus_rows) AS argus_rows,
        sum(pg_total) AS pg_total,
        sum(argus_total) AS argus_total,
        countIf(differs) AS differing_groups
    FROM compare_group_sides
    GROUP BY module, tbl
) AS g ON g.module = t.module AND g.tbl = t.tbl
LEFT JOIN (
    SELECT module, tbl, sum(only_pg) AS only_pg, sum(only_argus) AS only_argus
    FROM compare_keys
    GROUP BY module, tbl
) AS k ON k.module = t.module AND k.tbl = t.tbl;

-- 1. Totals per table.
SELECT module, tbl, pg_source, measure, pg_rows, argus_rows, pg_total, argus_total, status, known
FROM compare_status
ORDER BY ordinal;

-- 2. Groups that differ, at most 50 per table.
SELECT
    g.module AS module,
    g.tbl AS tbl,
    g.year AS year,
    g.region_id AS region_id,
    g.detail AS detail,
    g.pg_rows AS pg_rows,
    g.argus_rows AS argus_rows,
    g.pg_total AS pg_total,
    g.argus_total AS argus_total,
    g.checksum_differs AS checksum_differs,
    s.known AS known
FROM compare_group_sides AS g
INNER JOIN compare_status AS s ON s.module = g.module AND s.tbl = g.tbl
WHERE g.differs
ORDER BY s.ordinal, g.year, g.region_id, g.detail
LIMIT 50 BY g.module, g.tbl;

-- 3. Natural keys present on one side only.
SELECT k.module AS module, k.tbl AS tbl, k.key AS key, k.only_pg AS only_pg, k.only_argus AS only_argus, s.known AS known
FROM compare_keys AS k
INNER JOIN compare_status AS s ON s.module = k.module AND s.tbl = k.tbl
ORDER BY s.ordinal;

-- 4. Summary per module.
SELECT
    module,
    if(countIf(status != 'ok') = 0, 'ok', 'differs') AS module_status,
    arrayStringConcat(groupArrayIf(concat(tbl, ' (', status, ')'), status != 'ok'), ', ') AS tables_not_ok,
    arrayStringConcat(arraySort(arrayDistinct(arrayFlatten(
        groupArrayIf(splitByString(', ', known), status != 'ok' AND known != '')))), ', ') AS known_differences
FROM compare_status
GROUP BY module
ORDER BY min(ordinal);
