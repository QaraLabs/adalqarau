-- Multi-supplier fragmentation: a customer buys the same item (ENSTRU code,
-- unit, description) through small direct awards several times within 30
-- days, from at least three contracts or at least two suppliers. Every day on
-- which such a contract was created closes one 30-day window, and each
-- window that qualifies is a row.

-- The planned items small one-year direct-award root contracts were signed for
-- (as_signed, see the snapshot of planned items). Items of one purchase share
-- item_key, a hash of what identifies the purchase, so that later statements
-- group and join on 16 bytes instead of the description. Nothing is aggregated
-- here: summing per contract and item would hold every description in memory at
-- once. Each item belongs to one contract, so items are computed one range of
-- contracts at a time, merging planned items and contracts in the order both
-- are stored in.
CREATE OR REPLACE TABLE ${build}.multi_supplier_fragmentation_items
ENGINE = MergeTree
ORDER BY (item_key, contract_id)
AS
SELECT
    sipHash128(
        c.customer_bin, c.region_id, c.fakt_trade_name, p.ref_enstru_code,
        CAST(p.ref_units_code AS String) AS ref_units_code, normalized_description
    ) AS item_key,
    p.contract_id AS contract_id,
    -- The item as the source spells it; a contract's items are summed per
    -- spelling.
    sipHash64(p.desc_ru, p.extra_desc_ru) AS spelling,
    -- The day of the contract in Asia/Almaty; windows are whole days.
    toDate(toTimeZone(c.crdate, 'Asia/Almaty')) AS contract_day,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.region_id AS region_id,
    c.fakt_trade_name AS fakt_trade_name,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    p.ref_enstru_code AS ref_enstru_code,
    ref_units_code,
    trimBoth(p.desc_ru) AS ref_enstru_desc,
    trimBoth(p.extra_desc_ru) AS ref_enstru_extra_desc,
    -- Every run of whitespace becomes one space, then spaces are trimmed. The
    -- class lists the characters PostgreSQL's \s matches; a no-break space is
    -- not one of them. Single spaces are left alone, which is what makes the
    -- pattern two alternatives: replacing each of them costs most of the time.
    lowerUTF8(trimBoth(replaceRegexpAll(
        concat(p.desc_ru, ' ', p.extra_desc_ru),
        '[\\t\\n\\x0B\\f\\r \\x{1680}\\x{2000}-\\x{2006}\\x{2008}-\\x{200A}\\x{2028}\\x{2029}\\x{205F}\\x{3000}]{2,}|[\\t\\n\\x0B\\f\\r\\x{1680}\\x{2000}-\\x{2006}\\x{2008}-\\x{200A}\\x{2028}\\x{2029}\\x{205F}\\x{3000}]',
        ' '
    ))) AS normalized_description,
    -- A planned item is worth its amount, else its sum1, else price times
    -- quantity. The quantity is taken to six decimals through an integer,
    -- because converting a float to a decimal truncates.
    multiIf(
        p.amount != 0, toDecimal128(p.amount, 8),
        p.sum1 != 0, toDecimal128(p.sum1, 8),
        p.price * (toDecimal128(toInt64(round(p.count * 1000000)), 6) / 1000000)
    ) AS amount
FROM ${build}.contract_plans AS p
INNER JOIN (
    SELECT
        id, customer_bin, supplier_bin, region_id, fakt_trade_name,
        assumeNotNull(crdate) AS crdate, trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id BETWEEN @contract_from AND @contract_to
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
      AND crdate IS NOT NULL
      AND ref_contract_year_type_id = 1
      AND ref_contract_type_id = 1
      AND CAST(fakt_trade_name AS String) IN (
          'Из одного источника путем прямого заключения договора',
          'Из одного источника путем прямого заключения договора (не ГЗ)',
          'Из одного источника путем прямого заключения договора по питанию обучающихся'
      )
      -- The signed or the actual sum is within the limits. A sum the source
      -- does not have is stored as 0 and says nothing about the limits.
      AND (
          contract_sum > 0 AND contract_sum BETWEEN toDecimal128(@contract_fragmentation_min_sum, 2) AND toDecimal128(@contract_fragmentation_max_sum, 2)
          OR fakt_sum > 0 AND fakt_sum BETWEEN toDecimal128(@contract_fragmentation_min_sum, 2) AND toDecimal128(@contract_fragmentation_max_sum, 2)
      )
) AS c ON c.id = p.contract_id
WHERE p.contract_id BETWEEN @contract_from AND @contract_to
  AND p.as_signed
  AND trimBoth(p.ref_enstru_code) != ''
  AND amount > 0
-- Descriptions are wide, so memory follows the number of threads and the
-- block size.
SETTINGS join_algorithm = 'full_sorting_merge', max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- The statement above leaves items in many parts, a few for each range of
-- contracts. The statements below read their tables in order, which handles
-- each part in a stream of its own, so memory would grow with the number of
-- parts; a table is merged into one part before it is read.
OPTIMIZE TABLE ${build}.multi_supplier_fragmentation_items FINAL;

-- The items of purchases that could qualify in some window: over all time
-- they have at least three contracts or at least two suppliers. Most
-- purchases do not, so the windows below are built from a small table. A
-- contract's items are summed per spelling here.
CREATE OR REPLACE TABLE ${build}.multi_supplier_fragmentation_members
ENGINE = MergeTree
ORDER BY (item_key, contract_day, contract_id)
AS
SELECT i.*, supplier.name_ru AS supplier_name
FROM (
    SELECT
        item_key,
        contract_id,
        spelling,
        any(contract_day) AS contract_day,
        any(customer_bin) AS customer_bin,
        any(supplier_bin) AS supplier_bin,
        any(region_id) AS region_id,
        any(fakt_trade_name) AS fakt_trade_name,
        any(trd_buy_id) AS trd_buy_id,
        any(trd_buy_number_anno) AS trd_buy_number_anno,
        any(ref_enstru_code) AS ref_enstru_code,
        any(ref_units_code) AS ref_units_code,
        any(ref_enstru_desc) AS ref_enstru_desc,
        any(ref_enstru_extra_desc) AS ref_enstru_extra_desc,
        any(normalized_description) AS normalized_description,
        sum(amount) AS amount
    FROM ${build}.multi_supplier_fragmentation_items
    WHERE item_key IN (
        SELECT item_key
        FROM ${build}.multi_supplier_fragmentation_items
        GROUP BY item_key
        HAVING uniqExact(contract_id) >= 3
            OR uniqExactIf(supplier_bin, supplier_bin != '') >= 2
    )
    GROUP BY item_key, contract_id, spelling
) AS i
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = i.supplier_bin
-- Items are stored by purchase and contract, so both aggregations run in
-- that order instead of holding every purchase of history at once.
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- Members are written in parts of one insert block each; see the items above.
OPTIMIZE TABLE ${build}.multi_supplier_fragmentation_members FINAL;

-- Every member of every window: the window closed by each day on which a
-- member contract was created, and the members created in its 30 days,
-- stored by window so that windows are then aggregated one after another.
--
-- A purchase recurs every year, so matching members on the purchase alone
-- pairs each window with every year of history. A member is matched on its
-- 30-day bucket instead: the window ending on day e reaches back to day
-- e - 29, so its members lie in the bucket of e or the one before, and each
-- pairing is found exactly once. Both sides are sorted for the merge, and
-- sorts spill to disk beyond 128 MiB.
--
-- A row belongs to its member's contract, so rows are computed one range of
-- contracts at a time. The windows a range's members can fall in end in
-- their own bucket or the next, so only windows that end there are formed.
CREATE OR REPLACE TABLE ${build}.multi_supplier_fragmentation_window_members
ENGINE = MergeTree
ORDER BY (item_key, end_day)
AS
SELECT m.item_key AS item_key, a.end_day AS end_day, m.* EXCEPT (item_key, bucket)
FROM (
    SELECT
        item_key,
        contract_day AS end_day,
        arrayJoin([intDiv(toRelativeDayNum(contract_day), 30) - 1, intDiv(toRelativeDayNum(contract_day), 30)]) AS bucket
    FROM ${build}.multi_supplier_fragmentation_members
    WHERE (item_key, intDiv(toRelativeDayNum(contract_day), 30)) IN (
        SELECT item_key, arrayJoin([intDiv(toRelativeDayNum(contract_day), 30), intDiv(toRelativeDayNum(contract_day), 30) + 1])
        FROM ${build}.multi_supplier_fragmentation_members
        WHERE contract_id BETWEEN @contract_from AND @contract_to
    )
    GROUP BY item_key, contract_day
) AS a
INNER JOIN (
    SELECT *, intDiv(toRelativeDayNum(contract_day), 30) AS bucket
    FROM ${build}.multi_supplier_fragmentation_members
    WHERE contract_id BETWEEN @contract_from AND @contract_to
) AS m ON m.item_key = a.item_key AND m.bucket = a.bucket
WHERE m.contract_day BETWEEN a.end_day - 29 AND a.end_day
SETTINGS join_algorithm = 'full_sorting_merge', max_bytes_before_external_sort = 134217728,
    optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000,
    max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- Window members are written in parts too; see the items above.
OPTIMIZE TABLE ${build}.multi_supplier_fragmentation_window_members FINAL;

-- One row per qualifying window: the day that closes it and the 29 days
-- before. The same thresholds that select purchases apply inside the window,
-- together with the minimum planned sum. Members are stored by window, so
-- each window is finished before the next starts. A purchase key fixes the
-- customer, region, method, code, unit, and description, so any member tells
-- them.
CREATE OR REPLACE TABLE ${build}.multi_supplier_fragmentation
ENGINE = MergeTree
ORDER BY evidence_key
AS
SELECT
    w.id AS id,
    w.evidence_key AS evidence_key,
    w.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    w.* EXCEPT (id, evidence_key, customer_bin, item_key, end_day)
FROM (
    WITH
        arraySort(arrayFilter(
            supplier -> supplier.1 != '',
            groupUniqArray((supplier_bin, supplier_name))
        )) AS suppliers
    SELECT
        item_key,
        end_day,
        -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
        toInt64(bitShiftRight(sipHash64(evidence_key), 11)) AS id,
        lower(hex(MD5(concat(
            any(customer_bin), '|', toString(any(region_id)), '|', toString(toYear(end_day)), '|',
            any(fakt_trade_name), '|', any(ref_enstru_code), '|', any(ref_units_code), '|',
            any(normalized_description), '|', toString(end_day)
        )))) AS evidence_key,
        any(customer_bin) AS customer_bin,
        any(ref_enstru_code) AS ref_enstru_code,
        any(ref_units_code) AS ref_units_code,
        max(multiIf(
            ref_enstru_desc != '' AND ref_enstru_extra_desc != '',
            concat(ref_enstru_desc, ' — ', ref_enstru_extra_desc),
            ref_enstru_desc != '', ref_enstru_desc,
            ref_enstru_extra_desc
        )) AS ref_enstru_name,
        max(ref_enstru_desc) AS ref_enstru_desc,
        max(ref_enstru_extra_desc) AS ref_enstru_extra_desc,
        any(normalized_description) AS normalized_description,
        CAST(any(fakt_trade_name) AS String) AS fakt_trade_name,
        any(region_id) AS region_id,
        toYear(end_day) AS year,
        toMonth(end_day - 29) AS month_start,
        toMonth(end_day) AS month_end,
        -- The first instant of the window's first and last day in Asia/Almaty.
        toDateTime(end_day - 29, 'Asia/Almaty') AS window_start,
        toDateTime(end_day, 'Asia/Almaty') AS window_end,
        toFloat64(sum(amount)) AS total_sum,
        -- The mean planned sum of the window's items; the name is PostgreSQL's.
        toFloat64(sum(amount)) / count() AS avg_month_sum,
        uniqExact(toStartOfMonth(contract_day)) AS months_count,
        uniqExact(contract_id) AS contract_count,
        length(suppliers) AS supplier_count,
        arraySort(groupUniqArray(contract_id)) AS contract_ids,
        arrayMap(supplier -> supplier.1, suppliers) AS supplier_bins,
        arrayMap(supplier -> supplier.2, suppliers) AS supplier_names,
        arraySort(groupUniqArray(toInt64(toMonth(contract_day)))) AS contract_months,
        arraySort(groupUniqArrayIf(trd_buy_id, trd_buy_id != 0)) AS trd_buy_ids,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS trd_buy_number_annos
    FROM ${build}.multi_supplier_fragmentation_window_members
    GROUP BY item_key, end_day
    HAVING sum(amount) >= toDecimal128(@contract_fragmentation_min_sum, 2)
       AND (contract_count >= 3 OR supplier_count >= 2)
) AS w
LEFT JOIN ${build}.companies AS customer ON customer.bin = w.customer_bin
-- Aggregates are named after the columns they read; inside an expression a
-- name means the column.
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000,
    prefer_column_name_to_alias = 1
