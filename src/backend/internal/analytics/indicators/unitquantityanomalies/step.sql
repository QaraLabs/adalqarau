-- Planned items whose unit price stands out among the items of the same
-- catalogue code, unit, and financial year: the price is at least
-- @zscore_threshold sample standard deviations away from the mean of a group
-- of at least @min_group_size items.
--
-- An item is compared when it belongs to a root contract of the one-year
-- purchase type, has a catalogue code and a unit, counts as signed (as_signed,
-- see the snapshot of planned items), and has a positive quantity and a
-- positive sum. Its sum is the planned
-- amount, or the alternative sum when the amount is zero, or price times
-- quantity when both are zero. The unit price is the sum over the quantity.
-- Groups span the whole country.

-- Every compared item, stored by group. This is the comparison evidence of an
-- anomaly: the items of its group, with the parties of each, so that reads
-- never join.
CREATE OR REPLACE TABLE ${build}.unit_quantity_anomalies_items
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year, contract_id, contract_plan_id)
AS
SELECT
    i.contract_id AS contract_id,
    i.contract_plan_id AS contract_plan_id,
    i.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    i.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    i.region_id AS region_id,
    i.year AS year,
    i.ref_enstru_code AS ref_enstru_code,
    multiIf(
        i.description != '' AND i.extra_description != '', concat(i.description, ' — ', i.extra_description),
        i.description != '', i.description,
        i.extra_description
    ) AS ref_enstru_name,
    i.ref_units_code AS ref_units_code,
    i.quantity AS quantity,
    -- The sum has eight decimal places, and converting such a decimal to a
    -- float directly is off in the last digits for large amounts. Its text
    -- converts exactly.
    toFloat64(toString(i.plan_sum)) AS amount,
    -- Divided in decimals, as PostgreSQL does in numeric: a float division
    -- of equal prices bought in different quantities lands a bit either side
    -- of the price, and that spread alone made groups of one price select
    -- every item. A quantity too small for six decimal places keeps the
    -- float division.
    if(round(i.quantity, 6) = 0, amount / i.quantity,
        toFloat64(toString(i.plan_sum / toDecimal128OrZero(toString(round(i.quantity, 6)), 6)))) AS unit_price
FROM (
    SELECT
        p.contract_id AS contract_id,
        p.contract_plan_id AS contract_plan_id,
        p.ref_enstru_code AS ref_enstru_code,
        p.ref_units_code AS ref_units_code,
        p.quantity AS quantity,
        p.plan_sum AS plan_sum,
        p.description AS description,
        p.extra_description AS extra_description,
        c.customer_bin AS customer_bin,
        c.supplier_bin AS supplier_bin,
        c.region_id AS region_id,
        c.fin_year AS year
    FROM (
        SELECT
            contract_id,
            id AS contract_plan_id,
            ref_enstru_code,
            ref_units_code,
            count AS quantity,
            multiIf(
                amount != 0, toDecimal128(amount, 8),
                sum1 != 0, toDecimal128(sum1, 8),
                -- A quantity that does not fit a decimal makes the sum zero,
                -- and the item is left out below.
                price * toDecimal128OrZero(toString(round(count, 6)), 6)
            ) AS plan_sum,
            trim(BOTH ' ' FROM desc_ru) AS description,
            trim(BOTH ' ' FROM extra_desc_ru) AS extra_description
        FROM ${build}.contract_plans
        WHERE ref_enstru_code != ''
          AND ref_units_code != ''
          AND as_signed
          AND count > 0
          AND plan_sum > 0
    ) AS p
    INNER JOIN (
        SELECT id, customer_bin, supplier_bin, region_id, fin_year
        FROM ${build}.contracts
        WHERE id = root_id
          AND parent_id = 0
          AND ref_contract_year_type_id = 1
          AND ref_contract_type_id = 1
    ) AS c ON c.id = p.contract_id
    -- Items and contracts are both stored by contract: merging them in that
    -- order holds neither side in memory.
    SETTINGS join_algorithm = 'full_sorting_merge'
) AS i
LEFT JOIN ${build}.companies AS customer ON customer.bin = i.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = i.supplier_bin
-- Planned items carry free-text descriptions, so memory follows the number of
-- threads and the block size rather than the table size; see the snapshot of
-- planned items.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

-- Helper: the groups large and varied enough to compare prices in. Items are
-- stored by group, so each group is finished before the next one starts.
CREATE OR REPLACE TABLE ${build}.unit_quantity_anomalies_groups
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, year)
AS
SELECT
    ref_enstru_code,
    ref_units_code,
    year,
    count() AS group_size,
    avg(unit_price) AS group_avg_unit_price,
    -- The stable variant: prices in one group can differ by many orders of
    -- magnitude, and the plain one loses digits there.
    stddevSampStable(unit_price) AS group_stddev_unit_price
FROM ${build}.unit_quantity_anomalies_items
GROUP BY ref_enstru_code, ref_units_code, year
HAVING group_size >= @min_group_size
   AND group_stddev_unit_price > 0
SETTINGS optimize_aggregation_in_order = 1;

-- One row per anomalous item, with the statistics of its group and the
-- contract's trade method, date, and tender reference.
CREATE OR REPLACE TABLE ${build}.unit_quantity_anomalies
ENGINE = MergeTree
ORDER BY (contract_id, contract_plan_id)
AS
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(toInt64(a.contract_id), toInt64(a.contract_plan_id)), 11)) AS id,
    a.contract_id AS contract_id,
    a.contract_plan_id AS contract_plan_id,
    a.customer_bin AS customer_bin,
    a.customer_name AS customer_name,
    a.supplier_bin AS supplier_bin,
    a.supplier_name AS supplier_name,
    a.year AS year,
    a.region_id AS region_id,
    c.fakt_trade_name AS fakt_trade_name,
    a.ref_enstru_code AS ref_enstru_code,
    a.ref_enstru_name AS ref_enstru_name,
    a.ref_units_code AS ref_units_code,
    a.quantity AS quantity,
    a.amount AS amount,
    a.unit_price AS unit_price,
    a.group_avg_unit_price AS group_avg_unit_price,
    a.group_stddev_unit_price AS group_stddev_unit_price,
    a.zscore AS zscore,
    abs(a.zscore) AS zscore_abs,
    a.group_size AS group_size,
    c.crdate AS contract_date,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM (
    SELECT
        i.*,
        g.group_size AS group_size,
        g.group_avg_unit_price AS group_avg_unit_price,
        g.group_stddev_unit_price AS group_stddev_unit_price,
        (i.unit_price - g.group_avg_unit_price) / g.group_stddev_unit_price AS zscore
    FROM ${build}.unit_quantity_anomalies_items AS i
    INNER JOIN ${build}.unit_quantity_anomalies_groups AS g
        ON g.ref_enstru_code = i.ref_enstru_code
        AND g.ref_units_code = i.ref_units_code
        AND g.year = i.year
    WHERE abs(zscore) >= @zscore_threshold
) AS a
INNER JOIN (
    SELECT id, fakt_trade_name, crdate, trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id IN (
        SELECT i.contract_id
        FROM ${build}.unit_quantity_anomalies_items AS i
        INNER JOIN ${build}.unit_quantity_anomalies_groups AS g
            ON g.ref_enstru_code = i.ref_enstru_code
            AND g.ref_units_code = i.ref_units_code
            AND g.year = i.year
        WHERE abs((i.unit_price - g.group_avg_unit_price) / g.group_stddev_unit_price) >= @zscore_threshold
    )
) AS c ON c.id = a.contract_id
