-- Contract fragmentation: one customer paying one supplier for one TRU code
-- through at least two small direct-award contracts inside one block of
-- month_range calendar months.
--
-- A payment is split over the contract's planned items as signed (as_signed,
-- see the snapshot of planned items) in proportion to their planned amounts, so
-- each TRU code receives its share of the money. Groups are keyed by (customer,
-- supplier, region, contract year, trade method, TRU code, month block). The
-- year is the contract's creation year and the month is the payment's month,
-- both in Asia/Almaty.
--
-- Helper: every prorated payment day of every eligible contract, including
-- the groups that turn out to hold a single contract. Eligible contracts are
-- selected first, so plans and payments are read only for them. Every row
-- comes from one contract, so the helper is computed one range of contracts
-- at a time: the eligible contracts, their shares, and their payments are
-- each held in memory, and over all of history they did not fit.
CREATE OR REPLACE TABLE ${build}.contract_fragmentation_base
ENGINE = MergeTree
ORDER BY (group_id, contract_id, pay_day)
AS
WITH
    toUInt8(@month_range) AS month_range,
    eligible AS (
        SELECT
            id, customer_bin, supplier_bin, region_id, fakt_trade_name, contract_number_sys,
            contract_sum, fakt_sum, trd_buy_id, trd_buy_number_anno,
            toDate(toTimeZone(assumeNotNull(crdate), 'Asia/Almaty')) AS contract_day
        FROM ${build}.contracts
        WHERE id BETWEEN @contract_from AND @contract_to
          AND id = root_id
          AND parent_id = 0
          AND NOT deleted
          AND ref_contract_year_type_id = 1
          AND ref_contract_type_id = 1
          -- The group year comes from the creation date.
          AND crdate IS NOT NULL
          -- The signed or the actual sum is within the limits. A sum the source
          -- does not have is stored as 0 and says nothing about the limits.
          AND (
              contract_sum > 0 AND contract_sum BETWEEN toDecimal128(@min_sum, 2) AND toDecimal128(@max_sum, 2)
              OR fakt_sum > 0 AND fakt_sum BETWEEN toDecimal128(@min_sum, 2) AND toDecimal128(@max_sum, 2)
          )
          -- Direct awards; the backend's indicator.DirectAwardTradeMethods.
          AND fakt_trade_name IN (
              'Из одного источника путем прямого заключения договора',
              'Из одного источника путем прямого заключения договора (не ГЗ)',
              'Из одного источника путем прямого заключения договора по питанию обучающихся'
          )
    ),
    -- Planned amount per TRU code of a contract, next to the contract total.
    shares AS (
        SELECT
            contract_id,
            ref_enstru_code,
            toDecimal128(sum(plan_amount), 2) AS code_amount,
            toDecimal128(sum(code_amount) OVER (PARTITION BY contract_id), 2) AS total_amount
        FROM (
            SELECT
                contract_id,
                ref_enstru_code,
                -- The first non-zero of amount, sum1, and price * count. The
                -- quantity is a float in the source, so the last resort is
                -- rounded to tiyn.
                multiIf(
                    amount != 0, toDecimal128(amount, 2),
                    sum1 != 0, toDecimal128(sum1, 2),
                    isFinite(count) AND abs(count) < 1e12, toDecimal128(round(toFloat64(price) * count, 2), 2),
                    toDecimal128(0, 2)
                ) AS plan_amount
            FROM ${build}.contract_plans
            WHERE contract_id BETWEEN @contract_from AND @contract_to
              AND contract_id IN (SELECT id FROM eligible)
              AND as_signed
              AND trimBoth(ref_enstru_code) != ''
              AND plan_amount > 0
        )
        GROUP BY contract_id, ref_enstru_code
    ),
    -- Positive payments per contract and Almaty day.
    payments AS (
        SELECT
            contract_id,
            toDate(toTimeZone(assumeNotNull(pay_date), 'Asia/Almaty')) AS pay_day,
            toDecimal128(sum(pay_sum), 2) AS day_sum
        FROM ${build}.contract_payments
        WHERE contract_id BETWEEN @contract_from AND @contract_to
          AND pay_sum > 0
          AND contract_id IN (SELECT id FROM eligible)
        GROUP BY contract_id, pay_day
    )
SELECT
    -- Stable across builds: the same group keeps its identifier as long as its
    -- key and the month range do not change.
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(
        c.customer_bin, c.supplier_bin, s.ref_enstru_code, toUInt16(c.region_id), toUInt16(year),
        toUInt8(month_start), toUInt8(month_end), toString(c.fakt_trade_name)
    ), 11)) AS group_id,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.region_id AS region_id,
    toYear(c.contract_day) AS year,
    c.fakt_trade_name AS fakt_trade_name,
    s.ref_enstru_code AS ref_enstru_code,
    toMonth(p.pay_day) AS month,
    intDiv(month - 1, month_range) * month_range + 1 AS month_start,
    least(month_start + month_range - 1, 12) AS month_end,
    c.id AS contract_id,
    c.contract_number_sys AS contract_number_sys,
    c.contract_day AS contract_day,
    c.contract_sum AS contract_sum,
    c.fakt_sum AS fakt_sum,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    p.pay_day AS pay_day,
    -- Exact to 14 decimal places; the widening keeps the product from
    -- overflowing before the division.
    toDecimal256(p.day_sum, 12) * s.code_amount / s.total_amount AS amount
FROM payments AS p
INNER JOIN shares AS s ON s.contract_id = p.contract_id
INNER JOIN eligible AS c ON c.id = p.contract_id;

-- Helper: the display name of each TRU code, the longest description any
-- signed item with a positive amount gives it. Equal lengths are settled by
-- the text itself, so the choice does not depend on row order.
CREATE OR REPLACE TABLE ${build}.contract_fragmentation_names
ENGINE = MergeTree
ORDER BY ref_enstru_code
AS
SELECT
    ref_enstru_code,
    argMax((name, description, extra_description), (lengthUTF8(name), name, description)) AS best
FROM (
    SELECT
        ref_enstru_code,
        trimBoth(desc_ru) AS description,
        trimBoth(extra_desc_ru) AS extra_description,
        multiIf(
            description != '' AND extra_description != '', concat(description, ' — ', extra_description),
            description != '', description,
            extra_description
        ) AS name
    FROM ${build}.contract_plans
    WHERE ref_enstru_code IN (SELECT ref_enstru_code FROM ${build}.contract_fragmentation_base)
      AND as_signed
      AND name != ''
      -- The same positive planned amount the shares require.
      AND multiIf(
          amount != 0, toDecimal128(amount, 2),
          sum1 != 0, toDecimal128(sum1, 2),
          isFinite(count) AND abs(count) < 1e12, toDecimal128(round(toFloat64(price) * count, 2), 2),
          toDecimal128(0, 2)
      ) > 0
)
GROUP BY ref_enstru_code
-- Descriptions are wide free text, so memory follows the number of threads and
-- the block size: 0.12 GiB this way on the 2025 slice against 0.38 GiB with
-- the defaults.
SETTINGS max_threads = 2, max_block_size = 8192;

-- One row per group with at least two contracts. Names, the months of the
-- block, and the identifiers readers search by are stored on the row so that
-- reads never join.
CREATE OR REPLACE TABLE ${build}.contract_fragmentation
ENGINE = MergeTree
ORDER BY id
AS
SELECT
    g.group_id AS id,
    g.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    customer.full_name_ru AS customer_full_name,
    g.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    supplier.full_name_ru AS supplier_full_name,
    g.ref_enstru_code AS ref_enstru_code,
    names.best.1 AS ref_enstru_name,
    names.best.2 AS ref_enstru_desc,
    names.best.3 AS ref_enstru_extra_desc,
    g.fakt_trade_name AS fakt_trade_name,
    g.region_id AS region_id,
    g.year AS year,
    g.month_start AS month_start,
    g.month_end AS month_end,
    range(toInt64(g.month_start), toInt64(g.month_end) + 1) AS block_months,
    toFloat64(g.total) AS total_sum,
    toFloat64(g.total) / g.months_count AS avg_month_sum,
    g.months_count AS months_count,
    g.contract_count AS contract_count,
    -- Money paid in each calendar month; missing when the month has no payment.
    g.month_sum_01 AS month_sum_01,
    g.month_sum_02 AS month_sum_02,
    g.month_sum_03 AS month_sum_03,
    g.month_sum_04 AS month_sum_04,
    g.month_sum_05 AS month_sum_05,
    g.month_sum_06 AS month_sum_06,
    g.month_sum_07 AS month_sum_07,
    g.month_sum_08 AS month_sum_08,
    g.month_sum_09 AS month_sum_09,
    g.month_sum_10 AS month_sum_10,
    g.month_sum_11 AS month_sum_11,
    g.month_sum_12 AS month_sum_12,
    g.contract_ids AS contract_ids,
    g.trd_buy_ids AS trd_buy_ids,
    g.trd_buy_numbers_anno AS trd_buy_numbers_anno
FROM (
    SELECT
        group_id, customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        month_start, month_end,
        sum(amount) AS total,
        uniqExact(month) AS months_count,
        uniqExact(contract_id) AS contract_count,
        if(countIf(month = 1) > 0, toFloat64(sumIf(amount, month = 1)), NULL) AS month_sum_01,
        if(countIf(month = 2) > 0, toFloat64(sumIf(amount, month = 2)), NULL) AS month_sum_02,
        if(countIf(month = 3) > 0, toFloat64(sumIf(amount, month = 3)), NULL) AS month_sum_03,
        if(countIf(month = 4) > 0, toFloat64(sumIf(amount, month = 4)), NULL) AS month_sum_04,
        if(countIf(month = 5) > 0, toFloat64(sumIf(amount, month = 5)), NULL) AS month_sum_05,
        if(countIf(month = 6) > 0, toFloat64(sumIf(amount, month = 6)), NULL) AS month_sum_06,
        if(countIf(month = 7) > 0, toFloat64(sumIf(amount, month = 7)), NULL) AS month_sum_07,
        if(countIf(month = 8) > 0, toFloat64(sumIf(amount, month = 8)), NULL) AS month_sum_08,
        if(countIf(month = 9) > 0, toFloat64(sumIf(amount, month = 9)), NULL) AS month_sum_09,
        if(countIf(month = 10) > 0, toFloat64(sumIf(amount, month = 10)), NULL) AS month_sum_10,
        if(countIf(month = 11) > 0, toFloat64(sumIf(amount, month = 11)), NULL) AS month_sum_11,
        if(countIf(month = 12) > 0, toFloat64(sumIf(amount, month = 12)), NULL) AS month_sum_12,
        arraySort(groupUniqArray(contract_id)) AS contract_ids,
        arraySort(groupUniqArrayIf(trd_buy_id, trd_buy_id != 0)) AS trd_buy_ids,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS trd_buy_numbers_anno
    FROM ${build}.contract_fragmentation_base
    -- Most candidate groups hold one contract. They are dropped with two
    -- integers of state per group before the full aggregation, which would
    -- otherwise hold every state for every candidate at once.
    WHERE group_id IN (
        SELECT group_id
        FROM ${build}.contract_fragmentation_base
        GROUP BY group_id
        HAVING min(contract_id) != max(contract_id)
    )
    GROUP BY
        group_id, customer_bin, supplier_bin, region_id, year, fakt_trade_name, ref_enstru_code,
        month_start, month_end
) AS g
LEFT JOIN ${build}.contract_fragmentation_names AS names ON names.ref_enstru_code = g.ref_enstru_code
LEFT JOIN ${build}.companies AS customer ON customer.bin = g.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = g.supplier_bin
-- The helper is stored by group, so groups are aggregated in that order and
-- each is finished before the next starts. Every group holds a few dozen
-- states, so the finished groups are passed on in small blocks; with the
-- default blocks, and without the order, the groups of all history were held
-- at once and did not fit.
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- The contracts of each group, with the money each received for the group's
-- TRU code inside the block and the day of its last payment there.
CREATE OR REPLACE TABLE ${build}.contract_fragmentation_contracts
ENGINE = MergeTree
ORDER BY (group_id, contract_id)
AS
SELECT
    group_id,
    contract_id,
    any(region_id) AS region_id,
    any(contract_number_sys) AS contract_number_sys,
    toString(any(contract_day)) AS contract_date,
    toFloat64(any(contract_sum)) AS contract_sum,
    toFloat64(any(fakt_sum)) AS fakt_sum,
    toFloat64(sum(amount)) AS pay_sum,
    toString(max(pay_day)) AS pay_date,
    any(trd_buy_id) AS trd_buy_id,
    any(trd_buy_number_anno) AS trd_buy_number_anno
FROM ${build}.contract_fragmentation_base
WHERE group_id IN (SELECT id FROM ${build}.contract_fragmentation)
GROUP BY group_id, contract_id
SETTINGS optimize_aggregation_in_order = 1;

-- The prorated payments behind each contract of a group, one row per day.
CREATE OR REPLACE TABLE ${build}.contract_fragmentation_payments
ENGINE = MergeTree
ORDER BY (group_id, contract_id, pay_date)
AS
SELECT
    group_id,
    contract_id,
    region_id,
    toString(pay_day) AS pay_date,
    toFloat64(amount) AS pay_sum
FROM ${build}.contract_fragmentation_base
WHERE group_id IN (SELECT id FROM ${build}.contract_fragmentation)
