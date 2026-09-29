-- name: GetAnomalousPrices :many
SELECT
    ap.id,
    ap.contract_id,
    ap.contract_plan_id,
    ap.ref_enstru_code,
    ap.ref_enstru_name,
    ap.ref_units_code,
    ap.actual_price,
    ap.compared_price,
    ap.enstru_median_price,
    ap.enstru_deviation_pct,
    ap.goszakup_median_price,
    ap.goszakup_deviation_pct,
    ap.compared_unit_code,
    ap.compared_to_source,
    ap.compared_to,
    ap.customer_bin,
    ap.supplier_bin,
    ap.region_id,
    ap.year
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR ap.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR ap.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR ap.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (
        COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0
        OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = ap.contract_id
                AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
        )
    )
    AND (
        sqlc.narg('deviation_type')::int IS NULL
        OR sqlc.narg('deviation_type')::int = 0
        OR (
            sqlc.narg('deviation_type')::int = 1
            AND COALESCE(
                COALESCE(ap.compared_price, ap.actual_price),
                0
            ) >= COALESCE(
                CASE ap.compared_to_source
                    WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                    WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
        )
        OR (
            sqlc.narg('deviation_type')::int = 2
            AND COALESCE(
                COALESCE(ap.compared_price, ap.actual_price),
                0
            ) < COALESCE(
                CASE ap.compared_to_source
                    WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                    WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.customer_bin AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (sqlc.narg('customer_bin_search')::text IS NULL
        OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.supplier_bin AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (sqlc.narg('supplier_bin_search')::text IS NULL
        OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR ap.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(ap.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('contract_id_search')::text IS NULL
        OR CAST(ap.contract_id AS TEXT) ILIKE '%' || sqlc.narg('contract_id_search') || '%')
    AND (sqlc.narg('tru_code')::text IS NULL OR ap.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (
        sqlc.narg('min_deviation')::numeric IS NULL
        OR COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
                ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
            END,
            0
        ) >= sqlc.narg('min_deviation')::numeric
    )
    AND (
        sqlc.narg('max_deviation')::numeric IS NULL
        OR COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
                ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
            END,
            0
        ) <= sqlc.narg('max_deviation')::numeric
    )
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE ap.compared_to_source
            WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
            ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
        END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS FALSE
        THEN CASE ap.compared_to_source
            WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
            ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
        END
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
    CASE WHEN sqlc.arg('sort_field')::text = 'ID' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.contract_id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'YEAR' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.year END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'YEAR' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.year END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'REGION' AND sqlc.arg('sort_asc')::bool IS TRUE THEN ap.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'REGION' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.region_id END DESC NULLS LAST,
    ap.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPrices :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR ap.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR ap.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR ap.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (
        COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0
        OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = ap.contract_id
                AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
        )
    )
    AND (
        sqlc.narg('deviation_type')::int IS NULL
        OR sqlc.narg('deviation_type')::int = 0
        OR (
            sqlc.narg('deviation_type')::int = 1
            AND COALESCE(
                COALESCE(ap.compared_price, ap.actual_price),
                0
            ) >= COALESCE(
                CASE ap.compared_to_source
                    WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                    WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
        )
        OR (
            sqlc.narg('deviation_type')::int = 2
            AND COALESCE(
                COALESCE(ap.compared_price, ap.actual_price),
                0
            ) < COALESCE(
                CASE ap.compared_to_source
                    WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                    WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.customer_bin AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (sqlc.narg('customer_bin_search')::text IS NULL
        OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_bin_search') || '%')
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.supplier_bin AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (sqlc.narg('supplier_bin_search')::text IS NULL
        OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_bin_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR ap.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(ap.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%'
    )
    AND (sqlc.narg('contract_id_search')::text IS NULL
        OR CAST(ap.contract_id AS TEXT) ILIKE '%' || sqlc.narg('contract_id_search') || '%')
    AND (sqlc.narg('tru_code')::text IS NULL OR ap.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (
        sqlc.narg('min_deviation')::numeric IS NULL
        OR COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
                ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
            END,
            0
        ) >= sqlc.narg('min_deviation')::numeric
    )
    AND (
        sqlc.narg('max_deviation')::numeric IS NULL
        OR COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
                ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
            END,
            0
        ) <= sqlc.narg('max_deviation')::numeric
    );

-- name: GetAnomalousPricesByYear :many
SELECT
    ap.id, ap.contract_id, ap.contract_plan_id, ap.ref_enstru_code,
    ap.ref_enstru_name, ap.ref_units_code, ap.actual_price, ap.compared_price,
    ap.enstru_median_price, ap.enstru_deviation_pct, ap.goszakup_median_price,
    ap.goszakup_deviation_pct, ap.compared_unit_code, ap.compared_to_source,
    ap.compared_to, ap.customer_bin, ap.supplier_bin, ap.region_id, ap.year
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND ap.year = sqlc.arg('year_id')::int
ORDER BY CASE ap.compared_to_source
        WHEN 'goszakup' THEN ap.goszakup_deviation_pct
        WHEN 'enstru' THEN ap.enstru_deviation_pct
        ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
    END DESC NULLS LAST, ap.id
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPricesByYear :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false AND ap.year = sqlc.arg('year_id')::int;

-- name: GetAnomalousPricesByYearRegion :many
SELECT
    ap.id, ap.contract_id, ap.contract_plan_id, ap.ref_enstru_code,
    ap.ref_enstru_name, ap.ref_units_code, ap.actual_price, ap.compared_price,
    ap.enstru_median_price, ap.enstru_deviation_pct, ap.goszakup_median_price,
    ap.goszakup_deviation_pct, ap.compared_unit_code, ap.compared_to_source,
    ap.compared_to, ap.customer_bin, ap.supplier_bin, ap.region_id, ap.year
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND ap.year = sqlc.arg('year_id')::int
    AND ap.region_id = sqlc.arg('region_id')::int
ORDER BY CASE ap.compared_to_source
        WHEN 'goszakup' THEN ap.goszakup_deviation_pct
        WHEN 'enstru' THEN ap.enstru_deviation_pct
        ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
    END DESC NULLS LAST, ap.id
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPricesByYearRegion :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND ap.year = sqlc.arg('year_id')::int
    AND ap.region_id = sqlc.arg('region_id')::int;

-- name: GetAnomalousPricesByYearRegions :many
SELECT
    ap.id, ap.contract_id, ap.contract_plan_id, ap.ref_enstru_code,
    ap.ref_enstru_name, ap.ref_units_code, ap.actual_price, ap.compared_price,
    ap.enstru_median_price, ap.enstru_deviation_pct, ap.goszakup_median_price,
    ap.goszakup_deviation_pct, ap.compared_unit_code, ap.compared_to_source,
    ap.compared_to, ap.customer_bin, ap.supplier_bin, ap.region_id, ap.year
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND ap.year = sqlc.arg('year_id')::int
    AND ap.region_id = ANY(sqlc.arg('region_ids')::int[])
ORDER BY CASE ap.compared_to_source
        WHEN 'goszakup' THEN ap.goszakup_deviation_pct
        WHEN 'enstru' THEN ap.enstru_deviation_pct
        ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
    END DESC NULLS LAST, ap.id
LIMIT sqlc.arg('limit_count') OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPricesByYearRegions :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND ap.year = sqlc.arg('year_id')::int
    AND ap.region_id = ANY(sqlc.arg('region_ids')::int[]);

-- name: ListAnomalousPricesYears :many
SELECT DISTINCT fin_year
FROM contracts
WHERE fin_year IS NOT NULL
ORDER BY fin_year DESC;

-- name: ListAvailableAnomalousPriceYears :many
SELECT candidate.year::integer
FROM generate_series(
    (
        SELECT min(year)
        FROM indicators.anomalous_prices
        WHERE hidden = false
    ),
    (
        SELECT max(year)
        FROM indicators.anomalous_prices
        WHERE hidden = false
    )
) AS candidate(year)
WHERE EXISTS (
    SELECT 1
    FROM indicators.anomalous_prices ap
    WHERE ap.hidden = false
      AND ap.year = candidate.year
)
ORDER BY candidate.year DESC;

-- name: SetAnomalousPricesStatementTimeout :exec
SELECT set_config('statement_timeout', sqlc.arg('value')::text, true);

-- name: ProcessAnomalousPrices :exec
SELECT *
FROM indicators.process_anomalous_prices(
    sqlc.narg('year')::integer,
    sqlc.arg('min_price')::numeric,
    sqlc.arg('threshold')::numeric
);

-- name: GetAnomalousPriceComparison :one
WITH target AS (
    SELECT ap.*
    FROM indicators.anomalous_prices ap
    WHERE ap.id = sqlc.arg('id')
        AND ap.hidden = false
), basis AS (
    SELECT
        t.*,
        COALESCE(
            NULLIF(t.compared_to_source, ''),
            CASE
                WHEN t.goszakup_median_price IS NOT NULL THEN sqlc.arg('goszakup_source')::text
                WHEN t.enstru_median_price IS NOT NULL THEN sqlc.arg('enstru_source')::text
                ELSE ''
            END
        ) AS selected_source,
        CASE NULLIF(t.compared_to_source, '')
            WHEN sqlc.arg('goszakup_source')::text THEN t.goszakup_median_price
            WHEN sqlc.arg('enstru_source')::text THEN t.enstru_median_price
            ELSE COALESCE(t.goszakup_median_price, t.enstru_median_price)
        END AS selected_median_price,
        CASE NULLIF(t.compared_to_source, '')
            WHEN sqlc.arg('goszakup_source')::text THEN t.goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN t.enstru_deviation_pct
            ELSE COALESCE(t.goszakup_deviation_pct, t.enstru_deviation_pct)
        END AS selected_deviation_pct
    FROM target t
)
SELECT
    b.contract_id AS actual_contract_id,
    b.contract_plan_id AS actual_contract_plan_id,
    b.customer_bin AS actual_customer_bin,
    b.supplier_bin AS actual_supplier_bin,
    b.ref_enstru_code AS actual_ref_enstru_code,
    b.ref_units_code AS actual_ref_units_code,
    b.ref_enstru_name AS actual_ref_enstru_name,
    b.actual_price::double precision AS actual_price,
    b.compared_price::double precision AS actual_compared_price,
    b.compared_to AS actual_compared_to,
    COALESCE(NULLIF(b.compared_unit_code, ''), '')::text AS actual_compared_unit_code,
    b.year AS actual_year,
    b.selected_source::text AS selected_source,
    b.selected_median_price::double precision AS median_price,
    b.selected_deviation_pct::double precision AS deviation_percentage,
    COALESCE(m.contract_id, 0)::bigint AS median_contract_id,
    COALESCE(m.contract_plan_id, 0)::bigint AS median_contract_plan_id,
    COALESCE(m.customer_bin, '')::text AS median_customer_bin,
    COALESCE(m.supplier_bin, '')::text AS median_supplier_bin,
    COALESCE(m.ref_enstru_code, '')::text AS median_ref_enstru_code,
    COALESCE(m.ref_units_code, '')::text AS median_ref_units_code,
    COALESCE(m.ref_enstru_name, '')::text AS median_ref_enstru_name,
    COALESCE(m.price, 0)::double precision AS median_contract_price,
    COALESCE(m.year, 0)::integer AS median_year
FROM basis b
LEFT JOIN LATERAL (
    SELECT
        nearest.contract_id,
        nearest.contract_plan_id,
        nearest.customer_bin,
        nearest.supplier_bin,
        nearest.ref_enstru_code,
        nearest.ref_units_code,
        nearest.ref_enstru_name,
        nearest.price,
        nearest.year
    FROM (
        SELECT candidate.*
        FROM (
            SELECT
                c.id AS contract_id,
                cp.id AS contract_plan_id,
                c.customer_bin,
                c.supplier_bin,
                cp.ref_enstru_code,
                cp.ref_units_code,
                CASE
                    WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
                    THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
                    WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
                    WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
                    ELSE NULL
                END AS ref_enstru_name,
                cp.price::double precision AS price,
                c.fin_year AS year,
                ABS(cp.price - b.selected_median_price) AS distance
            FROM contract_plans cp
            INNER JOIN contracts c ON cp.contract_id = c.id
            WHERE b.selected_source = sqlc.arg('goszakup_source')::text
                AND b.selected_median_price IS NOT NULL
                AND cp.ref_enstru_code = b.ref_enstru_code
                AND cp.ref_units_code = COALESCE(NULLIF(b.compared_unit_code, ''), b.ref_units_code)
                AND cp.price <= b.selected_median_price
                AND c.fin_year = b.year
                AND cp.price > 0
                AND COALESCE(cp.is_deleted, 0) = 0
                AND COALESCE(cp.is_active, 1) <> 0
                AND c.id = c.root_id
                AND c.deleted = 0
            ORDER BY cp.price DESC, cp.id
            LIMIT 1
        ) candidate
        UNION ALL
        SELECT candidate.*
        FROM (
            SELECT
                c.id AS contract_id,
                cp.id AS contract_plan_id,
                c.customer_bin,
                c.supplier_bin,
                cp.ref_enstru_code,
                cp.ref_units_code,
                CASE
                    WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
                    THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
                    WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
                    WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
                    ELSE NULL
                END AS ref_enstru_name,
                cp.price::double precision AS price,
                c.fin_year AS year,
                ABS(cp.price - b.selected_median_price) AS distance
            FROM contract_plans cp
            INNER JOIN contracts c ON cp.contract_id = c.id
            WHERE b.selected_source = sqlc.arg('goszakup_source')::text
                AND b.selected_median_price IS NOT NULL
                AND cp.ref_enstru_code = b.ref_enstru_code
                AND cp.ref_units_code = COALESCE(NULLIF(b.compared_unit_code, ''), b.ref_units_code)
                AND cp.price >= b.selected_median_price
                AND c.fin_year = b.year
                AND cp.price > 0
                AND COALESCE(cp.is_deleted, 0) = 0
                AND COALESCE(cp.is_active, 1) <> 0
                AND c.id = c.root_id
                AND c.deleted = 0
            ORDER BY cp.price ASC, cp.id
            LIMIT 1
        ) candidate
        ORDER BY distance, contract_plan_id
        LIMIT 1
    ) nearest
) m ON true
WHERE b.selected_median_price IS NOT NULL
    AND b.selected_deviation_pct IS NOT NULL;

-- name: ListAnomalousPricesExportBatch :many
WITH cursor AS (
    SELECT COALESCE(
        CASE compared_to_source
            WHEN sqlc.arg('goszakup_source')::text THEN goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN enstru_deviation_pct
            ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
        END, '-Infinity'::numeric
    ) AS deviation, id
    FROM indicators.anomalous_prices
    WHERE id = sqlc.arg('after_id')
)
SELECT
    ap.id, ap.contract_id, ap.contract_plan_id, ap.ref_enstru_code, ap.ref_enstru_name,
    ap.ref_units_code, ap.actual_price, ap.compared_price, ap.enstru_median_price,
    ap.enstru_deviation_pct, ap.goszakup_median_price, ap.goszakup_deviation_pct,
    ap.compared_unit_code, ap.compared_to_source, ap.compared_to, ap.customer_bin,
    ap.supplier_bin, ap.region_id, ap.year
FROM indicators.anomalous_prices ap
WHERE (sqlc.arg('after_id')::bigint = 0 OR
       COALESCE(CASE ap.compared_to_source
           WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
           WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
           ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
       END, '-Infinity'::numeric) < (SELECT deviation FROM cursor) OR
       (COALESCE(CASE ap.compared_to_source
           WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
           WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
           ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
    END, '-Infinity'::numeric) = (SELECT deviation FROM cursor) AND ap.id > (SELECT id FROM cursor)))
    AND ap.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR ap.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR ap.month = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR ap.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (
        COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0
        OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = ap.contract_id
                AND c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[])
        )
    )
    AND (
        sqlc.narg('deviation_type')::int IS NULL
        OR sqlc.narg('deviation_type')::int = 0
        OR (sqlc.narg('deviation_type')::int = 1 AND COALESCE(ap.compared_price, ap.actual_price, 0) >= COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
            END,
            ap.goszakup_median_price,
            ap.enstru_median_price
        ))
        OR (sqlc.narg('deviation_type')::int = 2 AND COALESCE(ap.compared_price, ap.actual_price, 0) < COALESCE(
            CASE ap.compared_to_source
                WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_median_price
                WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_median_price
            END,
            ap.goszakup_median_price,
            ap.enstru_median_price
        ))
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR ap.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.customer_bin AND c.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR ap.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company c WHERE c.bin = ap.supplier_bin AND c.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR ap.id = sqlc.narg('id_search_id') OR ap.contract_id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(ap.id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%' OR CAST(ap.contract_id AS TEXT) ILIKE '%' || sqlc.narg('id_search_text') || '%')
    AND (sqlc.narg('tru_code')::text IS NULL OR ap.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('min_deviation')::numeric IS NULL OR COALESCE(
        CASE ap.compared_to_source
            WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
            ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
        END,
        0
    ) >= sqlc.narg('min_deviation')::numeric)
    AND (sqlc.narg('max_deviation')::numeric IS NULL OR COALESCE(
        CASE ap.compared_to_source
            WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
            WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
            ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
        END,
        0
    ) <= sqlc.narg('max_deviation')::numeric)
ORDER BY
    COALESCE(CASE ap.compared_to_source
        WHEN sqlc.arg('goszakup_source')::text THEN ap.goszakup_deviation_pct
        WHEN sqlc.arg('enstru_source')::text THEN ap.enstru_deviation_pct
        ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
    END, '-Infinity'::numeric) DESC,
    ap.id ASC
LIMIT sqlc.arg('limit_count');
