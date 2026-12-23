-- Planned items priced far above what comparable items cost.
--
-- An item is examined when it belongs to a root contract that is not deleted,
-- has a catalogue code and a unit, counts as signed (as_signed, see the
-- snapshot of planned items), and has a price of at least @min_price. It is
-- compared with its group: the prices of every item that counts as signed and
-- has a positive price in root contracts that are not deleted, of the same
-- catalogue code, unit, and financial year. Groups span the whole country, and
-- a group needs at least @min_group_size prices.
--
-- When the item is one piece, set, or lot (units 796, 839, 704) and its
-- description names a quantity of 2 to 500000 pieces, the price per piece
-- (the item's amount over that quantity) is compared instead, and sets and
-- lots are compared with pieces (unit 796).
--
-- With Q1 and Q3 the quartiles of the group, an item is an anomaly when its
-- compared price is
--
--   * at least Q3 * (Q3 / Q1) ^ @fence_multiplier, and
--   * at least @percentage_threshold percent above the median.
--
-- The first is Tukey's upper fence on the logarithm of the price: one
-- catalogue code covers goods that differ in price several times over, so the
-- spread of the group itself says how far from the others is far. The second
-- decides when the prices of a group hardly differ. Low prices are not
-- anomalies here; the discount indicators examine them.
--
-- The portal's reference price is a median without a distribution. It is shown
-- next to an anomaly where the price report has one with at least three
-- records, and never makes an item an anomaly.

-- Helper: every price that takes part in a group, stored by group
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
      AND as_signed
) AS p
INNER JOIN (
    SELECT id, fin_year
    FROM ${build}.contracts
    WHERE id = root_id
      AND parent_id = 0
      AND NOT deleted
) AS c ON c.id = p.contract_id
-- Items and contracts are both stored by contract: merging them in that order
-- holds neither side in memory.
SETTINGS join_algorithm = 'full_sorting_merge';

-- Helper: the median, the quartiles, and the boundary of every group that is
-- large enough. The median of an even number of prices is the mean of the two
-- middle ones, which has a half tiyn at most, so it is exact with three
-- decimal places. The quartiles are prices of the group.
--
-- The boundary is the lowest price in whole tiyn that meets both conditions of
-- an anomaly. It is what items are compared with and what is shown, so a
-- reader repeats the decision from the numbers on the screen. The fence is
-- computed in floating point and settled to a hundredth of a tiyn before it is
-- rounded up, so that its last bits do not add a tiyn. It is capped above every
-- price a planned item can hold, where a decimal would overflow.
CREATE OR REPLACE TABLE ${build}.anomalous_prices_groups
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year)
AS
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    group_size,
    lower_middle_price,
    upper_middle_price,
    median_price,
    lower_quartile,
    upper_quartile,
    toDecimal128(greatest(
        ceil(toDecimal128(round(least(
            toFloat64(upper_quartile) * pow(toFloat64(upper_quartile) / toFloat64(lower_quartile), @fence_multiplier),
            1e17
        ), 4), 4), 2),
        ceil(toDecimal128(median_price, 9) * (100 + toDecimal128(@percentage_threshold, 4)) / 100, 2)
    ), 2) AS boundary_price
FROM (
    SELECT
        ref_enstru_code,
        ref_units_code,
        year,
        count() AS group_size,
        quantilesExact(0.25, 0.5, 0.75)(price) AS quartiles,
        quantileExactLow(0.5)(price) AS lower_middle_price,
        quartiles[2] AS upper_middle_price,
        (toDecimal128(lower_middle_price, 3) + toDecimal128(upper_middle_price, 3)) / 2 AS median_price,
        quartiles[1] AS lower_quartile,
        quartiles[3] AS upper_quartile
    FROM ${build}.anomalous_prices_items
    GROUP BY ref_enstru_code, ref_units_code, year
    HAVING group_size >= @min_group_size
)
-- A group holds all of its prices until it is finished, so finished groups
-- are passed on in small blocks.
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000;

-- Helper: the item that stands for the median of each group, shown next to an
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
    WHERE i.price = g.lower_middle_price OR i.price = g.upper_middle_price
    GROUP BY ref_enstru_code, ref_units_code, year
);

-- Helper: one row per group with its comparable purchase described,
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
    g.lower_quartile AS lower_quartile,
    g.upper_quartile AS upper_quartile,
    g.boundary_price AS boundary_price,
    m.contract_id AS contract_id,
    m.contract_plan_id AS contract_plan_id,
    m.price AS price,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    p.signed_version AS signed_version,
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
        NOT is_active OR is_deleted AS signed_version,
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

-- One row per anomalous item with its group, the reference price, the parties,
-- every filter dimension, and the comparable purchase, so that neither the list
-- nor the comparison of one anomaly reads anything else.
--
-- The boundary is compared in exact decimals and without dividing: an item of
-- amount a over quantity q is an anomaly when a >= boundary * q. The
-- percentages stored for display are floating point.
--
-- Each row is one planned item, so items are compared one range of
-- contracts at a time; the groups and reference prices are read for each.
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
    a.signed_version AS signed_version,
    -- The group the item was compared with, and the boundary that decided.
    toFloat64(toString(a.group_median)) AS goszakup_median_price,
    (compared_price - goszakup_median_price) * 100 / goszakup_median_price AS goszakup_deviation_pct,
    a.group_size AS goszakup_group_size,
    toFloat64(a.lower_quartile) AS goszakup_lower_quartile,
    toFloat64(a.upper_quartile) AS goszakup_upper_quartile,
    toFloat64(toString(a.boundary_price)) AS goszakup_boundary_price,
    -- Missing when the item has no reference price. The deviation is negative
    -- when the item costs less than the reference price.
    if(a.reference_median > 0, toFloat64(toString(a.reference_median)), NULL) AS enstru_median_price,
    (compared_price - enstru_median_price) * 100 / enstru_median_price AS enstru_deviation_pct,
    -- What backend 3.0.7 and earlier read of this table, so that after a
    -- rollback their list opens on a build of this release. Nothing here reads
    -- these four columns: drop them when such a rollback is no longer possible.
    'goszakup' AS compared_to_source,
    goszakup_median_price AS median_price,
    goszakup_deviation_pct AS deviation_pct,
    CAST(true AS Bool) AS above_median,
    a.median_contract_id AS median_contract_id,
    a.median_contract_plan_id AS median_contract_plan_id,
    a.median_customer_bin AS median_customer_bin,
    a.median_supplier_bin AS median_supplier_bin,
    a.median_ref_enstru_name AS median_ref_enstru_name,
    toFloat64(a.median_contract_price) AS median_contract_price,
    a.median_signed_version AS median_signed_version,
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
        i.signed_version AS signed_version,
        i.customer_bin AS customer_bin,
        i.supplier_bin AS supplier_bin,
        i.region_id AS region_id,
        i.year AS year,
        i.fakt_trade_name AS fakt_trade_name,
        i.contract_date AS contract_date,
        i.trd_buy_id AS trd_buy_id,
        i.trd_buy_number_anno AS trd_buy_number_anno,
        g.group_size AS group_size,
        g.median_price AS group_median,
        g.lower_quartile AS lower_quartile,
        g.upper_quartile AS upper_quartile,
        g.boundary_price AS boundary_price,
        g.contract_id AS median_contract_id,
        g.contract_plan_id AS median_contract_plan_id,
        g.customer_bin AS median_customer_bin,
        g.supplier_bin AS median_supplier_bin,
        g.ref_enstru_name AS median_ref_enstru_name,
        g.price AS median_contract_price,
        g.signed_version AS median_signed_version,
        r.median_price AS reference_median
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
            p.signed_version AS signed_version,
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
                NOT is_active OR is_deleted AS signed_version,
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
              AND as_signed
        ) AS p
        INNER JOIN (
            SELECT
                id, customer_bin, supplier_bin, region_id, fin_year,
                fakt_trade_name, crdate, trd_buy_id, trd_buy_number_anno
            FROM ${build}.contracts
            WHERE id BETWEEN @contract_from AND @contract_to
              AND id = root_id
              AND parent_id = 0
              AND NOT deleted
        ) AS c ON c.id = p.contract_id
        SETTINGS join_algorithm = 'full_sorting_merge'
    ) AS i
    INNER JOIN ${build}.anomalous_prices_medians AS g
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
    -- The compared price is the amount over the quantity, or the price itself.
    WHERE if(i.extracted_quantity > 0, i.amount, i.price)
        >= g.boundary_price * greatest(i.extracted_quantity, 1)
) AS a
LEFT JOIN ${build}.companies AS customer ON customer.bin = a.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = a.supplier_bin
-- Planned items carry free-text descriptions, so memory follows the number of
-- threads and the block size rather than the table size. See the snapshot of
-- planned items.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864
