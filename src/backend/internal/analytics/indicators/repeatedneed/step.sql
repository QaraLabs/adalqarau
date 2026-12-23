-- Repeated need: a customer contracts the same planned item again (same
-- ENSTRU code, unit, description, quantity, and amount, in the same financial
-- year) within 90 days of an earlier paid contract for it. Each later
-- contract is a row, the anchor, with the earlier contracts of its window as
-- evidence.

-- Every planned item a paid root contract was signed for (as_signed, see the
-- snapshot of planned items). Items of one need share
-- need_key, a hash of everything that identifies the need, so that later
-- statements group and join on 16 bytes instead of the description.
--
-- Each item belongs to one contract, so items are computed one range of
-- contracts at a time, and planned items and contracts, both stored by
-- contract, are merged in that order. Over all of history the contracts of a
-- hash join and the set of paid contracts did not fit in memory.
CREATE OR REPLACE TABLE ${build}.repeated_need_items
ENGINE = MergeTree
ORDER BY (need_key, contract_id)
AS
SELECT
    sipHash128(
        c.customer_bin, c.fin_year, p.ref_enstru_code, CAST(p.ref_units_code AS String),
        normalized_description, quantity_millionths, allocated_sum
    ) AS need_key,
    p.contract_id AS contract_id,
    c.crdate AS crdate,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.fin_year AS fin_year,
    c.region_id AS region_id,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    p.ref_enstru_code AS ref_enstru_code,
    CAST(p.ref_units_code AS String) AS ref_units_code,
    -- Every run of whitespace becomes one space, then spaces are trimmed. The
    -- class lists the characters PostgreSQL's \s matches; a no-break space is
    -- not one of them. Single spaces are left alone, which is what makes the
    -- pattern two alternatives: replacing each of them costs most of the time.
    lowerUTF8(trimBoth(replaceRegexpAll(
        concat(p.desc_ru, ' ', p.extra_desc_ru),
        '[\\t\\n\\x0B\\f\\r \\x{1680}\\x{2000}-\\x{2006}\\x{2008}-\\x{200A}\\x{2028}\\x{2029}\\x{205F}\\x{3000}]{2,}|[\\t\\n\\x0B\\f\\r\\x{1680}\\x{2000}-\\x{2006}\\x{2008}-\\x{200A}\\x{2028}\\x{2029}\\x{205F}\\x{3000}]',
        ' '
    ))) AS normalized_description,
    -- The quantity to six decimals, as an integer: converting a float to a
    -- decimal truncates, rounding it first does not.
    toInt64(round(p.count * 1000000)) AS quantity_millionths,
    -- A planned item is worth its amount, else its sum1, else price times
    -- quantity.
    multiIf(
        p.amount != 0, toDecimal128(p.amount, 8),
        p.sum1 != 0, toDecimal128(p.sum1, 8),
        p.price * (toDecimal128(quantity_millionths, 6) / 1000000)
    ) AS plan_amount,
    round(plan_amount, 2) AS allocated_sum
FROM ${build}.contract_plans AS p
INNER JOIN (
    SELECT
        id, customer_bin, supplier_bin, fin_year, region_id,
        assumeNotNull(crdate) AS crdate, trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id BETWEEN @contract_from AND @contract_to
      AND id = root_id
      AND parent_id = 0
      AND crdate IS NOT NULL
) AS c ON c.id = p.contract_id
WHERE p.contract_id BETWEEN @contract_from AND @contract_to
  -- Paid contracts are selected on this side: a subquery on the contracts
  -- would keep them from being read in order.
  AND p.contract_id IN (
      SELECT contract_id
      FROM ${build}.contract_payments
      WHERE contract_id BETWEEN @contract_from AND @contract_to
        AND pay_sum > 0
  )
  AND p.ref_enstru_code != ''
  AND p.as_signed
  AND plan_amount > 0
  AND normalized_description != ''
-- Descriptions are wide, so memory follows the number of threads and the
-- block size. Two threads and small blocks halve the peak on real data.
SETTINGS join_algorithm = 'full_sorting_merge', max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- The contracts of every need that more than one contract has, one row per
-- contract and need. Most needs occur once, so this is a small part of the
-- items, and the pairing below runs on it alone.
CREATE OR REPLACE TABLE ${build}.repeated_need_contracts
ENGINE = MergeTree
ORDER BY (need_key, contract_id)
AS
SELECT
    i.need_key AS need_key,
    i.contract_id AS contract_id,
    i.crdate AS crdate,
    i.customer_bin AS customer_bin,
    i.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    i.fin_year AS fin_year,
    i.region_id AS region_id,
    i.trd_buy_id AS trd_buy_id,
    i.trd_buy_number_anno AS trd_buy_number_anno,
    i.ref_enstru_code AS ref_enstru_code,
    i.ref_units_code AS ref_units_code,
    i.normalized_description AS normalized_description,
    i.quantity_millionths AS quantity_millionths,
    i.allocated_sum AS allocated_sum
FROM (
    SELECT *
    FROM ${build}.repeated_need_items
    WHERE need_key IN (
        SELECT need_key
        FROM ${build}.repeated_need_items
        GROUP BY need_key
        HAVING min(contract_id) != max(contract_id)
    )
    LIMIT 1 BY need_key, contract_id
) AS i
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = i.supplier_bin
-- Items are stored by need, so needs are counted in that order without
-- holding every need of history at once.
SETTINGS optimize_aggregation_in_order = 1;

-- One row per anchor that has an earlier contract for the same need in the
-- 90 days before it. Contracts of the same instant are ordered by identifier.
-- The 90 days are calendar days in Asia/Almaty. A row belongs to its anchor,
-- so anchors are computed one range of contracts at a time: each holds
-- several lists while it is aggregated.
CREATE OR REPLACE TABLE ${build}.repeated_need
ENGINE = MergeTree
ORDER BY evidence_key
AS
WITH
    arraySort(groupUniqArray(p.contract_id)) AS prior_contract_ids,
    arrayFilter(
        supplier -> supplier.1 != '',
        arrayDistinct(arrayConcat(
            [(any(a.supplier_bin), any(a.supplier_name))],
            arraySort(groupUniqArray((p.supplier_bin, p.supplier_name)))
        ))
    ) AS suppliers
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(evidence_key), 11)) AS id,
    lower(hex(MD5(concat(
        toString(a.contract_id), '|', any(a.customer_bin), '|', any(a.ref_enstru_code), '|',
        any(a.ref_units_code), '|', any(a.normalized_description), '|',
        toDecimalString(toDecimal128(any(a.quantity_millionths), 6) / 1000000, 6), '|',
        toDecimalString(any(a.allocated_sum), 2)
    )))) AS evidence_key,
    any(a.customer_bin) AS customer_bin,
    any(customer.name_ru) AS customer_name,
    any(a.ref_enstru_code) AS ref_enstru_code,
    any(a.ref_units_code) AS ref_units_code,
    any(a.normalized_description) AS normalized_description,
    any(a.quantity_millionths) / 1000000 AS quantity,
    toFloat64(any(a.allocated_sum)) AS allocated_sum,
    any(a.fin_year) AS year,
    any(a.region_id) AS region_id,
    a.contract_id AS anchor_contract_id,
    any(a.crdate) AS anchor_contract_date,
    length(prior_contract_ids) + 1 AS contract_count,
    length(suppliers) AS supplier_count,
    -- The anchor first, then the earlier contracts.
    arrayConcat([a.contract_id], prior_contract_ids) AS contract_ids,
    -- The anchor's supplier first, each supplier once.
    arrayMap(supplier -> supplier.1, suppliers) AS supplier_bins,
    arrayMap(supplier -> supplier.2, suppliers) AS supplier_names,
    -- The suppliers with a contract in the region the row is read by, for
    -- company_indicator_counts: a caller of that region must not learn that
    -- another supplier has a contract elsewhere.
    arrayDistinct(arrayConcat(
        [any(a.supplier_bin)], groupUniqArrayIf(p.supplier_bin, p.region_id = a.region_id)
    )) AS region_supplier_bins,
    arraySort(arrayDistinct(arrayConcat(
        [toInt64(toMonth(toTimeZone(any(a.crdate), 'Asia/Almaty')))],
        groupUniqArray(toInt64(toMonth(toTimeZone(p.crdate, 'Asia/Almaty'))))
    ))) AS contract_months,
    arraySort(arrayFilter(x -> x != 0, arrayDistinct(arrayConcat(
        [any(a.trd_buy_id)], groupUniqArray(p.trd_buy_id)
    )))) AS trd_buy_ids,
    arraySort(arrayFilter(x -> x != '', arrayDistinct(arrayConcat(
        [any(a.trd_buy_number_anno)], groupUniqArray(p.trd_buy_number_anno)
    )))) AS trd_buy_number_annos
FROM ${build}.repeated_need_contracts AS a
INNER JOIN (
    SELECT need_key, contract_id, crdate, region_id, supplier_bin, supplier_name, trd_buy_id, trd_buy_number_anno
    FROM ${build}.repeated_need_contracts
) AS p ON p.need_key = a.need_key
LEFT JOIN (
    SELECT bin, name_ru
    FROM ${build}.companies
    WHERE bin IN (SELECT customer_bin FROM ${build}.repeated_need_contracts)
) AS customer ON customer.bin = a.customer_bin
WHERE a.contract_id BETWEEN @contract_from AND @contract_to
  AND p.contract_id != a.contract_id
  AND p.crdate >= toTimeZone(a.crdate, 'Asia/Almaty') - INTERVAL 90 DAY
  AND (p.crdate, p.contract_id) < (a.crdate, a.contract_id)
GROUP BY a.need_key, a.contract_id
