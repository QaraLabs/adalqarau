-- Direct-award concentration: within one customer, financial year, and
-- four-character ENSTRU prefix, most of the planned money goes through direct
-- awards and most of that to one supplier.
--
-- The thresholds are constants of the definition, not business configuration:
-- at least 3 direct contracts with the supplier, at least 10,000,000 awarded
-- directly in the category, at least 70% of the category awarded directly,
-- and at least 60% of the direct amount with the supplier.

-- Every planned item a root contract was signed for (as_signed, see the
-- snapshot of planned items) with what the later statements need from its
-- contract. The join carries one narrow row per contract; aggregating plans per
-- contract first costs twice the memory. Planned items and contracts are both
-- stored by contract, so they are merged in that order: a hash join held every
-- root contract in memory.
CREATE OR REPLACE TABLE ${build}.direct_award_concentration_items
ENGINE = MergeTree
ORDER BY (customer_bin, fin_year, ref_enstru_prefix, supplier_bin, contract_id)
AS
SELECT
    c.customer_bin AS customer_bin,
    c.fin_year AS fin_year,
    substringUTF8(trimBoth(p.ref_enstru_code), 1, 4) AS ref_enstru_prefix,
    c.supplier_bin AS supplier_bin,
    p.contract_id AS contract_id,
    c.is_direct AS is_direct,
    c.fakt_trade_name AS fakt_trade_name,
    c.region_id AS region_id,
    c.crdate AS crdate,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    -- A planned item is worth its amount, else its sum1, else price times
    -- quantity. The quantity is taken to six decimals through an integer,
    -- because converting a float to a decimal truncates.
    multiIf(
        p.amount != 0, toDecimal128(p.amount, 8),
        p.sum1 != 0, toDecimal128(p.sum1, 8),
        p.price * (toDecimal128(toInt64(round(p.count * 1000000)), 6) / 1000000)
    ) AS plan_amount
FROM ${build}.contract_plans AS p
INNER JOIN (
    SELECT
        id, customer_bin, supplier_bin, fin_year, fakt_trade_name, region_id,
        crdate, trd_buy_id, trd_buy_number_anno,
        CAST(fakt_trade_name AS String) IN (
            'Из одного источника путем прямого заключения договора',
            'Из одного источника путем прямого заключения договора (не ГЗ)',
            'Из одного источника путем прямого заключения договора по питанию обучающихся'
        ) AS is_direct
    FROM ${build}.contracts
    WHERE id = root_id
      AND parent_id = 0
) AS c ON c.id = p.contract_id
WHERE trimBoth(p.ref_enstru_code) != ''
  AND p.as_signed
  AND plan_amount > 0
SETTINGS join_algorithm = 'full_sorting_merge';

-- Categories with enough direct money and a high enough direct share. Shares
-- are compared without dividing, in exact decimal arithmetic, so a category
-- exactly on a threshold is included. Items are stored by category, so each
-- category is finished before the next starts.
CREATE OR REPLACE TABLE ${build}.direct_award_concentration_categories
ENGINE = MergeTree
ORDER BY (customer_bin, fin_year, ref_enstru_prefix)
AS
SELECT
    customer_bin,
    fin_year,
    ref_enstru_prefix,
    sum(plan_amount) AS category_total_amount,
    sumIf(plan_amount, is_direct) AS category_direct_amount
FROM ${build}.direct_award_concentration_items
GROUP BY customer_bin, fin_year, ref_enstru_prefix
HAVING category_direct_amount >= 10000000
   AND category_direct_amount * 10 >= category_total_amount * 7
SETTINGS optimize_aggregation_in_order = 1;

-- One row per supplier that holds enough of a qualifying category. The
-- supplier's direct contracts are the evidence; their regions, months, and
-- tenders are stored as lists so that reads filter without joining back to
-- contracts.
CREATE OR REPLACE TABLE ${build}.direct_award_concentration
ENGINE = MergeTree
ORDER BY evidence_key
AS
WITH suppliers AS (
    SELECT
        customer_bin, fin_year, ref_enstru_prefix, supplier_bin,
        sum(plan_amount) AS direct_amount,
        uniqExact(contract_id) AS supplier_contract_count,
        arraySort(groupUniqArray(contract_id)) AS contract_ids,
        arraySort(groupUniqArray(CAST(fakt_trade_name AS String))) AS methods,
        arraySort(groupUniqArray(toInt64(region_id))) AS region_ids,
        arraySort(groupUniqArrayIf(
            toInt64(toMonth(toTimeZone(assumeNotNull(crdate), 'Asia/Almaty'))), crdate IS NOT NULL
        )) AS contract_months,
        arraySort(groupUniqArrayIf(trd_buy_id, trd_buy_id != 0)) AS trd_buy_ids,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS trd_buy_number_annos
    FROM ${build}.direct_award_concentration_items
    WHERE is_direct
      AND (customer_bin, fin_year, ref_enstru_prefix) IN (
          SELECT customer_bin, fin_year, ref_enstru_prefix
          FROM ${build}.direct_award_concentration_categories
      )
    GROUP BY customer_bin, fin_year, ref_enstru_prefix, supplier_bin
),
cells AS (
    SELECT
        s.*,
        c.category_direct_amount AS category_direct_amount,
        c.category_total_amount AS category_total_amount,
        -- A contract has one supplier, so the category's direct contracts are
        -- the sum over its suppliers, including contracts without a supplier.
        sum(s.supplier_contract_count) OVER category AS direct_contract_count,
        countIf(s.supplier_bin != '') OVER category AS supplier_count
    FROM suppliers AS s
    INNER JOIN ${build}.direct_award_concentration_categories AS c
        ON c.customer_bin = s.customer_bin
       AND c.fin_year = s.fin_year
       AND c.ref_enstru_prefix = s.ref_enstru_prefix
    WINDOW category AS (PARTITION BY s.customer_bin, s.fin_year, s.ref_enstru_prefix)
)
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(evidence_key), 11)) AS id,
    lower(hex(MD5(concat(v.customer_bin, '|', v.supplier_bin, '|', toString(v.fin_year), '|', v.ref_enstru_prefix)))) AS evidence_key,
    v.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    v.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    v.ref_enstru_prefix AS ref_enstru_prefix,
    v.fin_year AS fin_year,
    -- The region of the contracts when they share one, else 0.
    if(length(v.region_ids) = 1, v.region_ids[1], 0) AS region_id,
    v.region_ids AS region_ids,
    toFloat64(v.direct_amount) AS direct_amount,
    toFloat64(v.category_direct_amount) AS category_direct_amount,
    toFloat64(v.category_total_amount) AS category_total_amount,
    toFloat64(v.direct_amount) / toFloat64(v.category_direct_amount) AS supplier_share,
    toFloat64(v.category_direct_amount) / toFloat64(v.category_total_amount) AS strict_direct_share,
    v.supplier_contract_count AS supplier_contract_count,
    v.direct_contract_count AS direct_contract_count,
    v.supplier_count AS supplier_count,
    v.contract_ids AS contract_ids,
    v.methods AS methods,
    v.contract_months AS contract_months,
    v.trd_buy_ids AS trd_buy_ids,
    v.trd_buy_number_annos AS trd_buy_number_annos
FROM cells AS v
LEFT JOIN ${build}.companies AS customer ON customer.bin = v.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = v.supplier_bin
WHERE v.supplier_bin != ''
  AND v.supplier_contract_count >= 3
  AND v.direct_amount * 10 >= v.category_direct_amount * 6
