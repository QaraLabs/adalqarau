-- Contracts whose first positive payment was made on or after the reference
-- date and before @payment_days days had passed. The reference date is the
-- signing date, or the creation date when the source has no signing date.
--
-- Eligible contracts are concluded (status 390) one-year (year type 1)
-- contracts of the base type (type 1) for a customer or supplier subject
-- (subject types 2 and 3), not deleted, at or above @sum_threshold by
-- contract or actual sum. These identifiers are part of the definition, not
-- thresholds. Amendments are eligible like root contracts.
--
-- Names, the tender reference, and every filter dimension are stored on the
-- row so that reads never join back to facts.
CREATE OR REPLACE TABLE ${build}.accelerated_payments
ENGINE = MergeTree
ORDER BY id
AS
WITH candidates AS (
    SELECT *, coalesce(sign_date, crdate) AS reference_date
    FROM ${build}.contracts
    WHERE ref_contract_status_id = 390
      AND NOT deleted
      AND ref_contract_year_type_id = 1
      AND ref_contract_type_id = 1
      AND ref_subject_type_id IN (2, 3)
      AND (contract_sum >= toDecimal128(@sum_threshold, 2) OR fakt_sum >= toDecimal128(@sum_threshold, 2))
      AND reference_date IS NOT NULL
)
SELECT
    c.id AS id,
    c.contract_number_sys AS contract_number_sys,
    c.reference_date AS reference_date,
    f.pay_date AS pay_date,
    toFloat64(f.pay_sum) AS pay_sum,
    a.act_types AS act_types,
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
    -- The earliest payment inside the window. When several payments share
    -- that instant the largest is kept, so the row does not depend on the
    -- order payments arrived in.
    SELECT
        p.contract_id AS contract_id,
        argMin(p.pay_date, (p.pay_date, negate(p.pay_sum))) AS pay_date,
        argMin(p.pay_sum, (p.pay_date, negate(p.pay_sum))) AS pay_sum
    FROM ${build}.contract_payments AS p
    INNER JOIN (SELECT id, reference_date FROM candidates) AS w ON w.id = p.contract_id
    WHERE p.pay_sum > 0
      AND p.pay_date >= w.reference_date
      -- The window is counted in calendar days of Asia/Almaty.
      AND p.pay_date < addDays(toTimeZone(assumeNotNull(w.reference_date), 'Asia/Almaty'), toInt32(@payment_days))
    GROUP BY p.contract_id
) AS f ON f.contract_id = c.id
LEFT JOIN (
    -- Types of the contract's acts that are not deleted, one entry per act.
    -- Evidence for the reviewer: an early payment with no act is the stronger
    -- signal.
    SELECT contract_id, arraySort(groupArray(type_act)) AS act_types
    FROM ${build}.contract_acts
    WHERE NOT is_deleted
      AND type_act != 0
      AND contract_id IN (SELECT id FROM candidates)
    GROUP BY contract_id
) AS a ON a.contract_id = c.id
LEFT JOIN ${build}.companies AS customer ON customer.bin = c.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = c.supplier_bin
