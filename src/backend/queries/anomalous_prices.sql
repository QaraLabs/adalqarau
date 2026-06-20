-- name: GetAnomalousPrices :many
SELECT
    ap.id,
    ap.contract_id,
    ap.contract_plan_id,
    ap.ref_enstru_code,
    ap.ref_enstru_name,
    ap.ref_units_code,
    ap.actual_price,
    ap.enstru_median_price,
    ap.enstru_deviation_pct,
    ap.goszakup_median_price,
    ap.goszakup_deviation_pct,
    ap.customer_bin,
    ap.supplier_bin,
    ap.region_id,
    ap.year,
    ap.status,
    ap.reason,
    ap.assigned_to,
    u.name AS assigned_to_name
FROM indicators.anomalous_prices ap
LEFT JOIN users u ON ap.assigned_to = u.username
WHERE ap.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR ap.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR ap.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR ap.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        sqlc.narg('deviation_type')::int IS NULL
        OR sqlc.narg('deviation_type')::int = 0
        OR (
            sqlc.narg('deviation_type')::int = 1
            AND ap.actual_price >= COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
        )
        OR (
            sqlc.narg('deviation_type')::int = 2
            AND ap.actual_price < COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
        )
    )
    AND (sqlc.narg('customer_search')::text IS NULL OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR ap.id = sqlc.narg('id_search_id')
        OR ap.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(ap.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
        OR CAST(ap.contract_id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('tru_code')::text IS NULL OR ap.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE WHEN ap.goszakup_median_price IS NOT NULL THEN ap.goszakup_deviation_pct ELSE ap.enstru_deviation_pct END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS FALSE
        THEN CASE WHEN ap.goszakup_median_price IS NOT NULL THEN ap.goszakup_deviation_pct ELSE ap.enstru_deviation_pct END
    END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ENSTRU_DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.enstru_deviation_pct END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ENSTRU_DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.enstru_deviation_pct END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'GOSZAKUP_DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.goszakup_deviation_pct END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'GOSZAKUP_DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.goszakup_deviation_pct END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ACTUAL_PRICE' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.actual_price END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ACTUAL_PRICE' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.actual_price END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ENSTRU_MEDIAN_PRICE' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.enstru_median_price END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ENSTRU_MEDIAN_PRICE' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.enstru_median_price END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'GOSZAKUP_MEDIAN_PRICE' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.goszakup_median_price END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'GOSZAKUP_MEDIAN_PRICE' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.goszakup_median_price END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ID' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.contract_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'ID' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.contract_id END DESC NULLS LAST
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPrices :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR ap.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR ap.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR ap.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        sqlc.narg('deviation_type')::int IS NULL
        OR sqlc.narg('deviation_type')::int = 0
        OR (
            sqlc.narg('deviation_type')::int = 1
            AND ap.actual_price >= COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
        )
        OR (
            sqlc.narg('deviation_type')::int = 2
            AND ap.actual_price < COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
        )
    )
    AND (sqlc.narg('customer_search')::text IS NULL OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR ap.id = sqlc.narg('id_search_id')
        OR ap.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(ap.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
        OR CAST(ap.contract_id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('tru_code')::text IS NULL OR ap.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%');

-- name: ListAnomalousPricesYears :many
SELECT DISTINCT fin_year
FROM contracts
WHERE fin_year IS NOT NULL
ORDER BY fin_year DESC;

-- name: ListAvailableAnomalousPriceYears :many
SELECT DISTINCT year
FROM indicators.anomalous_prices
WHERE hidden = false
ORDER BY year DESC;

-- name: SetAnomalousPricesStatementTimeout :exec
SET LOCAL statement_timeout = '0';

-- name: ProcessAnomalousPrices :one
WITH unit_mapping AS (
    SELECT '166' as code, 'Килограмм' as name UNION ALL
    SELECT '796', 'Штука' UNION ALL
    SELECT '168', 'Тонна' UNION ALL
    SELECT '112', 'Литр' UNION ALL
    SELECT '5114', 'Упаковка' UNION ALL
    SELECT '625', 'Лист' UNION ALL
    SELECT '778', 'Рулон' UNION ALL
    SELECT '736', 'Пара' UNION ALL
    SELECT '839', 'Комплект' UNION ALL
    SELECT '055', 'Метр квадратный' UNION ALL
    SELECT '006', 'Метр' UNION ALL
    SELECT '113', 'Кубический метр' UNION ALL
    SELECT '384', 'Тысяча штук' UNION ALL
    SELECT '163', 'Грамм' UNION ALL
    SELECT '111', 'Миллилитр' UNION ALL
    SELECT '704', 'Набор' UNION ALL
    SELECT '657', 'Изделие' UNION ALL
    SELECT '642', 'Единица'
),
enstru_medians (ref_enstru_code, ref_units_code, year, median_price) AS (
    SELECT ref_enstru_code, ref_units_code, year, median_price
    FROM enstru_price_data
    WHERE median_price > 0
        AND jsonb_array_length(data) >= 3
        AND (sqlc.narg('year')::int IS NULL OR year = sqlc.narg('year'))
),
goszakup_medians (ref_enstru_code, ref_units_code, year, median_price) AS (
    SELECT
        cp.ref_enstru_code,
        cp.ref_units_code,
        c.fin_year as year,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY cp.price) as median_price
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price > 0
        AND c.id = c.root_id
        AND (sqlc.narg('year')::int IS NULL OR c.fin_year = sqlc.narg('year'))
    GROUP BY cp.ref_enstru_code, cp.ref_units_code, c.fin_year
    HAVING COUNT(*) >= 3
),
contract_items AS (
    SELECT
        cp.id as plan_id,
        cp.contract_id,
        cp.ref_enstru_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END as ref_enstru_name,
        cp.ref_units_code,
        um.name as units_name,
        cp.price as actual_price,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year as year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) as month
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    INNER JOIN unit_mapping um ON um.code = cp.ref_units_code
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price >= sqlc.arg('min_price')
        AND c.id = c.root_id
        AND (sqlc.narg('year')::int IS NULL OR c.fin_year = sqlc.narg('year'))
),
price_comparison AS (
    SELECT
        cp.id as plan_id,
        cp.contract_id,
        cp.ref_enstru_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END as ref_enstru_name,
        cp.ref_units_code,
        cp.price as actual_price,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year as year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) as month,
        em.median_price as enstru_median,
        CASE WHEN em.median_price > 0
            THEN ABS((cp.price - em.median_price) * 100.0 / em.median_price)
            ELSE NULL
        END as enstru_deviation_pct,
        gm.median_price as goszakup_median,
        CASE WHEN gm.median_price > 0
            THEN ABS((cp.price - gm.median_price) * 100.0 / gm.median_price)
            ELSE NULL
        END as goszakup_deviation_pct
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    INNER JOIN unit_mapping um ON um.code = cp.ref_units_code
    LEFT JOIN enstru_medians em
        ON cp.ref_enstru_code = em.ref_enstru_code
        AND cp.ref_units_code = em.ref_units_code
        AND c.fin_year = em.year
    LEFT JOIN goszakup_medians gm
        ON cp.ref_enstru_code = gm.ref_enstru_code
        AND cp.ref_units_code = gm.ref_units_code
        AND c.fin_year = gm.year
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price >= sqlc.arg('min_price')
        AND c.id = c.root_id
        AND (sqlc.narg('year')::int IS NULL OR c.fin_year = sqlc.narg('year'))
        AND (
            (
                em.median_price > 0
                AND ABS((cp.price - em.median_price) * 100.0 / em.median_price) >= sqlc.arg('threshold')
            )
            OR (
                gm.median_price > 0
                AND ABS((cp.price - gm.median_price) * 100.0 / gm.median_price) >= sqlc.arg('threshold')
            )
        )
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
unhidden AS (
    UPDATE indicators.anomalous_prices ap
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (
            SELECT 1 FROM price_comparison pc
            WHERE pc.contract_id = ap.contract_id
                AND pc.plan_id = ap.contract_plan_id
        )
    RETURNING ap.id
),
inserted AS (
    INSERT INTO indicators.anomalous_prices (
        contract_id, contract_plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, enstru_median_price, enstru_deviation_pct,
        goszakup_median_price, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, hidden
    )
    SELECT
        contract_id, plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, enstru_median, enstru_deviation_pct,
        goszakup_median, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, false
    FROM price_comparison
    ON CONFLICT (contract_id, contract_plan_id) DO UPDATE SET
        actual_price = EXCLUDED.actual_price,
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
    (SELECT COUNT(*) FROM hidden) AS hidden_count,
    (SELECT COUNT(*) FROM inserted) AS upserted_count;

-- name: UpdateAnomalousPriceStatus :exec
WITH updated AS (
    UPDATE indicators.anomalous_prices
    SET
        status = sqlc.arg('status'),
        reason = CASE
            WHEN sqlc.arg('reason_set')::bool THEN sqlc.narg('reason')::text
            WHEN sqlc.arg('status') = 1 THEN NULL
            ELSE reason
        END,
        assigned_to = CASE
            WHEN sqlc.arg('status') = 2 THEN sqlc.arg('username')
            WHEN sqlc.arg('status') = 1 THEN NULL
            ELSE assigned_to
        END
    WHERE id = sqlc.arg('id')
    RETURNING id
), last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')
        AND indicator_id = sqlc.arg('id')
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT sqlc.arg('indicator'), sqlc.arg('id'), sqlc.arg('status'), sqlc.arg('username'), NOW(), sqlc.narg('reason')
WHERE EXISTS (SELECT 1 FROM updated)
    AND NOT EXISTS (
        SELECT 1 FROM last_event
        WHERE last_event.status = sqlc.arg('status')
            AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason'), '')
    );
