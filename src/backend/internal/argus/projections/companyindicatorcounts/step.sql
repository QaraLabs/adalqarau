-- How many signals of each indicator name a company, for the company page,
-- company search, and the lists of companies with the most signals.
--
-- A company takes part in a signal in one of these roles:
-- - customer or supplier of the signal's row, for most indicators,
-- - for repeated need and multi-supplier fragmentation, the customer or the
--   supplier of any of the signal's contracts,
-- - for joint bidders, any participant of the pair or triple,
-- - for shared contacts, only the supplier the signal is about.
-- A company is counted once per signal whatever its roles in it, and an empty
-- BIN is not a company.
--
-- Memory: the first two statements turn each signal row into a few rows and
-- keep nothing between blocks. The others aggregate tables sorted by their
-- group key (optimize_aggregation_in_order), so a group is complete when the
-- next key starts and the aggregation does not hold every company at once.
-- If the in-order path is not taken, groups spill to disk beyond 256 MiB.
-- What remains is the blocks being inserted, bounded by ClickHouse's insert
-- block size rather than by the data. Company names are not joined here:
-- holding every company to join them would grow with the data.

-- One row per company and signal: the company's counts nationally and per
-- year. A shared-contacts signal is not tied to a year; it is counted under
-- year 0. region_ids are the regions the signal is reported in, used by the
-- next statement.
CREATE OR REPLACE TABLE ${build}.company_indicator_counts_roles
ENGINE = MergeTree
ORDER BY (bin, year, indicator, signal_id)
AS
SELECT
    bin,
    CAST(indicator AS LowCardinality(String)) AS indicator,
    toInt64(signal_id) AS signal_id,
    toUInt16(year) AS year,
    CAST(region_ids AS Array(UInt16)) AS region_ids
FROM (
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))) AS bin,
        'contract_sum_increase' AS indicator, last_id AS signal_id, year, [region_id] AS region_ids
    FROM ${build}.contract_sum_increase
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'partnership_intensity', id, year, [region_id]
    FROM ${build}.partnership_intensity
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'accelerated_payments', id, year, [region_id]
    FROM ${build}.accelerated_payments
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'super_dumping', id, year, [region_id]
    FROM ${build}.super_dumping
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'minimal_dumping', id, year, [region_id]
    FROM ${build}.minimal_dumping
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [participant_bin_1, participant_bin_2]))),
        'joint_bidders_pairs', id, year, [region_id]
    FROM ${build}.joint_bidders_pairs
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [participant_bin_1, participant_bin_2, participant_bin_3]))),
        'joint_bidders_triples', id, year, [region_id]
    FROM ${build}.joint_bidders_triples
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'anomalous_prices', id, year, [region_id]
    FROM ${build}.anomalous_prices
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'contract_fragmentation', id, year, [region_id]
    FROM ${build}.contract_fragmentation
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'seasonal_year_end_spike', id, year, [region_id]
    FROM ${build}.seasonal_year_end_spike
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'duplicate_plan_costs', id, year, [region_id]
    FROM ${build}.duplicate_plan_costs
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'unit_quantity_anomalies', id, year, [region_id]
    FROM ${build}.unit_quantity_anomalies
    UNION ALL
    -- Reported in every region of its contracts.
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'direct_award_concentration', id, fin_year, CAST(region_ids AS Array(UInt16))
    FROM ${build}.direct_award_concentration
    UNION ALL
    -- Every contract of the signal is the customer's, so the customer and
    -- the suppliers of its contracts are every party.
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', arrayConcat([customer_bin], supplier_bins)))),
        'repeated_need', id, year, [region_id]
    FROM ${build}.repeated_need
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', arrayConcat([customer_bin], supplier_bins)))),
        'multi_supplier_fragmentation', id, year, [region_id]
    FROM ${build}.multi_supplier_fragmentation
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'payment_without_act', contract_id, year, [region_id]
    FROM ${build}.payment_without_act
    UNION ALL
    -- Its regions are per year and come from shared_supplier_contact_dimensions
    -- in the next statement.
    SELECT supplier_bin, 'shared_supplier_contacts', id, 0, []
    FROM ${build}.shared_supplier_contacts
    WHERE supplier_bin != ''
    UNION ALL
    SELECT arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))),
        'anomalous_prepayment', id, year, [region_id]
    FROM ${build}.anomalous_prepayment
);

-- One row per company, signal, year, and region the signal is reported in:
-- what a caller restricted to some regions may count. A shared-contacts
-- signal is reported in each year and region of the contracts of its group.
-- first_in_region marks the earliest year of a signal in a region, so that
-- the region counts below count it once without a distinct count. Only a
-- shared-contacts signal has more than one year; numbering its rows sorts
-- shared_supplier_contact_dimensions, which spills to disk beyond 256 MiB.
CREATE OR REPLACE TABLE ${build}.company_indicator_signals
ENGINE = MergeTree
ORDER BY (bin, region_id, indicator, signal_id, year)
AS
SELECT bin, indicator, signal_id, year, region_id, true AS first_in_region
FROM ${build}.company_indicator_counts_roles
ARRAY JOIN region_ids AS region_id
WHERE indicator != 'shared_supplier_contacts'
UNION ALL
SELECT
    supplier_bin,
    CAST('shared_supplier_contacts' AS LowCardinality(String)),
    id,
    year,
    region_id,
    row_number() OVER (PARTITION BY id, region_id ORDER BY year) = 1
FROM ${build}.shared_supplier_contact_dimensions
WHERE supplier_bin != ''
SETTINGS max_bytes_before_external_sort = 268435456;

CREATE OR REPLACE TABLE ${build}.company_indicator_counts
ENGINE = MergeTree
ORDER BY bin
AS
SELECT
    bin,
    toInt64(countIf(indicator = 'contract_sum_increase')) AS contract_sum_increase,
    toInt64(countIf(indicator = 'partnership_intensity')) AS partnership_intensity,
    toInt64(countIf(indicator = 'accelerated_payments')) AS accelerated_payments,
    toInt64(countIf(indicator = 'super_dumping')) AS super_dumping,
    toInt64(countIf(indicator = 'minimal_dumping')) AS minimal_dumping,
    toInt64(countIf(indicator IN ('joint_bidders_pairs', 'joint_bidders_triples'))) AS joint_bidders,
    toInt64(countIf(indicator = 'joint_bidders_pairs')) AS joint_bidders_pairs,
    toInt64(countIf(indicator = 'joint_bidders_triples')) AS joint_bidders_triples,
    toInt64(countIf(indicator = 'anomalous_prices')) AS anomalous_prices,
    toInt64(countIf(indicator = 'contract_fragmentation')) AS contract_fragmentation,
    toInt64(countIf(indicator = 'seasonal_year_end_spike')) AS seasonal_year_end_spike,
    toInt64(countIf(indicator = 'duplicate_plan_costs')) AS duplicate_plan_costs,
    toInt64(countIf(indicator = 'unit_quantity_anomalies')) AS unit_quantity_anomalies,
    toInt64(countIf(indicator = 'direct_award_concentration')) AS direct_award_concentration,
    toInt64(countIf(indicator = 'repeated_need')) AS repeated_need,
    toInt64(countIf(indicator = 'multi_supplier_fragmentation')) AS multi_supplier_fragmentation,
    toInt64(countIf(indicator = 'payment_without_act')) AS payment_without_act,
    toInt64(countIf(indicator = 'shared_supplier_contacts')) AS shared_supplier_contacts,
    toInt64(countIf(indicator = 'anomalous_prepayment')) AS anomalous_prepayment,
    -- A pair or a triple is one joint-bidders signal.
    toInt64(count()) AS total_count
FROM ${build}.company_indicator_counts_roles
GROUP BY bin
SETTINGS
    optimize_aggregation_in_order = 1,
    max_bytes_before_external_group_by = 268435456;

CREATE OR REPLACE TABLE ${build}.company_indicator_yearly_counts
ENGINE = MergeTree
ORDER BY (bin, year)
AS
SELECT
    bin,
    year,
    toInt64(countIf(indicator = 'contract_sum_increase')) AS contract_sum_increase,
    toInt64(countIf(indicator = 'partnership_intensity')) AS partnership_intensity,
    toInt64(countIf(indicator = 'accelerated_payments')) AS accelerated_payments,
    toInt64(countIf(indicator = 'super_dumping')) AS super_dumping,
    toInt64(countIf(indicator = 'minimal_dumping')) AS minimal_dumping,
    toInt64(countIf(indicator IN ('joint_bidders_pairs', 'joint_bidders_triples'))) AS joint_bidders,
    toInt64(countIf(indicator = 'joint_bidders_pairs')) AS joint_bidders_pairs,
    toInt64(countIf(indicator = 'joint_bidders_triples')) AS joint_bidders_triples,
    toInt64(countIf(indicator = 'anomalous_prices')) AS anomalous_prices,
    toInt64(countIf(indicator = 'contract_fragmentation')) AS contract_fragmentation,
    toInt64(countIf(indicator = 'seasonal_year_end_spike')) AS seasonal_year_end_spike,
    toInt64(countIf(indicator = 'duplicate_plan_costs')) AS duplicate_plan_costs,
    toInt64(countIf(indicator = 'unit_quantity_anomalies')) AS unit_quantity_anomalies,
    toInt64(countIf(indicator = 'direct_award_concentration')) AS direct_award_concentration,
    toInt64(countIf(indicator = 'repeated_need')) AS repeated_need,
    toInt64(countIf(indicator = 'multi_supplier_fragmentation')) AS multi_supplier_fragmentation,
    toInt64(countIf(indicator = 'payment_without_act')) AS payment_without_act,
    toInt64(countIf(indicator = 'shared_supplier_contacts')) AS shared_supplier_contacts,
    toInt64(countIf(indicator = 'anomalous_prepayment')) AS anomalous_prepayment,
    toInt64(count()) AS total_count
FROM ${build}.company_indicator_counts_roles
GROUP BY bin, year
SETTINGS
    optimize_aggregation_in_order = 1,
    max_bytes_before_external_group_by = 268435456;

-- Per company and region, each signal once however many years it is
-- reported in there. Summing regions counts a signal of several of them once
-- per region.
CREATE OR REPLACE TABLE ${build}.company_indicator_region_counts
ENGINE = MergeTree
ORDER BY (bin, region_id)
AS
SELECT
    bin,
    region_id,
    toInt64(countIf(first_in_region AND indicator = 'contract_sum_increase')) AS contract_sum_increase,
    toInt64(countIf(first_in_region AND indicator = 'partnership_intensity')) AS partnership_intensity,
    toInt64(countIf(first_in_region AND indicator = 'accelerated_payments')) AS accelerated_payments,
    toInt64(countIf(first_in_region AND indicator = 'super_dumping')) AS super_dumping,
    toInt64(countIf(first_in_region AND indicator = 'minimal_dumping')) AS minimal_dumping,
    toInt64(countIf(first_in_region AND indicator IN ('joint_bidders_pairs', 'joint_bidders_triples'))) AS joint_bidders,
    toInt64(countIf(first_in_region AND indicator = 'joint_bidders_pairs')) AS joint_bidders_pairs,
    toInt64(countIf(first_in_region AND indicator = 'joint_bidders_triples')) AS joint_bidders_triples,
    toInt64(countIf(first_in_region AND indicator = 'anomalous_prices')) AS anomalous_prices,
    toInt64(countIf(first_in_region AND indicator = 'contract_fragmentation')) AS contract_fragmentation,
    toInt64(countIf(first_in_region AND indicator = 'seasonal_year_end_spike')) AS seasonal_year_end_spike,
    toInt64(countIf(first_in_region AND indicator = 'duplicate_plan_costs')) AS duplicate_plan_costs,
    toInt64(countIf(first_in_region AND indicator = 'unit_quantity_anomalies')) AS unit_quantity_anomalies,
    toInt64(countIf(first_in_region AND indicator = 'direct_award_concentration')) AS direct_award_concentration,
    toInt64(countIf(first_in_region AND indicator = 'repeated_need')) AS repeated_need,
    toInt64(countIf(first_in_region AND indicator = 'multi_supplier_fragmentation')) AS multi_supplier_fragmentation,
    toInt64(countIf(first_in_region AND indicator = 'payment_without_act')) AS payment_without_act,
    toInt64(countIf(first_in_region AND indicator = 'shared_supplier_contacts')) AS shared_supplier_contacts,
    toInt64(countIf(first_in_region AND indicator = 'anomalous_prepayment')) AS anomalous_prepayment,
    toInt64(countIf(first_in_region)) AS total_count
FROM ${build}.company_indicator_signals
GROUP BY bin, region_id
SETTINGS
    optimize_aggregation_in_order = 1,
    max_bytes_before_external_group_by = 268435456;

DROP TABLE IF EXISTS ${build}.company_indicator_counts_roles;
