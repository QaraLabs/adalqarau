-- Root contracts that were paid although no act exists anywhere in their
-- chain, in procurement methods where acts are normally ingested.
--
-- A cell is a financial year and a procurement method. Only cells with at
-- least min_cell_contracts root contracts, of which at least the share
-- act_coverage_threshold have a non-deleted act in their chain, are trusted:
-- elsewhere a missing act says nothing. Inside a trusted cell a contract is
-- reported when it is worth at least minimum_contract_sum, its payments have
-- a positive net total, and either its first positive payment falls within
-- early_payment_days after signing or the net total reaches the share
-- paid_share_threshold of the contract sum.
--
-- Payments are those of the root record only.
--
-- The first statement records which chains have an act, the second keeps
-- the contracts of trusted cells that are large enough and have no act in a
-- helper table, so that payments and planned items are then aggregated for a
-- few thousand contracts instead of all.
--
-- Chains with an act: the root of every contract that has a non-deleted act.
-- An act of an amendment counts for the whole chain. Each row comes from one
-- contract, so the table is filled one range of contracts at a time, and a
-- root can appear more than once. Root contracts are then merged with it in
-- the order both are stored in: as sets, the chains of all history did not
-- fit in memory.
CREATE OR REPLACE TABLE ${build}.payment_without_act_chains
ENGINE = MergeTree
ORDER BY root_id
AS
SELECT DISTINCT if(root_id = 0, id, root_id) AS root_id
FROM ${build}.contracts
WHERE id BETWEEN @contract_from AND @contract_to
  AND id IN (
      SELECT contract_id
      FROM ${build}.contract_acts
      WHERE contract_id BETWEEN @contract_from AND @contract_to
        AND NOT is_deleted
  );

CREATE OR REPLACE TABLE ${build}.payment_without_act_candidates
ENGINE = MergeTree
ORDER BY id
AS
WITH roots AS (
    SELECT
        c.id AS id,
        c.customer_bin AS customer_bin,
        c.supplier_bin AS supplier_bin,
        c.fin_year AS fin_year,
        c.region_id AS region_id,
        c.fakt_trade_name AS fakt_trade_name,
        c.contract_sum AS contract_sum,
        c.crdate AS crdate,
        c.sign_date AS sign_date,
        c.trd_buy_id AS trd_buy_id,
        c.trd_buy_number_anno AS trd_buy_number_anno,
        h.root_id != 0 AS has_act
    FROM ${build}.contracts AS c
    -- A root can be listed more than once; ANY takes one.
    LEFT ANY JOIN ${build}.payment_without_act_chains AS h ON h.root_id = c.id
    WHERE c.id = c.root_id
      AND c.parent_id = 0
      AND NOT c.deleted
    SETTINGS join_algorithm = 'full_sorting_merge'
),
cells AS (
    SELECT
        fin_year,
        fakt_trade_name,
        count() AS coverage_contract_count,
        countIf(has_act) AS coverage_act_contract_count
    FROM roots
    GROUP BY fin_year, fakt_trade_name
    HAVING coverage_contract_count >= @min_cell_contracts
      -- Compared without dividing, so a cell exactly on the threshold counts.
      AND coverage_act_contract_count >= toDecimal128(@act_coverage_threshold, 4) * coverage_contract_count
)
SELECT
    c.id AS id,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.fin_year AS fin_year,
    c.region_id AS region_id,
    c.fakt_trade_name AS fakt_trade_name,
    c.contract_sum AS contract_sum,
    c.crdate AS crdate,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    -- The signing date, or the creation date when the source has none.
    coalesce(c.sign_date, c.crdate) AS signed_at,
    cells.coverage_contract_count AS coverage_contract_count,
    cells.coverage_act_contract_count AS coverage_act_contract_count
FROM roots AS c
INNER JOIN cells ON cells.fin_year = c.fin_year AND cells.fakt_trade_name = c.fakt_trade_name
WHERE c.contract_sum >= toDecimal128(@minimum_contract_sum, 2)
  AND NOT c.has_act;

CREATE OR REPLACE TABLE ${build}.payment_without_act
ENGINE = MergeTree
ORDER BY contract_id
AS
WITH flagged AS (
    SELECT c.*, p.paid_sum AS paid_sum, p.first_payment_date AS first_payment_date
    FROM ${build}.payment_without_act_candidates AS c
    INNER JOIN (
        SELECT
            contract_id,
            toDecimal128(sum(pay_sum), 2) AS paid_sum,
            minIf(pay_date, pay_sum > 0) AS first_payment_date
        FROM ${build}.contract_payments
        WHERE contract_id IN (SELECT id FROM ${build}.payment_without_act_candidates)
        GROUP BY contract_id
    ) AS p ON p.contract_id = c.id
    WHERE p.paid_sum > 0
      AND (
          (
              p.first_payment_date >= c.signed_at
              -- Days are calendar days in Asia/Almaty.
              AND p.first_payment_date <= toTimeZone(c.signed_at, 'Asia/Almaty') + toIntervalDay(toInt32(@early_payment_days))
          )
          OR p.paid_sum >= c.contract_sum * toDecimal128(@paid_share_threshold, 4)
      )
)
SELECT
    c.id AS contract_id,
    c.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    c.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    c.fin_year AS year,
    c.region_id AS region_id,
    c.fakt_trade_name AS fakt_trade_name,
    tru.code AS ref_enstru_code,
    tru.name AS ref_enstru_name,
    tru.unit AS ref_units_code,
    toInt64(tru.code_count) AS enstru_code_count,
    toFloat64(c.contract_sum) AS contract_sum,
    toFloat64(c.paid_sum) AS paid_sum,
    toFloat64(c.paid_sum) / toFloat64(c.contract_sum) AS paid_share,
    c.first_payment_date AS first_payment_date,
    (toUnixTimestamp(c.first_payment_date) - toUnixTimestamp(c.signed_at)) / 86400 AS first_payment_days,
    c.coverage_act_contract_count / c.coverage_contract_count AS act_coverage,
    c.coverage_contract_count AS coverage_contract_count,
    c.coverage_act_contract_count AS coverage_act_contract_count,
    c.crdate AS contract_date,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM flagged AS c
LEFT JOIN (
    -- The subject of the contract, when all planned items it was signed for
    -- (as_signed, see the snapshot of planned items) name one code and one
    -- unit, and the number of distinct codes they name, so a contract of
    -- several subjects can be told from one without any. A contract without
    -- coded items has no row and reads 0.
    SELECT
        contract_id,
        if(uniqExact(plan_code, plan_unit) = 1, min(plan_code), '') AS code,
        if(uniqExact(plan_code, plan_unit) = 1, min(plan_name), '') AS name,
        if(uniqExact(plan_code, plan_unit) = 1, min(plan_unit), '') AS unit,
        uniqExact(plan_code) AS code_count
    FROM (
        SELECT
            contract_id,
            trimBoth(ref_enstru_code) AS plan_code,
            if(desc_ru != '', desc_ru, extra_desc_ru) AS plan_name,
            ref_units_code AS plan_unit
        FROM ${build}.contract_plans
        WHERE as_signed
          AND trimBoth(ref_enstru_code) != ''
          AND contract_id IN (SELECT id FROM ${build}.payment_without_act_candidates)
    )
    GROUP BY contract_id
) AS tru ON tru.contract_id = c.id
LEFT JOIN ${build}.companies AS customer ON customer.bin = c.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = c.supplier_bin
