-- Planned items whose prepayment share is far above what is usual for the
-- same financial year, procurement method, and subject code.
--
-- A group is every active planned item of a root contract with a subject
-- code and a prepayment above zero, by year, method, and code. Groups with
-- fewer than min_group_size items, or in which no item reaches
-- minimum_prepayment, are not compared. Inside a group an item is reported
-- when its prepayment is at least minimum_prepayment and lies at least
-- minimum_robust_deviation scaled median absolute deviations above the group
-- median. A group whose deviation is zero has no scale and reports nothing.
-- Whether the first positive payment came within early_payment_days of
-- signing is context, not a condition.
--
-- Medians are the midpoint of the two middle values, as PERCENTILE_CONT(0.5)
-- defines them, and are kept in decimals: prepayments have two decimal
-- places, so the median has at most three and the deviation at most four.
--
-- The first statement keeps the compared items, so that the group statistics
-- and the result read 0.5M narrow rows instead of joining contracts to
-- planned items three times. Each item belongs to one contract, so items are
-- computed one range of contracts at a time; over all of history the
-- contracts of the join did not fit in memory.
CREATE OR REPLACE TABLE ${build}.anomalous_prepayment_items
ENGINE = MergeTree
ORDER BY (fin_year, fakt_trade_name, ref_enstru_code, contract_id, contract_plan_id)
AS
SELECT
    cp.contract_id AS contract_id,
    cp.id AS contract_plan_id,
    c.fin_year AS fin_year,
    c.fakt_trade_name AS fakt_trade_name,
    trimBoth(cp.ref_enstru_code) AS ref_enstru_code,
    cp.ref_units_code AS ref_units_code,
    cp.prepayment AS prepayment_percentage,
    -- The planned amount, falling back to the alternative sum and then to
    -- price times quantity when the source left it empty.
    multiIf(cp.amount != 0, toFloat64(cp.amount), cp.sum1 != 0, toFloat64(cp.sum1), toFloat64(cp.price) * cp.count) AS plan_amount,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.region_id AS region_id,
    c.crdate AS contract_date,
    -- The signing date, or the creation date when the source has none.
    coalesce(c.sign_date, c.crdate) AS signed_at,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM ${build}.contract_plans AS cp
INNER JOIN (
    SELECT id, fin_year, fakt_trade_name, customer_bin, supplier_bin, region_id, crdate, sign_date,
        trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id BETWEEN @contract_from AND @contract_to
      AND id = root_id
      AND parent_id = 0
      AND id IN (
          SELECT contract_id
          FROM ${build}.contract_plans
          WHERE contract_id BETWEEN @contract_from AND @contract_to
            AND prepayment > 0
      )
) AS c ON c.id = cp.contract_id
WHERE cp.contract_id BETWEEN @contract_from AND @contract_to
  AND NOT cp.is_deleted
  AND cp.is_active
  AND trimBoth(cp.ref_enstru_code) != ''
  AND cp.prepayment > 0;

CREATE OR REPLACE TABLE ${build}.anomalous_prepayment_groups
ENGINE = MergeTree
ORDER BY (fin_year, fakt_trade_name, ref_enstru_code)
AS
SELECT
    g.fin_year AS fin_year,
    g.fakt_trade_name AS fakt_trade_name,
    g.ref_enstru_code AS ref_enstru_code,
    g.group_size AS group_size,
    g.group_max_prepayment AS group_max_prepayment,
    g.group_median_prepayment AS group_median_prepayment,
    toDecimal64(
        quantileExactLow(0.5)(abs(i.prepayment_percentage - g.group_median_prepayment))
        + quantileExactHigh(0.5)(abs(i.prepayment_percentage - g.group_median_prepayment)),
        4
    ) / 2 AS group_mad_prepayment
FROM ${build}.anomalous_prepayment_items AS i
INNER JOIN (
    SELECT
        fin_year,
        fakt_trade_name,
        ref_enstru_code,
        count() AS group_size,
        max(prepayment_percentage) AS group_max_prepayment,
        toDecimal64(
            quantileExactLow(0.5)(prepayment_percentage) + quantileExactHigh(0.5)(prepayment_percentage),
            3
        ) / 2 AS group_median_prepayment
    FROM ${build}.anomalous_prepayment_items
    GROUP BY fin_year, fakt_trade_name, ref_enstru_code
    HAVING group_size >= @min_group_size
      AND group_max_prepayment >= toDecimal64(@minimum_prepayment, 2)
) AS g ON g.fin_year = i.fin_year
    AND g.fakt_trade_name = i.fakt_trade_name
    AND g.ref_enstru_code = i.ref_enstru_code
GROUP BY g.fin_year, g.fakt_trade_name, g.ref_enstru_code, g.group_size, g.group_max_prepayment,
    g.group_median_prepayment;

CREATE OR REPLACE TABLE ${build}.anomalous_prepayment
ENGINE = MergeTree
ORDER BY (contract_id, contract_plan_id)
AS
WITH flagged AS (
    SELECT
        i.*,
        g.group_size AS group_size,
        g.group_max_prepayment AS group_max_prepayment,
        g.group_median_prepayment AS group_median_prepayment,
        g.group_mad_prepayment AS group_mad_prepayment
    FROM ${build}.anomalous_prepayment_items AS i
    INNER JOIN ${build}.anomalous_prepayment_groups AS g ON g.fin_year = i.fin_year
        AND g.fakt_trade_name = i.fakt_trade_name
        AND g.ref_enstru_code = i.ref_enstru_code
    WHERE i.prepayment_percentage >= toDecimal64(@minimum_prepayment, 2)
      AND g.group_mad_prepayment > 0
      -- The deviation is compared without dividing, in exact decimal
      -- arithmetic, so an item exactly on the threshold is included.
      AND toDecimal128(i.prepayment_percentage - g.group_median_prepayment, 4)
          >= toDecimal128(@minimum_robust_deviation, 4) * toDecimal128('1.4826', 4) * g.group_mad_prepayment
)
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(toInt64(f.contract_id), toInt64(f.contract_plan_id)), 11)) AS id,
    f.contract_id AS contract_id,
    f.contract_plan_id AS contract_plan_id,
    f.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    f.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    f.fin_year AS year,
    f.region_id AS region_id,
    f.fakt_trade_name AS fakt_trade_name,
    f.ref_enstru_code AS ref_enstru_code,
    item.name AS ref_enstru_name,
    f.ref_units_code AS ref_units_code,
    toFloat64(f.prepayment_percentage) AS prepayment_percentage,
    f.plan_amount AS plan_amount,
    f.group_size AS group_size,
    toFloat64(f.group_max_prepayment) AS group_max_prepayment,
    toFloat64(f.group_median_prepayment) AS group_median_prepayment,
    toFloat64(f.group_mad_prepayment) AS group_mad_prepayment,
    toFloat64(f.prepayment_percentage - f.group_median_prepayment)
        / (1.4826 * toFloat64(f.group_mad_prepayment)) AS robust_deviation,
    -- Days are calendar days in Asia/Almaty. A contract without a positive
    -- payment or without a date is not early.
    ifNull(
        paid.first_payment_date >= f.signed_at
        AND paid.first_payment_date <= toTimeZone(f.signed_at, 'Asia/Almaty') + toIntervalDay(toInt32(@early_payment_days)),
        false
    ) AS first_payment_within_window,
    f.contract_date AS contract_date,
    f.trd_buy_id AS trd_buy_id,
    f.trd_buy_number_anno AS trd_buy_number_anno
FROM flagged AS f
LEFT JOIN (
    SELECT contract_id, minIf(pay_date, pay_sum > 0) AS first_payment_date
    FROM ${build}.contract_payments
    WHERE contract_id IN (SELECT contract_id FROM flagged)
    GROUP BY contract_id
) AS paid ON paid.contract_id = f.contract_id
LEFT JOIN (
    SELECT contract_id, id, if(desc_ru != '', desc_ru, extra_desc_ru) AS name
    FROM ${build}.contract_plans
    WHERE (contract_id, id) IN (SELECT contract_id, contract_plan_id FROM flagged)
) AS item ON item.contract_id = f.contract_id AND item.id = f.contract_plan_id
LEFT JOIN ${build}.companies AS customer ON customer.bin = f.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = f.supplier_bin
