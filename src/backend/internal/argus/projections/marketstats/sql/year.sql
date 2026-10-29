-- One financial year, @year. The distinct suppliers, customers, and pairs of
-- a year are held in memory while it is counted, so a year at a time keeps
-- memory at the size of the largest year rather than of the whole history.
--
-- Every contract of the year counts, amendments and deleted ones included, as
-- in PostgreSQL. A contract counts towards the sum threshold when its contract
-- sum or its actual sum reaches @indicator_sum_threshold. It is direct when
-- its trade method mentions direct conclusion or a single source in any case.
-- Contracts without a BIN on one side count with an empty BIN, as PostgreSQL
-- counts its empty BINs.

-- The country: every contract, also those without a region.
INSERT INTO ${build}.market_stats
SELECT
    toUInt16(@year) AS fin_year,
    count() AS contract_count,
    uniqExact(supplier_bin) AS unique_suppliers,
    uniqExact(customer_bin) AS unique_customers,
    countIf(contract_sum >= toDecimal128(@indicator_sum_threshold, 2)
        OR fakt_sum >= toDecimal128(@indicator_sum_threshold, 2)) AS contracts_10m_count,
    countIf(fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%') AS direct_contracts_count,
    (SELECT sum(items_100k_count) FROM ${build}.market_stats_items WHERE fin_year = @year) AS items_100k_count,
    uniqExact(customer_bin, supplier_bin) AS unique_pairs_count
FROM ${build}.contracts AS c
-- Qualified: fin_year alone would name the output column above.
WHERE c.fin_year = @year;

-- Each region. Contracts without a region are left out.
INSERT INTO ${build}.regional_trends
SELECT
    c.region_id AS region_id,
    toUInt16(@year) AS fin_year,
    c.contracts_count AS contracts_count,
    c.contracts_10m_count AS contracts_10m_count,
    c.direct_contracts_count AS direct_contracts_count,
    i.items_100k_count AS items_100k_count,
    c.unique_pairs_count AS unique_pairs_count
FROM (
    SELECT
        region_id,
        count() AS contracts_count,
        countIf(contract_sum >= toDecimal128(@indicator_sum_threshold, 2)
            OR fakt_sum >= toDecimal128(@indicator_sum_threshold, 2)) AS contracts_10m_count,
        countIf(fakt_trade_name ILIKE '%прямо%' OR fakt_trade_name ILIKE '%одного источника%') AS direct_contracts_count,
        uniqExact(customer_bin, supplier_bin) AS unique_pairs_count
    FROM ${build}.contracts
    WHERE fin_year = @year AND region_id > 0
    GROUP BY region_id
) AS c
LEFT JOIN (
    SELECT region_id, items_100k_count
    FROM ${build}.market_stats_items
    WHERE fin_year = @year
) AS i ON i.region_id = c.region_id;
