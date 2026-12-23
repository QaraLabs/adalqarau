-- Planned items repeated inside one contract: at least @min_duplicate_count
-- items of a root contract of the one-year purchase type that share the
-- catalogue code, unit, description, price, quantity, and sum.
--
-- An item counts when it has a catalogue code, counts as signed (as_signed, see
-- the snapshot of planned items), and has a positive sum. Its sum is the
-- planned amount, or the alternative sum when the amount is zero, or price
-- times quantity when both are zero. Descriptions are compared without regard
-- to letter case and spacing, prices to the tiyn, and quantities to six decimal
-- places.

-- Helper: the repeated items. Items are first matched on their short
-- attributes alone, so that the long descriptions are normalised and compared
-- only for the few items that can still be repeated. The match is a window
-- over items in stored order, which needs far less memory here than grouping
-- every item of every contract. A group never spans contracts, so the helper
-- is computed one range of contracts at a time: the windows still held every
-- item of history at once.
CREATE OR REPLACE TABLE ${build}.duplicate_plan_costs_base
ENGINE = MergeTree
ORDER BY (contract_id, group_plan_id, contract_plan_id)
AS
WITH eligible AS (
    SELECT
        contract_id,
        id AS contract_plan_id,
        ref_enstru_code,
        ref_units_code,
        price,
        round(count, 6) AS quantity,
        multiIf(
            amount != 0, toDecimal128(amount, 8),
            sum1 != 0, toDecimal128(sum1, 8),
            -- A quantity that does not fit a decimal makes the sum zero, and
            -- the item is left out below.
            price * toDecimal128OrZero(toString(round(count, 6)), 6)
        ) AS plan_sum,
        trim(BOTH ' ' FROM desc_ru) AS description,
        trim(BOTH ' ' FROM extra_desc_ru) AS extra_description
    FROM ${build}.contract_plans
    WHERE contract_id BETWEEN @contract_from AND @contract_to
      AND ref_enstru_code != ''
      AND as_signed
      AND plan_sum > 0
      AND contract_id IN (
          SELECT id
          FROM ${build}.contracts
          WHERE id BETWEEN @contract_from AND @contract_to
            AND id = root_id
            AND parent_id = 0
            AND ref_contract_year_type_id = 1
            AND ref_contract_type_id = 1
      )
)
SELECT
    contract_id,
    group_plan_id,
    contract_plan_id,
    ref_enstru_code,
    ref_enstru_name,
    ref_units_code,
    normalized_description,
    price AS plan_price,
    quantity AS plan_quantity,
    plan_sum
FROM (
    SELECT
        contract_id,
        contract_plan_id,
        ref_enstru_code,
        ref_units_code,
        price,
        quantity,
        plan_sum,
        multiIf(
            description != '' AND extra_description != '', concat(description, ' — ', extra_description),
            description != '', description,
            extra_description
        ) AS ref_enstru_name,
        lowerUTF8(trim(BOTH ' ' FROM replaceRegexpAll(
            concat(description, ' ', extra_description), '\\s+', ' '
        ))) AS normalized_description,
        count() OVER same_item AS duplicate_count,
        -- A group is named by its first item.
        min(contract_plan_id) OVER same_item AS group_plan_id
    FROM eligible
    WHERE (contract_id, contract_plan_id) IN (
        SELECT contract_id, contract_plan_id
        FROM (
            SELECT
                contract_id,
                contract_plan_id,
                -- Items with equal short attributes have equal hashes; an
                -- accidental match only lets an item through to the exact
                -- comparison below.
                count() OVER (
                    PARTITION BY contract_id, sipHash64(ref_enstru_code, ref_units_code, price, quantity, plan_sum)
                ) AS alike
            FROM eligible
        )
        WHERE alike >= @min_duplicate_count
    )
    WINDOW same_item AS (
        PARTITION BY contract_id, ref_enstru_code, ref_units_code, normalized_description, price, quantity, plan_sum
    )
)
WHERE duplicate_count >= @min_duplicate_count;

-- One row per group of repeated items. The contract's parties, tender
-- reference, and date are stored on the row so that reads never join.
CREATE OR REPLACE TABLE ${build}.duplicate_plan_costs
ENGINE = MergeTree
ORDER BY (contract_id, group_plan_id)
AS
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(toInt64(g.contract_id), toInt64(g.group_plan_id)), 11)) AS id,
    g.contract_id AS contract_id,
    g.group_plan_id AS group_plan_id,
    c.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    c.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    c.fin_year AS year,
    c.region_id AS region_id,
    c.fakt_trade_name AS fakt_trade_name,
    g.ref_enstru_code AS ref_enstru_code,
    g.ref_enstru_name AS ref_enstru_name,
    g.ref_units_code AS ref_units_code,
    -- Sums have eight decimal places, and converting such a decimal to a
    -- float directly is off in the last digits for large amounts. Its text
    -- converts exactly.
    toFloat64(toString(g.duplicate_sum)) AS duplicate_sum,
    g.duplicate_count AS duplicate_count,
    -- A group never spans contracts; the column is kept for readers.
    1 AS contract_count,
    toFloat64(toString(g.item_sum)) AS duplicate_price,
    g.contract_plan_ids AS contract_plan_ids,
    c.crdate AS contract_date,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM (
    SELECT
        contract_id,
        group_plan_id,
        any(ref_enstru_code) AS ref_enstru_code,
        max(ref_enstru_name) AS ref_enstru_name,
        any(ref_units_code) AS ref_units_code,
        toDecimal128(sum(plan_sum), 8) AS duplicate_sum,
        any(plan_sum) AS item_sum,
        count() AS duplicate_count,
        arraySort(groupArray(contract_plan_id)) AS contract_plan_ids
    FROM ${build}.duplicate_plan_costs_base
    GROUP BY contract_id, group_plan_id
) AS g
INNER JOIN (
    SELECT id, customer_bin, supplier_bin, fin_year, region_id, fakt_trade_name, crdate, trd_buy_id, trd_buy_number_anno
    FROM ${build}.contracts
    WHERE id IN (SELECT contract_id FROM ${build}.duplicate_plan_costs_base)
) AS c ON c.id = g.contract_id
LEFT JOIN ${build}.companies AS customer ON customer.bin = c.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = c.supplier_bin;

-- Evidence: the repeated items of each group.
CREATE OR REPLACE TABLE ${build}.duplicate_plan_costs_items
ENGINE = MergeTree
ORDER BY (contract_id, group_plan_id, contract_plan_id)
AS
SELECT
    b.contract_id AS contract_id,
    b.group_plan_id AS group_plan_id,
    b.contract_plan_id AS contract_plan_id,
    g.region_id AS region_id,
    b.ref_enstru_code AS ref_enstru_code,
    b.ref_enstru_name AS ref_enstru_name,
    b.ref_units_code AS ref_units_code,
    b.normalized_description AS normalized_description,
    toFloat64(b.plan_price) AS plan_price,
    b.plan_quantity AS plan_quantity,
    toFloat64(toString(b.plan_sum)) AS plan_sum
FROM ${build}.duplicate_plan_costs_base AS b
INNER JOIN (
    SELECT contract_id, group_plan_id, region_id
    FROM ${build}.duplicate_plan_costs
) AS g ON g.contract_id = b.contract_id AND g.group_plan_id = b.group_plan_id
