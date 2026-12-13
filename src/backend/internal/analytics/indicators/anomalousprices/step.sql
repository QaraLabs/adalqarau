-- Planned items priced at least @percentage_threshold percent away from what
-- comparable items cost.
--
-- An item is compared when it belongs to a root contract that is not deleted,
-- has a catalogue code and a unit, is active and not deleted, and has a price
-- of at least @min_price. Its price is compared with two medians of the same
-- catalogue code, unit, and financial year:
--
--   * the market median: the median price of every active, not deleted item
--     with a positive price in root contracts that are not deleted, where at
--     least three such items exist. Groups span the whole country.
--   * the reference median: the portal's price report, when it has a positive
--     median and at least three records.
--
-- When the item is one piece, set, or lot (units 796, 839, 704) and its
-- description names a quantity of 2 to 500000 pieces, the price per piece
-- (the item's amount over that quantity) is compared instead, and sets and
-- lots are compared with pieces (unit 796).
--
-- An item is an anomaly when it deviates from either median by the threshold.
-- The market median is the basis when it does, otherwise the reference one.

-- Helper: every price that takes part in a market median, stored by group
-- and price so that a group is finished before the next one starts.
CREATE OR REPLACE TABLE ${build}.anomalous_prices_items
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year, price, contract_plan_id, contract_id)
AS
SELECT
    p.ref_enstru_code AS ref_enstru_code,
    p.ref_units_code AS ref_units_code,
    c.fin_year AS year,
    p.price AS price,
    p.id AS contract_plan_id,
    p.contract_id AS contract_id
FROM (
    SELECT contract_id, id, ref_enstru_code, toString(ref_units_code) AS ref_units_code, price
    FROM ${build}.contract_plans
    WHERE ref_enstru_code != ''
      AND ref_units_code != ''
      AND price > 0
      AND NOT is_deleted
      AND is_active
) AS p
INNER JOIN (
    SELECT id, fin_year
    FROM ${build}.contracts
    WHERE id = root_id
      AND NOT deleted
) AS c ON c.id = p.contract_id
-- Items and contracts are both stored by contract: merging them in that order
-- holds neither side in memory.
SETTINGS join_algorithm = 'full_sorting_merge';

-- Helper: the market median of every group of at least three prices. The
-- median of an even number of prices is the mean of the two middle ones, which
-- has a half tiyn at most, so it is exact with three decimal places.
CREATE OR REPLACE TABLE ${build}.anomalous_prices_groups
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year)
AS
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    count() AS group_size,
    quantileExactLow(0.5)(price) AS lower_price,
    quantileExactHigh(0.5)(price) AS upper_price,
    (toDecimal128(lower_price, 3) + toDecimal128(upper_price, 3)) / 2 AS median_price
FROM ${build}.anomalous_prices_items
GROUP BY ref_enstru_code, ref_units_code, year
HAVING group_size >= 3
-- A group holds all of its prices until it is finished, so finished groups
-- are passed on in small blocks.
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000;

-- Helper: the item that stands for each market median, shown next to an
-- anomaly as the comparable purchase. It is the item priced nearest to the
-- median. The two middle prices are equally near, and among the items at
-- those prices the one with the smallest identifier is taken.
CREATE OR REPLACE TABLE ${build}.anomalous_prices_median_items
ENGINE = MergeTree
ORDER BY (contract_id, contract_plan_id)
AS
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    nearest.1 AS contract_plan_id,
    nearest.2 AS contract_id,
    nearest.3 AS price
FROM (
    SELECT
        i.ref_enstru_code AS ref_enstru_code,
        i.ref_units_code AS ref_units_code,
        i.year AS year,
        min((i.contract_plan_id, i.contract_id, i.price)) AS nearest
    FROM ${build}.anomalous_prices_items AS i
    INNER JOIN ${build}.anomalous_prices_groups AS g
        ON g.ref_enstru_code = i.ref_enstru_code
        AND g.ref_units_code = i.ref_units_code
        AND g.year = i.year
    WHERE i.price = g.lower_price OR i.price = g.upper_price
    GROUP BY ref_enstru_code, ref_units_code, year
);

-- Helper: one row per market median with its comparable purchase described,
-- so the step below reads everything about a group from one small table.
CREATE OR REPLACE TABLE ${build}.anomalous_prices_medians
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year)
AS
SELECT
    g.ref_enstru_code AS ref_enstru_code,
    g.ref_units_code AS ref_units_code,
    g.year AS year,
    g.group_size AS group_size,
    g.median_price AS median_price,
    m.contract_id AS contract_id,
    m.contract_plan_id AS contract_plan_id,
    m.price AS price,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    multiIf(
        p.description != '' AND p.extra_description != '', concat(p.description, ' — ', p.extra_description),
        p.description != '', p.description,
        p.extra_description
    ) AS ref_enstru_name
FROM ${build}.anomalous_prices_groups AS g
INNER JOIN ${build}.anomalous_prices_median_items AS m
    ON m.ref_enstru_code = g.ref_enstru_code
    AND m.ref_units_code = g.ref_units_code
    AND m.year = g.year
INNER JOIN (
    SELECT
        contract_id,
        id,
        trim(BOTH ' ' FROM desc_ru) AS description,
        trim(BOTH ' ' FROM extra_desc_ru) AS extra_description
    FROM ${build}.contract_plans
    WHERE (contract_id, id) IN (SELECT contract_id, contract_plan_id FROM ${build}.anomalous_prices_median_items)
) AS p ON p.contract_id = m.contract_id AND p.id = m.contract_plan_id
INNER JOIN (
    SELECT id, customer_bin, supplier_bin
    FROM ${build}.contracts
    WHERE id IN (SELECT contract_id FROM ${build}.anomalous_prices_median_items)
) AS c ON c.id = m.contract_id;

-- One row per anomalous item with both comparisons, the parties, every filter
-- dimension, and the comparable purchase of the market median, so that neither
-- the list nor the comparison of one anomaly reads anything else.
--
-- Thresholds are compared in exact decimals and without dividing: an item
-- priced a over quantity q deviates from median m by the threshold t when
-- |a - m * q| * 100 >= t * m * q. The percentages stored for display are
-- floating point.
--
-- Each row is one planned item, so items are compared one range of
-- contracts at a time; the medians and reference prices are read for each.
CREATE OR REPLACE TABLE ${build}.anomalous_prices
ENGINE = MergeTree
ORDER BY (contract_id, contract_plan_id)
AS
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(toInt64(a.contract_id), toInt64(a.contract_plan_id)), 11)) AS id,
    a.contract_id AS contract_id,
    a.contract_plan_id AS contract_plan_id,
    a.ref_enstru_code AS ref_enstru_code,
    a.ref_enstru_name AS ref_enstru_name,
    a.ref_units_code AS ref_units_code,
    toFloat64(a.price) AS actual_price,
    a.extracted_quantity AS extracted_quantity,
    if(a.extracted_quantity > 0, toFloat64(a.amount) / a.extracted_quantity, actual_price) AS compared_price,
    a.compared_unit_code AS compared_unit_code,
    if(a.extracted_quantity > 0, 'effective compared price from description', 'actual price') AS compared_to,
    if(a.over_market, 'goszakup', 'enstru') AS compared_to_source,
    -- The comparison that made the item an anomaly.
    if(a.over_market, goszakup_median_price, enstru_median_price) AS median_price,
    if(a.over_market, goszakup_deviation_pct, enstru_deviation_pct) AS deviation_pct,
    if(a.over_market, a.above_market, a.above_reference) AS above_median,
    -- Missing when the item has no group, or no reference price, to compare with.
    if(a.group_size > 0, toFloat64(toString(a.market_median)), NULL) AS goszakup_median_price,
    abs(compared_price - goszakup_median_price) * 100 / goszakup_median_price AS goszakup_deviation_pct,
    a.group_size AS goszakup_group_size,
    if(a.reference_median > 0, toFloat64(toString(a.reference_median)), NULL) AS enstru_median_price,
    abs(compared_price - enstru_median_price) * 100 / enstru_median_price AS enstru_deviation_pct,
    -- The comparable purchase of the market median; empty unless the market
    -- median is the basis.
    if(a.over_market, a.median_contract_id, 0) AS median_contract_id,
    if(a.over_market, a.median_contract_plan_id, 0) AS median_contract_plan_id,
    if(a.over_market, a.median_customer_bin, '') AS median_customer_bin,
    if(a.over_market, a.median_supplier_bin, '') AS median_supplier_bin,
    if(a.over_market, a.median_ref_enstru_name, '') AS median_ref_enstru_name,
    if(a.over_market, toFloat64(a.median_contract_price), 0) AS median_contract_price,
    a.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    a.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    a.region_id AS region_id,
    a.year AS year,
    a.fakt_trade_name AS fakt_trade_name,
    a.contract_date AS contract_date,
    a.trd_buy_id AS trd_buy_id,
    a.trd_buy_number_anno AS trd_buy_number_anno
FROM (
    SELECT
        i.contract_id AS contract_id,
        i.contract_plan_id AS contract_plan_id,
        i.ref_enstru_code AS ref_enstru_code,
        i.ref_enstru_name AS ref_enstru_name,
        i.ref_units_code AS ref_units_code,
        i.price AS price,
        i.amount AS amount,
        i.extracted_quantity AS extracted_quantity,
        i.compared_unit_code AS compared_unit_code,
        i.customer_bin AS customer_bin,
        i.supplier_bin AS supplier_bin,
        i.region_id AS region_id,
        i.year AS year,
        i.fakt_trade_name AS fakt_trade_name,
        i.contract_date AS contract_date,
        i.trd_buy_id AS trd_buy_id,
        i.trd_buy_number_anno AS trd_buy_number_anno,
        g.group_size AS group_size,
        g.median_price AS market_median,
        g.contract_id AS median_contract_id,
        g.contract_plan_id AS median_contract_plan_id,
        g.customer_bin AS median_customer_bin,
        g.supplier_bin AS median_supplier_bin,
        g.ref_enstru_name AS median_ref_enstru_name,
        g.price AS median_contract_price,
        r.median_price AS reference_median,
        -- The compared price is numerator over quantity.
        if(i.extracted_quantity > 0, i.amount, i.price) AS numerator,
        greatest(i.extracted_quantity, 1) AS quantity,
        toDecimal128(g.median_price * quantity, 3) AS market_total,
        toDecimal256(r.median_price, 19) * quantity AS reference_total,
        g.group_size > 0
            AND abs(toDecimal128(numerator, 3) - market_total) * 100
                >= toDecimal128(@percentage_threshold, 4) * market_total AS over_market,
        r.median_price > 0
            AND abs(toDecimal256(numerator, 19) - reference_total) * 100
                >= toDecimal256(@percentage_threshold, 4) * reference_total AS over_reference,
        toDecimal128(numerator, 3) >= market_total AS above_market,
        toDecimal256(numerator, 19) >= reference_total AS above_reference
    FROM (
        SELECT
            p.contract_id AS contract_id,
            p.id AS contract_plan_id,
            p.ref_enstru_code AS ref_enstru_code,
            p.ref_enstru_name AS ref_enstru_name,
            p.ref_units_code AS ref_units_code,
            p.price AS price,
            p.amount AS amount,
            p.extracted_quantity AS extracted_quantity,
            if(p.extracted_quantity > 0 AND p.ref_units_code IN ('839', '704'), '796', p.ref_units_code) AS compared_unit_code,
            c.customer_bin AS customer_bin,
            c.supplier_bin AS supplier_bin,
            c.region_id AS region_id,
            c.fin_year AS year,
            c.fakt_trade_name AS fakt_trade_name,
            c.crdate AS contract_date,
            c.trd_buy_id AS trd_buy_id,
            c.trd_buy_number_anno AS trd_buy_number_anno
        FROM (
            SELECT
                contract_id,
                id,
                ref_enstru_code,
                toString(ref_units_code) AS ref_units_code,
                price,
                amount,
                trim(BOTH ' ' FROM desc_ru) AS description,
                trim(BOTH ' ' FROM extra_desc_ru) AS extra_description,
                multiIf(
                    description != '' AND extra_description != '', concat(description, ' — ', extra_description),
                    description != '', description,
                    extra_description
                ) AS ref_enstru_name,
                -- The first number in the description that is followed by a
                -- word for pieces, with its separators removed: "1 000 шт".
                -- Guarded by if() so ClickHouse short-circuit evaluation skips
                -- UTF-8 lowercasing and regex extraction on non-qualifying rows.
                if(
                    count = 1 AND ref_units_code IN ('796', '839', '704') AND amount > 0,
                    replaceRegexpAll(
                        extract(
                            lowerUTF8(ref_enstru_name),
                            '(?i)([0-9][0-9[:space:].,]*[0-9]|[0-9])[[:space:]]*(?:экземпляр|экземпляров|экз\\.?|штук|шт\\.?|дана|данасы)'
                        ),
                        '[^0-9]', ''
                    ),
                    ''
                ) AS quantity_digits,
                -- 0 when the description does not turn the price into a price
                -- per piece.
                if(
                    quantity_digits != ''
                        AND length(quantity_digits) <= 18
                        AND toUInt64OrZero(quantity_digits) BETWEEN 2 AND 500000,
                    toUInt64OrZero(quantity_digits),
                    0
                ) AS extracted_quantity
            FROM ${build}.contract_plans
            WHERE contract_id BETWEEN @contract_from AND @contract_to
              AND ref_enstru_code != ''
              AND ref_units_code != ''
              AND price >= toDecimal128(@min_price, 2)
              AND NOT is_deleted
              AND is_active
        ) AS p
        INNER JOIN (
            SELECT
                id, customer_bin, supplier_bin, region_id, fin_year,
                fakt_trade_name, crdate, trd_buy_id, trd_buy_number_anno
            FROM ${build}.contracts
            WHERE id BETWEEN @contract_from AND @contract_to
              AND id = root_id
              AND NOT deleted
        ) AS c ON c.id = p.contract_id
        SETTINGS join_algorithm = 'full_sorting_merge'
    ) AS i
    LEFT JOIN ${build}.anomalous_prices_medians AS g
        ON g.ref_enstru_code = i.ref_enstru_code
        AND g.ref_units_code = i.compared_unit_code
        AND g.year = i.year
    LEFT JOIN (
        SELECT ref_enstru_code, toString(ref_units_code) AS ref_units_code, year, median_price
        FROM ${build}.reference_prices
        WHERE median_price > 0
          AND record_count >= 3
    ) AS r
        ON r.ref_enstru_code = i.ref_enstru_code
        AND r.ref_units_code = i.compared_unit_code
        AND r.year = i.year
    WHERE over_market OR over_reference
) AS a
LEFT JOIN ${build}.companies AS customer ON customer.bin = a.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = a.supplier_bin
-- Planned items carry free-text descriptions, so memory follows the number of
-- threads and the block size rather than the table size. See the snapshot of
-- planned items.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864
