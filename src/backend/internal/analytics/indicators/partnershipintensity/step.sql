-- Customer-supplier pairs of one financial year in which one side depends on
-- the other: the pair has at least @min_count contracts, and those contracts
-- are at least the share @threshold (0 to 1) of all contracts of the supplier
-- or of all contracts of the customer in that year.
--
-- Counted are original one-year contracts of the ordinary contract type from
-- 2016 on that are not deleted. A share is taken of every counted contract of the company, also
-- those in pairs that are not reported. A pair is not tied to one region: its
-- region is the most frequent region of its contracts, the smallest one on a
-- tie. Pairs without a supplier BIN are kept, as in PostgreSQL.
--
-- This first statement is only the query for the pairs of financial year
-- @year. Nothing is shared between years, and counting the pairs of one year
-- already takes a few hundred megabytes, so module.go creates
-- ${build}.partnership_intensity from it and fills it one year at a time.
SELECT
    -- Identifies the pair and year across builds, for links, id search, and
    -- export cursors; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(p.customer_bin, p.supplier_bin, toUInt16(p.year)), 11)) AS id,
    p.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    p.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    p.year AS year,
    toInt64(p.pair_count) AS count,
    p.pair_count / p.customer_total AS customer_percentage,
    p.pair_count / p.supplier_total AS supplier_percentage,
    toInt64(p.customer_total) AS customer_total,
    toInt64(p.supplier_total) AS supplier_total,
    p.region_id AS region_id,
    -- Pairs with a party the source did not identify sort last by default.
    trimBoth(p.customer_bin) = '' OR trimBoth(p.supplier_bin) = '' AS missing_bins
FROM (
    -- Pairs are filtered before names are joined: joining first carries every
    -- pair of the year through the joins.
    SELECT *
    FROM (
        SELECT
            customer_bin,
            supplier_bin,
            fin_year AS year,
            sum(region_count) AS pair_count,
            argMax(region_id, (region_count, -toInt32(region_id))) AS region_id,
            sum(pair_count) OVER (PARTITION BY supplier_bin, fin_year) AS supplier_total,
            sum(pair_count) OVER (PARTITION BY customer_bin, fin_year) AS customer_total
        FROM (
            SELECT customer_bin, supplier_bin, fin_year, region_id, count() AS region_count
            FROM ${build}.contracts
            WHERE fin_year = @year
              AND fin_year >= 2016
              AND id = root_id
              AND parent_id = 0
              AND NOT deleted
              AND ref_contract_year_type_id = 1
              AND ref_contract_type_id = 1
            GROUP BY customer_bin, supplier_bin, fin_year, region_id
        )
        GROUP BY customer_bin, supplier_bin, fin_year
    )
    WHERE pair_count >= @min_count
      -- Shares are compared without dividing, so a pair exactly at the
      -- threshold is included.
      AND (toDecimal128(pair_count, 4) >= toDecimal128(@threshold, 4) * supplier_total
        OR toDecimal128(pair_count, 4) >= toDecimal128(@threshold, 4) * customer_total)
) AS p
LEFT JOIN ${build}.companies AS customer ON customer.bin = p.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = p.supplier_bin;

-- The original contracts between the customer and the supplier of each
-- reported pair in the pair's year, for the pair's contract list. Rows carry
-- the region of the contract itself. `counted` tells whether the contract is
-- one of those the pair's count is made of: the list also shows original
-- contracts that are not one-year contracts of the ordinary type.
CREATE OR REPLACE TABLE ${build}.partnership_intensity_contracts
ENGINE = MergeTree
ORDER BY (customer_bin, supplier_bin, year, id)
AS
SELECT
    customer_bin,
    supplier_bin,
    fin_year AS year,
    id,
    ref_contract_year_type_id = 1 AND ref_contract_type_id = 1 AS counted,
    toFloat64(contract_sum) AS contract_sum,
    toFloat64(fakt_sum) AS fakt_sum,
    root_id,
    parent_id,
    crdate,
    last_update_date,
    fakt_trade_name,
    region_id
FROM ${build}.contracts
WHERE id = root_id
  AND parent_id = 0
  AND NOT deleted
  AND (customer_bin, supplier_bin, fin_year) IN (
      SELECT customer_bin, supplier_bin, year FROM ${build}.partnership_intensity
  );
