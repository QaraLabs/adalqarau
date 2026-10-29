-- Signals per indicator and financial year, and per indicator, financial
-- year, and region, for the overview and for each indicator's list of
-- available years. Indicators are named by their catalog identifiers, as the
-- API names them. Only years from min_year through max_year are counted,
-- and a count of zero has no row.
--
-- A signal is counted once per year, and per region of the region table, in
-- which it is reported:
-- - a direct-award concentration signal in each region of its contracts,
-- - a shared-contacts signal in each year and region of the root contracts of
--   its own supplier (not of the other members of its group),
-- - joint bidders by their pairs only,
-- - every other signal in the year and region of its row. The region table
--   of the older indicators leaves out region 0; the newer ones keep it.
--
-- Memory: every group key is (indicator, year[, region]), a few thousand
-- keys at most whatever the data size. Only the shared-contacts branch holds
-- more: its right side is one (supplier, signal) pair per contacts signal,
-- and its distinct count keeps the signals of each year and region, both
-- bounded by the number of contacts signals, not by contracts.
CREATE OR REPLACE TABLE ${build}.indicator_counts_by_year
ENGINE = MergeTree
ORDER BY (indicator, year)
AS
SELECT
    CAST(indicator AS LowCardinality(String)) AS indicator,
    toInt64(year) AS year,
    toInt64(signal_count) AS signal_count
FROM (
    SELECT indicator, year, count() AS signal_count
    FROM (
        SELECT 'CONTRACT_SUM_INCREASE' AS indicator, year FROM ${build}.contract_sum_increase
        UNION ALL SELECT 'SUPER_DUMPING', year FROM ${build}.super_dumping
        UNION ALL SELECT 'MINIMAL_DUMPING', year FROM ${build}.minimal_dumping
        UNION ALL SELECT 'ACCELERATED_PAYMENTS', year FROM ${build}.accelerated_payments
        UNION ALL SELECT 'ANOMALOUS_PRICES', year FROM ${build}.anomalous_prices
        UNION ALL SELECT 'CONTRACT_FRAGMENTATION', year FROM ${build}.contract_fragmentation
        UNION ALL SELECT 'PARTNERSHIP_INTENSITY', year FROM ${build}.partnership_intensity
        UNION ALL SELECT 'JOINT_BIDDERS', year FROM ${build}.joint_bidders_pairs
        UNION ALL SELECT 'SEASONAL_YEAR_END_SPIKE', year FROM ${build}.seasonal_year_end_spike
        UNION ALL SELECT 'DUPLICATE_PLAN_COSTS', year FROM ${build}.duplicate_plan_costs
        UNION ALL SELECT 'UNIT_QUANTITY_ANOMALIES', year FROM ${build}.unit_quantity_anomalies
        UNION ALL SELECT 'DIRECT_AWARD_CONCENTRATION', fin_year FROM ${build}.direct_award_concentration
        UNION ALL SELECT 'REPEATED_NEED', year FROM ${build}.repeated_need
        UNION ALL SELECT 'MULTI_SUPPLIER_FRAGMENTATION', year FROM ${build}.multi_supplier_fragmentation
        UNION ALL SELECT 'PAYMENT_WITHOUT_ACT', year FROM ${build}.payment_without_act
        UNION ALL SELECT 'ANOMALOUS_PREPAYMENT', year FROM ${build}.anomalous_prepayment
    )
    WHERE year BETWEEN @min_year AND @max_year
    GROUP BY indicator, year

    UNION ALL

    SELECT 'SHARED_SUPPLIER_CONTACTS', c.fin_year, uniqExact(s.id)
    FROM ${build}.contracts AS c
    INNER JOIN (SELECT supplier_bin, id FROM ${build}.shared_supplier_contacts) AS s
        ON s.supplier_bin = c.supplier_bin
    WHERE c.id = c.root_id
      AND c.parent_id = 0
      AND c.fin_year BETWEEN @min_year AND @max_year
    GROUP BY c.fin_year
);

CREATE OR REPLACE TABLE ${build}.indicator_counts_by_region
ENGINE = MergeTree
ORDER BY (indicator, year, region_id)
AS
SELECT
    CAST(indicator AS LowCardinality(String)) AS indicator,
    toInt64(year) AS year,
    toInt64(region_id) AS region_id,
    toInt64(signal_count) AS signal_count
FROM (
    SELECT indicator, year, region_id, count() AS signal_count
    FROM (
        -- The older indicators count only the regions of the region table,
        -- 1 to 20; region 0 is a contract without a region.
        SELECT indicator, year, region_id
        FROM (
            SELECT 'CONTRACT_SUM_INCREASE' AS indicator, year, region_id FROM ${build}.contract_sum_increase
            UNION ALL SELECT 'SUPER_DUMPING', year, region_id FROM ${build}.super_dumping
            UNION ALL SELECT 'MINIMAL_DUMPING', year, region_id FROM ${build}.minimal_dumping
            UNION ALL SELECT 'ACCELERATED_PAYMENTS', year, region_id FROM ${build}.accelerated_payments
            UNION ALL SELECT 'ANOMALOUS_PRICES', year, region_id FROM ${build}.anomalous_prices
            UNION ALL SELECT 'CONTRACT_FRAGMENTATION', year, region_id FROM ${build}.contract_fragmentation
            UNION ALL SELECT 'PARTNERSHIP_INTENSITY', year, region_id FROM ${build}.partnership_intensity
            UNION ALL SELECT 'JOINT_BIDDERS', year, region_id FROM ${build}.joint_bidders_pairs
            UNION ALL SELECT 'SEASONAL_YEAR_END_SPIKE', year, region_id FROM ${build}.seasonal_year_end_spike
            UNION ALL SELECT 'DUPLICATE_PLAN_COSTS', year, region_id FROM ${build}.duplicate_plan_costs
            UNION ALL SELECT 'UNIT_QUANTITY_ANOMALIES', year, region_id FROM ${build}.unit_quantity_anomalies
        )
        WHERE region_id > 0
        UNION ALL
        SELECT 'DIRECT_AWARD_CONCENTRATION', fin_year, toUInt16(arrayJoin(region_ids))
        FROM ${build}.direct_award_concentration
        UNION ALL SELECT 'REPEATED_NEED', year, region_id FROM ${build}.repeated_need
        UNION ALL SELECT 'MULTI_SUPPLIER_FRAGMENTATION', year, region_id FROM ${build}.multi_supplier_fragmentation
        UNION ALL SELECT 'PAYMENT_WITHOUT_ACT', year, region_id FROM ${build}.payment_without_act
        UNION ALL SELECT 'ANOMALOUS_PREPAYMENT', year, region_id FROM ${build}.anomalous_prepayment
    )
    WHERE year BETWEEN @min_year AND @max_year
    GROUP BY indicator, year, region_id

    UNION ALL

    SELECT 'SHARED_SUPPLIER_CONTACTS', c.fin_year, c.region_id, uniqExact(s.id)
    FROM ${build}.contracts AS c
    INNER JOIN (SELECT supplier_bin, id FROM ${build}.shared_supplier_contacts) AS s
        ON s.supplier_bin = c.supplier_bin
    WHERE c.id = c.root_id
      AND c.parent_id = 0
      AND c.fin_year BETWEEN @min_year AND @max_year
    GROUP BY c.fin_year, c.region_id
);
