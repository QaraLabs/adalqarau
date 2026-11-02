-- Planned items priced at least @anomalous_price_min_price, counted per
-- financial year and region of their contract. Every planned item counts, as
-- in PostgreSQL, also deleted and inactive ones.
--
-- Both tables are sorted by contract id, so the join merges the two sorted
-- streams instead of building a hash table of contracts: its memory does not
-- grow with the history. The result has one row per year and region.
CREATE OR REPLACE TABLE ${build}.market_stats_items
ENGINE = MergeTree
ORDER BY (fin_year, region_id)
AS
SELECT
    c.fin_year AS fin_year,
    c.region_id AS region_id,
    count() AS items_100k_count
FROM ${build}.contract_plans AS p
INNER JOIN (
    SELECT id, fin_year, region_id
    FROM ${build}.contracts
    WHERE fin_year BETWEEN @min_year AND @max_year
) AS c ON c.id = p.contract_id
WHERE p.price >= toDecimal128(@anomalous_price_min_price, 2)
GROUP BY c.fin_year, c.region_id
SETTINGS join_algorithm = 'full_sorting_merge';

CREATE OR REPLACE TABLE ${build}.market_stats
(
    fin_year UInt16,
    contract_count UInt64,
    unique_suppliers UInt64,
    unique_customers UInt64,
    contracts_10m_count UInt64,
    direct_contracts_count UInt64,
    items_100k_count UInt64,
    unique_pairs_count UInt64
)
ENGINE = MergeTree
ORDER BY fin_year;

CREATE OR REPLACE TABLE ${build}.regional_trends
(
    region_id UInt16,
    fin_year UInt16,
    contracts_count UInt64,
    contracts_10m_count UInt64,
    direct_contracts_count UInt64,
    items_100k_count UInt64,
    unique_pairs_count UInt64
)
ENGINE = MergeTree
ORDER BY (region_id, fin_year);
