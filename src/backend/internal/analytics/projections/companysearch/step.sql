-- The company search: every company with its signal counts and risk, for
-- the list of companies with the most signals and for search by BIN or name.
-- A company is listed once, under the card the rest of the build shows as
-- its name (`companies`, one card per BIN). The source can hold several
-- cards per BIN, and every one of them would carry the same counts, so
-- listing cards repeated the company down the list.
--
-- Two tables serve two kinds of callers. A caller who may read every region
-- reads company_search, one row per company with the national counts. A caller
-- restricted to some regions reads company_search_regions and adds up the
-- rows of its regions: one row per company and set of regions, holding the
-- signals reported in exactly that set. A signal is in one row only, so a
-- caller who sees several of its regions counts it once.
--
-- Rows sort by their count and then by name the way PostgreSQL sorts text
-- (glibc en_US.UTF-8): name_order numbers the companies in that order, so
-- readers sort by an integer. ICU with variable characters shifted is the closest
-- ClickHouse has; on the 2025 slice 1.7% of names are ordered differently
-- among names with the same letters, by punctuation and spaces.
--
-- Memory: the numbering sorts the name and key of every company and spills
-- beyond 256 MiB; joins are grace hash joins that split the right side into
-- buckets of at most 256 MiB; the grouping runs on one thread and spills
-- beyond 128 MiB. At 25 times the 2025 slice (about three times production)
-- the step took 36 s with a 0.78 GiB peak when it listed every card; one row
-- per company is fewer rows.

-- Only the sort key travels through the sort; the names are joined to the
-- numbers afterwards, by BIN: companies the portal has no participant for
-- share pid 0, so a join on pid would pair each of them with all the others.
CREATE OR REPLACE TABLE ${build}.company_search_order
ENGINE = MergeTree
ORDER BY bin
AS
SELECT bin, toInt64(rowNumberInAllBlocks()) AS name_order
FROM (
    SELECT bin
    FROM ${build}.companies
    ORDER BY name_ru COLLATE 'en-u-ka-shifted', bin
)
SETTINGS max_threads = 1, max_bytes_before_external_sort = 268435456;

CREATE OR REPLACE TABLE ${build}.company_search_names
ENGINE = MergeTree
ORDER BY (bin, pid)
AS
SELECT c.bin, c.pid, c.name_ru, c.full_name_ru, c.name_kk, c.full_name_kk, o.name_order
FROM ${build}.companies AS c
INNER JOIN ${build}.company_search_order AS o ON o.bin = c.bin
SETTINGS join_algorithm = 'grace_hash', grace_hash_join_initial_buckets = 16, max_bytes_in_join = 268435456, max_threads = 2;

-- A company is listed when it has a signal. Risk is the company's over
-- every year; a company without scored contracts has none (risk_contracts
-- is 0).
CREATE OR REPLACE TABLE ${build}.company_search
ENGINE = MergeTree
ORDER BY (bin, pid)
AS
SELECT
    n.bin AS bin,
    n.pid AS pid,
    n.name_ru AS name_ru,
    n.full_name_ru AS full_name_ru,
    n.name_kk AS name_kk,
    n.full_name_kk AS full_name_kk,
    n.name_order AS name_order,
    c.contract_sum_increase,
    c.partnership_intensity,
    c.accelerated_payments,
    c.super_dumping,
    c.minimal_dumping,
    c.joint_bidders,
    c.anomalous_prices,
    c.contract_fragmentation,
    c.seasonal_year_end_spike,
    c.duplicate_plan_costs,
    c.unit_quantity_anomalies,
    c.direct_award_concentration,
    c.repeated_need,
    c.multi_supplier_fragmentation,
    c.payment_without_act,
    c.shared_supplier_contacts,
    c.total_count,
    toInt64(r.risk_score) AS risk_score,
    toInt64(r.suspicious_contracts_count) AS risk_contracts
FROM ${build}.company_search_names AS n
INNER JOIN ${build}.company_indicator_counts AS c ON c.bin = n.bin
LEFT JOIN (
    SELECT bin, risk_score, suspicious_contracts_count FROM ${build}.company_risk WHERE year = 0
) AS r ON r.bin = n.bin
SETTINGS join_algorithm = 'grace_hash', grace_hash_join_initial_buckets = 16, max_bytes_in_join = 268435456, max_threads = 2;

-- Per company and set of regions. Every indicator but two reports a signal
-- in the one region of its row (see company_indicator_counts), so its
-- counts per region are already exact per set. Direct-award concentration
-- and shared contacts can span regions; their signals are grouped by the
-- set of regions they are reported in. The regional risk of a company is
-- kept on the row of its one region, as the parts the risk of several
-- regions is computed from.
CREATE OR REPLACE TABLE ${build}.company_search_region_sets
ENGINE = MergeTree
ORDER BY (bin, region_ids)
AS
SELECT
    bin,
    region_ids,
    toInt64(sum(contract_sum_increase)) AS contract_sum_increase,
    toInt64(sum(partnership_intensity)) AS partnership_intensity,
    toInt64(sum(accelerated_payments)) AS accelerated_payments,
    toInt64(sum(super_dumping)) AS super_dumping,
    toInt64(sum(minimal_dumping)) AS minimal_dumping,
    toInt64(sum(joint_bidders)) AS joint_bidders,
    toInt64(sum(anomalous_prices)) AS anomalous_prices,
    toInt64(sum(contract_fragmentation)) AS contract_fragmentation,
    toInt64(sum(seasonal_year_end_spike)) AS seasonal_year_end_spike,
    toInt64(sum(duplicate_plan_costs)) AS duplicate_plan_costs,
    toInt64(sum(unit_quantity_anomalies)) AS unit_quantity_anomalies,
    toInt64(sum(direct_award_concentration)) AS direct_award_concentration,
    toInt64(sum(repeated_need)) AS repeated_need,
    toInt64(sum(multi_supplier_fragmentation)) AS multi_supplier_fragmentation,
    toInt64(sum(payment_without_act)) AS payment_without_act,
    toInt64(sum(shared_supplier_contacts)) AS shared_supplier_contacts,
    contract_sum_increase + partnership_intensity + accelerated_payments + super_dumping + minimal_dumping + joint_bidders + anomalous_prices + contract_fragmentation + seasonal_year_end_spike + duplicate_plan_costs + unit_quantity_anomalies + direct_award_concentration + repeated_need + multi_supplier_fragmentation + payment_without_act + shared_supplier_contacts AS total_count,
    toInt64(sum(risk_score_sum)) AS risk_score_sum,
    toInt64(max(risk_score_max)) AS risk_score_max,
    toInt64(sum(risk_contracts)) AS risk_contracts
FROM (
    SELECT
        bin,
        [toUInt16(region_id)] AS region_ids,
        contract_sum_increase AS contract_sum_increase,
    partnership_intensity AS partnership_intensity,
    accelerated_payments AS accelerated_payments,
    super_dumping AS super_dumping,
    minimal_dumping AS minimal_dumping,
    joint_bidders AS joint_bidders,
    anomalous_prices AS anomalous_prices,
    contract_fragmentation AS contract_fragmentation,
    seasonal_year_end_spike AS seasonal_year_end_spike,
    duplicate_plan_costs AS duplicate_plan_costs,
    unit_quantity_anomalies AS unit_quantity_anomalies,
    0 AS direct_award_concentration,
    repeated_need AS repeated_need,
    multi_supplier_fragmentation AS multi_supplier_fragmentation,
    payment_without_act AS payment_without_act,
    0 AS shared_supplier_contacts,
    toInt64(0) AS risk_score_sum,
    toInt64(0) AS risk_score_max,
    toInt64(0) AS risk_contracts
    FROM ${build}.company_indicator_region_counts
    UNION ALL
    SELECT
        bin,
        region_ids,
        0 AS contract_sum_increase,
    0 AS partnership_intensity,
    0 AS accelerated_payments,
    0 AS super_dumping,
    0 AS minimal_dumping,
    0 AS joint_bidders,
    0 AS anomalous_prices,
    0 AS contract_fragmentation,
    0 AS seasonal_year_end_spike,
    0 AS duplicate_plan_costs,
    0 AS unit_quantity_anomalies,
    toInt64(countIf(indicator = 'direct_award_concentration')) AS direct_award_concentration,
    0 AS repeated_need,
    0 AS multi_supplier_fragmentation,
    0 AS payment_without_act,
    toInt64(countIf(indicator = 'shared_supplier_contacts')) AS shared_supplier_contacts,
    toInt64(0),
    toInt64(0),
    toInt64(0)
    FROM (
        SELECT bin, indicator, signal_id, arraySort(groupUniqArray(region_id)) AS region_ids
        FROM ${build}.company_indicator_signals
        WHERE indicator IN ('direct_award_concentration', 'shared_supplier_contacts')
        GROUP BY bin, indicator, signal_id
    )
    GROUP BY bin, region_ids
    UNION ALL
    SELECT
        bin,
        [toUInt16(region_id)],
        0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    0,
    toInt64(score_sum),
    toInt64(score_max),
    toInt64(contracts_count)
    FROM ${build}.company_regional_risk
    WHERE year = 0
)
GROUP BY bin, region_ids
SETTINGS max_threads = 1, max_bytes_before_external_group_by = 134217728;

-- Sorted by the first region of a set, so the rows of a region are together
-- and the bloom filter on region_ids skips the granules of other regions.
CREATE OR REPLACE TABLE ${build}.company_search_regions
(
    bin String,
    pid Int64,
    name_ru String,
    full_name_ru String,
    name_kk String,
    full_name_kk String,
    name_order Int64,
    region_ids Array(UInt16),
    contract_sum_increase Int64,
    partnership_intensity Int64,
    accelerated_payments Int64,
    super_dumping Int64,
    minimal_dumping Int64,
    joint_bidders Int64,
    anomalous_prices Int64,
    contract_fragmentation Int64,
    seasonal_year_end_spike Int64,
    duplicate_plan_costs Int64,
    unit_quantity_anomalies Int64,
    direct_award_concentration Int64,
    repeated_need Int64,
    multi_supplier_fragmentation Int64,
    payment_without_act Int64,
    shared_supplier_contacts Int64,
    total_count Int64,
    risk_score_sum Int64,
    risk_score_max Int64,
    risk_contracts Int64,
    INDEX regions region_ids TYPE bloom_filter GRANULARITY 1
)
ENGINE = MergeTree
ORDER BY (region_ids[1], bin, pid)
AS
SELECT
    n.bin,
    n.pid,
    n.name_ru,
    n.full_name_ru,
    n.name_kk,
    n.full_name_kk,
    n.name_order,
    s.region_ids,
    s.contract_sum_increase,
    s.partnership_intensity,
    s.accelerated_payments,
    s.super_dumping,
    s.minimal_dumping,
    s.joint_bidders,
    s.anomalous_prices,
    s.contract_fragmentation,
    s.seasonal_year_end_spike,
    s.duplicate_plan_costs,
    s.unit_quantity_anomalies,
    s.direct_award_concentration,
    s.repeated_need,
    s.multi_supplier_fragmentation,
    s.payment_without_act,
    s.shared_supplier_contacts,
    s.total_count,
    s.risk_score_sum,
    s.risk_score_max,
    s.risk_contracts
FROM ${build}.company_search_names AS n
INNER JOIN ${build}.company_search_region_sets AS s ON s.bin = n.bin
SETTINGS join_algorithm = 'grace_hash', grace_hash_join_initial_buckets = 16, max_bytes_in_join = 268435456, max_threads = 2;

DROP TABLE IF EXISTS ${build}.company_search_region_sets;

DROP TABLE IF EXISTS ${build}.company_search_names;

DROP TABLE IF EXISTS ${build}.company_search_order;
