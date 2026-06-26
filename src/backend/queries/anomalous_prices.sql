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
            AND COALESCE(
                COALESCE(ap.compared_price, ap.actual_price),
                0
            ) >= COALESCE(
                CASE ap.compared_to_source
                    WHEN 'goszakup' THEN ap.goszakup_median_price
                    WHEN 'enstru' THEN ap.enstru_median_price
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
                    WHEN 'goszakup' THEN ap.goszakup_median_price
                    WHEN 'enstru' THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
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
        THEN CASE ap.compared_to_source
            WHEN 'goszakup' THEN ap.goszakup_deviation_pct
            WHEN 'enstru' THEN ap.enstru_deviation_pct
            ELSE COALESCE(ap.goszakup_deviation_pct, ap.enstru_deviation_pct)
        END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'DEVIATION_PERCENTAGE' AND sqlc.arg('sort_asc')::bool IS FALSE
        THEN CASE ap.compared_to_source
            WHEN 'goszakup' THEN ap.goszakup_deviation_pct
            WHEN 'enstru' THEN ap.enstru_deviation_pct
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
    CASE WHEN sqlc.arg('sort_field')::text = 'ID' AND sqlc.arg('sort_asc')::bool IS FALSE THEN ap.contract_id END DESC NULLS LAST
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountAnomalousPrices :one
SELECT COUNT(*)
FROM indicators.anomalous_prices ap
WHERE ap.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR ap.status = sqlc.narg('status') OR sqlc.narg('status')::int = 0)
    AND (sqlc.narg('year')::int IS NULL OR ap.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR ap.region_id = ANY(sqlc.narg('region_ids')))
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
                    WHEN 'goszakup' THEN ap.goszakup_median_price
                    WHEN 'enstru' THEN ap.enstru_median_price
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
                    WHEN 'goszakup' THEN ap.goszakup_median_price
                    WHEN 'enstru' THEN ap.enstru_median_price
                    ELSE NULL
                END,
                COALESCE(ap.goszakup_median_price, ap.enstru_median_price)
            )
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

-- name: ProcessAnomalousPrices :exec
SELECT *
FROM indicators.process_anomalous_prices(
    sqlc.narg('year')::integer,
    sqlc.arg('min_price')::numeric,
    sqlc.arg('threshold')::numeric
) AS result(hidden_count bigint, upserted_count bigint);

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
