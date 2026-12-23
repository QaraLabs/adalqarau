-- Amendment chains whose final sum is at least @percentage_threshold percent
-- above the sum of the original contract. One row per final amendment: the
-- original ("first") contract is a one-year contract without a parent whose
-- sum or paid sum reaches @sum_threshold, and the final ("last") contract is a
-- one-year contract of the same chain that no other contract amends. A final
-- contract belongs to exactly one chain, so last_id identifies the row.
--
-- A deleted contract is no part of its chain. The amendment before a deleted
-- one is the final one, unless a contract in force amends the deleted one, and
-- a chain whose original is deleted is left out.
-- Customer and supplier names, the tender reference of the original contract,
-- and every filter dimension are stored on the row so that reads never join.
--
-- Chains are computed one range of original contracts at a time: a row
-- belongs to the range of its chain's root. A contract is final when no
-- contract names it as parent; since the final contracts of a range are
-- contracts of its chains, only parents among those contracts are collected.
CREATE OR REPLACE TABLE ${build}.contract_sum_increase
ENGINE = MergeTree
ORDER BY last_id
AS
WITH firsts AS (
    SELECT
        id, contract_sum, fakt_sum, fakt_trade_name, customer_bin, supplier_bin,
        region_id, fin_year, trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id BETWEEN @contract_from AND @contract_to
      AND parent_id = 0
      AND NOT deleted
      AND ref_contract_year_type_id = 1
      -- Without a sum there is no percentage to compare.
      AND contract_sum != 0
      AND (contract_sum >= toDecimal128(@sum_threshold, 2) OR fakt_sum >= toDecimal128(@sum_threshold, 2))
)
SELECT
    last.id AS last_id,
    first.id AS first_id,
    toFloat64(toDecimal128(last.contract_sum - first.contract_sum, 12) * 100 / first.contract_sum) AS contract_sum_diff_percent,
    -- Missing when nothing was paid under the original contract.
    if(first.fakt_sum != 0,
        toFloat64(toDecimal128(last.fakt_sum - first.fakt_sum, 12) * 100 / first.fakt_sum),
        NULL) AS fakt_sum_diff_percent,
    toFloat64(first.contract_sum) AS first_contract_sum,
    toFloat64(last.contract_sum) AS last_contract_sum,
    toInt64(chain.contract_count) AS contract_count,
    first.fakt_trade_name AS fakt_trade_name,
    first.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    first.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    first.region_id AS region_id,
    first.fin_year AS year,
    last.crdate AS last_contract_date,
    first.trd_buy_id AS trd_buy_id,
    first.trd_buy_number_anno AS trd_buy_number_anno
FROM (
    SELECT id, root_id, contract_sum, fakt_sum, crdate
    FROM ${build}.contracts
    WHERE root_id BETWEEN @contract_from AND @contract_to
      AND NOT deleted
      AND ref_contract_year_type_id = 1
      AND root_id IN (SELECT id FROM firsts)
      AND id NOT IN (
          SELECT parent_id
          FROM ${build}.contracts
          WHERE parent_id IN (
              SELECT id FROM ${build}.contracts WHERE root_id BETWEEN @contract_from AND @contract_to
          )
            AND (NOT deleted OR id IN (
                SELECT parent_id
                FROM ${build}.contracts
                WHERE root_id BETWEEN @contract_from AND @contract_to
                  AND NOT deleted
            ))
      )
) AS last
INNER JOIN firsts AS first ON first.id = last.root_id
INNER JOIN (
    SELECT root_id, count() AS contract_count
    FROM ${build}.contracts
    WHERE root_id BETWEEN @contract_from AND @contract_to
      AND NOT deleted
      AND root_id IN (SELECT id FROM firsts)
    GROUP BY root_id
) AS chain ON chain.root_id = first.id
LEFT JOIN ${build}.companies AS customer ON customer.bin = first.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = first.supplier_bin
-- The threshold is compared without dividing, in exact decimal arithmetic,
-- so a chain exactly at the threshold is included. Dividing by a negative
-- sum would reverse the comparison.
WHERE if(first.contract_sum > 0,
        toDecimal128(last.contract_sum - first.contract_sum, 2) * 100 >= toDecimal128(@percentage_threshold, 4) * first.contract_sum,
        toDecimal128(last.contract_sum - first.contract_sum, 2) * 100 <= toDecimal128(@percentage_threshold, 4) * first.contract_sum);

-- Every contract of the chains above, for the chain view of one original
-- contract. Rows carry the region of the original contract, the same region
-- the indicator row is read by.
CREATE OR REPLACE TABLE ${build}.contract_sum_increase_contracts
ENGINE = MergeTree
ORDER BY (root_id, contract_id)
AS
SELECT
    c.root_id AS root_id,
    c.id AS contract_id,
    toFloat64(c.contract_sum) AS contract_sum,
    toFloat64(c.fakt_sum) AS fakt_sum,
    c.parent_id AS parent_id,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.crdate AS crdate,
    c.last_update_date AS last_update_date,
    c.fin_year AS fin_year,
    first.region_id AS region_id
FROM ${build}.contracts AS c
INNER JOIN (
    SELECT first_id, any(region_id) AS region_id
    FROM ${build}.contract_sum_increase
    GROUP BY first_id
) AS first ON first.first_id = c.root_id
WHERE c.root_id IN (SELECT first_id FROM ${build}.contract_sum_increase)
  AND NOT c.deleted;
