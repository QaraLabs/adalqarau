-- Root contracts awarded by a competitive method and signed below the sum of
-- their planned items as signed (as_signed, see the snapshot of planned items)
-- by more than nothing but less than @percentage_threshold percent. Customer
-- and supplier names, the tender reference, and every filter dimension are
-- stored on the row so that reads never join back to facts.
--
-- The competitive methods are part of the definition, not a threshold: a
-- near-zero discount is only a signal where bidders were expected to compete.
-- Direct awards and methods not listed here are out of scope.
--
-- Candidates are narrowed to eligible root contracts before plans are
-- aggregated, as in super_dumping.
CREATE OR REPLACE TABLE ${build}.minimal_dumping
ENGINE = MergeTree
ORDER BY id
AS
WITH candidates AS (
    SELECT *
    FROM ${build}.contracts
    WHERE id = root_id
      AND parent_id = 0
      AND NOT deleted
      AND contract_sum > 0
      AND (contract_sum >= toDecimal128(@sum_threshold, 2) OR fakt_sum >= toDecimal128(@sum_threshold, 2))
      AND fakt_trade_name IN (
          'Запрос ценовых предложений',
          'Запрос ценовых предложений (не ГЗ new)',
          'Открытый конкурс',
          'Конкурс по приобретению товаров, связанных с обеспечением питания воспитанников и обучающихся',
          'Конкурс с использованием рейтингово-балльной системы',
          'Тендер',
          'Аукцион',
          'Аукцион (не ГЗ)',
          'Конкурс по приобретению услуг по организации питания воспитанников и обучающихся'
      )
)
SELECT
    c.id AS id,
    toFloat64(toDecimal128(p.total_planned - c.contract_sum, 12) * 100 / p.total_planned) AS dumping_percentage,
    toFloat64(p.total_planned) AS total_planned_sum,
    toFloat64(c.contract_sum) AS total_contract_sum,
    c.fakt_trade_name AS fakt_trade_name,
    c.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    c.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    c.region_id AS region_id,
    c.fin_year AS year,
    c.crdate AS contract_date,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM candidates AS c
INNER JOIN (
    SELECT contract_id, toDecimal128(sum(amount), 2) AS total_planned
    FROM ${build}.contract_plans
    WHERE amount > 0
      AND as_signed
      AND contract_id IN (SELECT id FROM candidates)
    GROUP BY contract_id
) AS p ON p.contract_id = c.id
LEFT JOIN ${build}.companies AS customer ON customer.bin = c.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = c.supplier_bin
-- A contract at its planned amount has no discount and is not a row.
WHERE p.total_planned > c.contract_sum
  -- The threshold is compared without dividing, in exact decimal arithmetic.
  -- A contract exactly at the threshold is excluded: the band is open above.
  AND (p.total_planned - c.contract_sum) * 100 < toDecimal128(@percentage_threshold, 4) * p.total_planned
