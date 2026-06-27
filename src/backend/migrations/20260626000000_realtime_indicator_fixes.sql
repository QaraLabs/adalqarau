-- +goose Up
SET lock_timeout = '5s';
SET statement_timeout = '5min';

ALTER TABLE indicators.accelerated_payments ALTER COLUMN status SET DEFAULT 1;
ALTER TABLE indicators.super_dumping ALTER COLUMN status SET DEFAULT 1;
ALTER TABLE indicators.minimal_dumping ALTER COLUMN status SET DEFAULT 1;
ALTER TABLE indicators.contract_sum_increase ALTER COLUMN status SET DEFAULT 1;
ALTER TABLE indicators.contract_fragmentation ALTER COLUMN status SET DEFAULT 1;

UPDATE indicators.accelerated_payments SET status = 1 WHERE status = 0;
UPDATE indicators.super_dumping SET status = 1 WHERE status = 0;
UPDATE indicators.minimal_dumping SET status = 1 WHERE status = 0;
UPDATE indicators.contract_sum_increase SET status = 1 WHERE status = 0;
UPDATE indicators.contract_fragmentation SET status = 1 WHERE status = 0;

ALTER TABLE indicators.anomalous_prices ADD COLUMN IF NOT EXISTS compared_price NUMERIC;
ALTER TABLE indicators.anomalous_prices ADD COLUMN IF NOT EXISTS compared_unit_code TEXT NOT NULL DEFAULT '';
ALTER TABLE indicators.anomalous_prices ADD COLUMN IF NOT EXISTS compared_to_source TEXT;
ALTER TABLE indicators.anomalous_prices ADD COLUMN IF NOT EXISTS compared_to TEXT;
UPDATE indicators.anomalous_prices
SET
    compared_price = COALESCE(compared_price, actual_price),
    compared_unit_code = COALESCE(NULLIF(compared_unit_code, ''), ref_units_code),
    compared_to = COALESCE(compared_to, 'actual price')
WHERE compared_price IS NULL OR compared_unit_code = '' OR compared_to IS NULL;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION indicators.process_anomalous_prices(
    p_year INTEGER,
    p_min_price NUMERIC,
    p_threshold NUMERIC
)
RETURNS TABLE(hidden_count BIGINT, upserted_count BIGINT)
LANGUAGE sql
AS $$
WITH quantity_pattern AS (
    SELECT '(?i)\b([0-9][0-9\s.,]*[0-9]|[0-9])\s*(экземпляр|экземпляров|экз\.?|штук|шт\.?|дана|данасы)\b' AS pattern
),
enstru_medians AS (
    SELECT ref_enstru_code, ref_units_code, year, median_price
    FROM enstru_price_data
    WHERE median_price > 0
        AND jsonb_array_length(data) >= 3
        AND (p_year IS NULL OR year = p_year)
),
goszakup_medians AS (
    SELECT
        cp.ref_enstru_code,
        cp.ref_units_code,
        c.fin_year AS year,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY cp.price) AS median_price
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price > 0
        AND c.id = c.root_id
        AND (p_year IS NULL OR c.fin_year = p_year)
    GROUP BY cp.ref_enstru_code, cp.ref_units_code, c.fin_year
    HAVING COUNT(*) >= 3
),
items AS (
    SELECT
        cp.id AS plan_id,
        cp.contract_id,
        cp.ref_enstru_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        cp.ref_units_code,
        cp.price AS actual_price,
        COALESCE(cp.amount, cp.sum1, cp.price, 0) AS amount,
        cp.count AS item_count,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price >= p_min_price
        AND c.id = c.root_id
        AND (p_year IS NULL OR c.fin_year = p_year)
),
normalized AS (
    SELECT
        items.*,
        CASE
            WHEN items.item_count = 1
                AND items.ref_units_code IN ('796', '839', '704')
                AND items.amount > 0
                AND qm.quantity_match IS NOT NULL
                AND NULLIF(regexp_replace(qm.quantity_match[1], '[^0-9]', '', 'g'), '')::numeric BETWEEN 2 AND 500000
            THEN NULLIF(regexp_replace(qm.quantity_match[1], '[^0-9]', '', 'g'), '')::numeric
            ELSE NULL
        END AS extracted_qty
    FROM items
    CROSS JOIN quantity_pattern qp
    LEFT JOIN LATERAL regexp_match(LOWER(items.ref_enstru_name), qp.pattern) AS qm(quantity_match) ON true
),
compared AS (
    SELECT
        n.*,
        CASE WHEN n.extracted_qty IS NOT NULL AND n.ref_units_code IN ('839', '704') THEN '796' ELSE n.ref_units_code END AS compared_unit_code,
        CASE WHEN n.extracted_qty IS NOT NULL THEN n.amount / n.extracted_qty ELSE n.actual_price END AS compared_price,
        CASE WHEN n.extracted_qty IS NOT NULL THEN 'effective compared price from description' ELSE 'actual price' END AS compared_to
    FROM normalized n
),
price_comparison AS (
    SELECT
        c.plan_id,
        c.contract_id,
        c.ref_enstru_code,
        c.ref_enstru_name,
        c.ref_units_code,
        c.actual_price,
        c.compared_price,
        c.compared_unit_code,
        c.compared_to,
        em.median_price AS enstru_median_price,
        gm.median_price AS goszakup_median_price,
        CASE WHEN em.median_price > 0 THEN ABS((c.compared_price - em.median_price) * 100.0 / em.median_price) ELSE NULL END AS enstru_deviation_pct,
        CASE WHEN gm.median_price > 0 THEN ABS((c.compared_price - gm.median_price) * 100.0 / gm.median_price) ELSE NULL END AS goszakup_deviation_pct,
        CASE WHEN gm.median_price > 0 THEN 'goszakup' WHEN em.median_price > 0 THEN 'enstru' ELSE NULL END AS compared_to_source,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.year,
        c.month
    FROM compared c
    LEFT JOIN enstru_medians em
        ON c.ref_enstru_code = em.ref_enstru_code
        AND c.compared_unit_code = em.ref_units_code
        AND c.year = em.year
    LEFT JOIN goszakup_medians gm
        ON c.ref_enstru_code = gm.ref_enstru_code
        AND c.compared_unit_code = gm.ref_units_code
        AND c.year = gm.year
    WHERE (em.median_price > 0 AND ABS((c.compared_price - em.median_price) * 100.0 / em.median_price) >= p_threshold)
        OR (gm.median_price > 0 AND ABS((c.compared_price - gm.median_price) * 100.0 / gm.median_price) >= p_threshold)
),
hidden AS (
    UPDATE indicators.anomalous_prices ap
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1 FROM price_comparison pc
            WHERE pc.contract_id = ap.contract_id
                AND pc.plan_id = ap.contract_plan_id
        )
    RETURNING ap.id
),
inserted AS (
    INSERT INTO indicators.anomalous_prices (
        contract_id, contract_plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, compared_price, compared_unit_code, compared_to_source, compared_to,
        enstru_median_price, enstru_deviation_pct,
        goszakup_median_price, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, hidden
    )
    SELECT
        contract_id, plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, compared_price, compared_unit_code, compared_to_source, compared_to,
        enstru_median_price, enstru_deviation_pct,
        goszakup_median_price, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, false
    FROM price_comparison
    ON CONFLICT (contract_id, contract_plan_id) DO UPDATE SET
        actual_price = EXCLUDED.actual_price,
        compared_price = EXCLUDED.compared_price,
        compared_unit_code = EXCLUDED.compared_unit_code,
        compared_to_source = EXCLUDED.compared_to_source,
        compared_to = EXCLUDED.compared_to,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        enstru_median_price = EXCLUDED.enstru_median_price,
        enstru_deviation_pct = EXCLUDED.enstru_deviation_pct,
        goszakup_median_price = EXCLUDED.goszakup_median_price,
        goszakup_deviation_pct = EXCLUDED.goszakup_deviation_pct,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        region_id = EXCLUDED.region_id,
        year = EXCLUDED.year,
        month = EXCLUDED.month,
        hidden = false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::BIGINT AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::BIGINT AS upserted_count;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS indicators.process_anomalous_prices(INTEGER, NUMERIC, NUMERIC);
