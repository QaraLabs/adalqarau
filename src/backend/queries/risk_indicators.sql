-- name: ListIndicatorAccessFlags :many
SELECT indicator, enabled, allowed_role_ids, description, updated_at
FROM indicator_access_flags
ORDER BY indicator;

-- name: UpdateIndicatorAccessFlag :one
UPDATE indicator_access_flags
SET enabled = sqlc.arg('enabled')::boolean,
    allowed_role_ids = sqlc.arg('allowed_role_ids')::integer[],
    description = sqlc.arg('description')::text,
    updated_at = NOW()
WHERE indicator = sqlc.arg('indicator')::text
RETURNING indicator, enabled, allowed_role_ids, description, updated_at;

-- name: CanAccessIndicator :one
SELECT COALESCE(
    (
        SELECT enabled
            AND (
                CARDINALITY(allowed_role_ids) = 0
                OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
            )
        FROM indicator_access_flags
        WHERE indicator = sqlc.arg('indicator')::text
    ),
    false
)::boolean;

-- name: CheckIndicatorAccessFlags :many
SELECT
    indicator,
    enabled,
    allowed_role_ids,
    description,
    updated_at,
    (
        enabled
        AND (
            CARDINALITY(allowed_role_ids) = 0
            OR allowed_role_ids && COALESCE(sqlc.arg('role_ids')::integer[], '{}'::integer[])
        )
    )::boolean AS accessible
FROM indicator_access_flags
ORDER BY indicator;

-- name: ListSeasonalYearEndSpikes :many
SELECT
    s.id,
    s.evidence_key,
    s.evidence,
    s.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    s.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    s.year,
    s.region_id,
    s.fakt_trade_name,
    s.total_sum,
    s.december_sum,
    s.december_share,
    s.payment_count,
    s.december_payment_count,
    s.contract_count,
    s.calculated_at
FROM indicators.seasonal_year_end_spike s
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk
    FROM company
    WHERE bin = s.customer_bin
    ORDER BY (year = s.year) DESC, year DESC, pid DESC
    LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk
    FROM company
    WHERE bin = s.supplier_bin
    ORDER BY (year = s.year) DESC, year DESC, pid DESC
    LIMIT 1
) supplier_company ON true
WHERE s.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR s.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR 12 = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR s.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR s.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('customer_search')::text IS NULL OR s.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR customer_company.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR s.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR supplier_company.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(s.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(s.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN s.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN s.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH' AND sqlc.narg('sort_asc')::boolean THEN 12 END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH' AND NOT sqlc.narg('sort_asc')::boolean THEN 12 END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH_SUM' AND sqlc.narg('sort_asc')::boolean THEN s.december_sum END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_MONTH_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN s.december_sum END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'AVERAGE_MONTH_SUM' AND sqlc.narg('sort_asc')::boolean THEN (s.total_sum - s.december_sum) / 11 END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'AVERAGE_MONTH_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN (s.total_sum - s.december_sum) / 11 END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_RATIO' AND sqlc.narg('sort_asc')::boolean THEN s.december_share END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'SPIKE_RATIO' AND NOT sqlc.narg('sort_asc')::boolean THEN s.december_share END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'CONTRACT_COUNT' AND sqlc.narg('sort_asc')::boolean THEN s.contract_count END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'CONTRACT_COUNT' AND NOT sqlc.narg('sort_asc')::boolean THEN s.contract_count END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN s.year END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN s.year END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN s.region_id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN s.region_id END DESC,
    s.december_share DESC,
    s.december_sum DESC,
    s.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListDuplicatePlanCosts :many
SELECT
    d.id,
    d.evidence_key,
    d.evidence,
    d.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    d.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    d.year,
    d.region_id,
    d.fakt_trade_name,
    d.ref_enstru_code,
    d.ref_enstru_name,
    d.ref_units_code,
    d.duplicate_sum,
    d.duplicate_count,
    d.contract_count,
    d.calculated_at
FROM indicators.duplicate_plan_costs d
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = d.customer_bin
    ORDER BY (year = d.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = d.supplier_bin
    ORDER BY (year = d.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
WHERE d.hidden = false
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR d.year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
    ))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR d.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR d.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('tru_code')::text IS NULL OR d.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR d.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR customer_company.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR d.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR supplier_company.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(d.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
    AND (sqlc.narg('contract_id_search')::text IS NULL OR EXISTS (
        SELECT 1 FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        WHERE item->>'contract_id' = sqlc.narg('contract_id_search')
    ))
    AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
        SELECT 1
        FROM jsonb_array_elements(COALESCE(d.evidence, '[]'::jsonb)) item
        INNER JOIN contracts c ON CAST(c.id AS TEXT) = item->>'contract_id'
        WHERE CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
            OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%'
    ))
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN d.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN d.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN d.ref_enstru_code END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN d.ref_enstru_code END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_PRICE' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum / NULLIF(d.duplicate_count, 0) END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum / NULLIF(d.duplicate_count, 0) END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_COUNT' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_count END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_COUNT' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_count END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_SUM' AND sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'DUPLICATE_SUM' AND NOT sqlc.narg('sort_asc')::boolean THEN d.duplicate_sum END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN d.year END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN d.year END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN d.region_id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN d.region_id END DESC,
    d.duplicate_count DESC,
    d.duplicate_sum DESC,
    d.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListUnitQuantityAnomalies :many
WITH selected_ids AS MATERIALIZED (
    SELECT q.id
    FROM indicators.unit_quantity_anomalies q
    WHERE q.hidden = false
        AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR q.year = ANY(sqlc.arg('year_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = q.contract_id
                AND EXTRACT(MONTH FROM c.crdate)::int = ANY(sqlc.arg('month_ids')::int[])
        ))
        AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR q.region_id = ANY(sqlc.arg('region_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR q.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
        AND (sqlc.narg('tru_code')::text IS NULL OR q.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
        AND (sqlc.narg('customer_search')::text IS NULL OR q.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%' OR (
            SELECT name_ru FROM company
            WHERE bin = q.customer_bin
            ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
        ) ILIKE '%' || sqlc.narg('customer_search') || '%')
        AND (sqlc.narg('supplier_search')::text IS NULL OR q.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%' OR (
            SELECT name_ru FROM company
            WHERE bin = q.supplier_bin
            ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
        ) ILIKE '%' || sqlc.narg('supplier_search') || '%')
        AND (
            sqlc.narg('id_search_id')::bigint IS NULL
            OR q.id = sqlc.narg('id_search_id')
            OR q.contract_id = sqlc.narg('id_search_id')
        )
        AND (
            sqlc.narg('id_search_text')::text IS NULL
            OR CAST(q.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
            OR CAST(q.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        )
        AND (sqlc.narg('contract_id_search')::text IS NULL OR CAST(q.contract_id AS TEXT) = sqlc.narg('contract_id_search'))
        AND (sqlc.narg('tender_id_search')::text IS NULL OR EXISTS (
            SELECT 1 FROM contracts c
            WHERE c.id = q.contract_id
                AND (CAST(c.trd_buy_id AS TEXT) = sqlc.narg('tender_id_search')
                    OR c.trd_buy_number_anno ILIKE sqlc.narg('tender_id_search') || '%')
        ))
    ORDER BY
        CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN q.id END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN q.id END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND sqlc.narg('sort_asc')::boolean THEN q.quantity END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND NOT sqlc.narg('sort_asc')::boolean THEN q.quantity END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.unit_price END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.unit_price END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND sqlc.narg('sort_asc')::boolean THEN q.zscore END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.zscore END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND sqlc.narg('sort_asc')::boolean THEN q.group_size END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_size END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND sqlc.narg('sort_asc')::boolean THEN q.year END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'YEAR' AND NOT sqlc.narg('sort_asc')::boolean THEN q.year END DESC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND sqlc.narg('sort_asc')::boolean THEN q.region_id END ASC,
        CASE WHEN sqlc.narg('sort_field')::text = 'REGION' AND NOT sqlc.narg('sort_asc')::boolean THEN q.region_id END DESC,
        ABS(q.zscore) DESC,
        q.id ASC
    LIMIT sqlc.arg('limit_count')
    OFFSET sqlc.arg('offset_count')
)
SELECT
    q.id,
    q.evidence_key,
    q.evidence,
    q.contract_id,
    q.contract_plan_id,
    q.customer_bin,
    COALESCE(customer_company.name_ru, '') AS customer_name,
    COALESCE(customer_company.full_name_ru, '') AS customer_full_name,
    COALESCE(customer_company.name_kk, '') AS customer_name_kk,
    COALESCE(customer_company.full_name_kk, '') AS customer_full_name_kk,
    q.supplier_bin,
    COALESCE(supplier_company.name_ru, '') AS supplier_name,
    COALESCE(supplier_company.full_name_ru, '') AS supplier_full_name,
    COALESCE(supplier_company.name_kk, '') AS supplier_name_kk,
    COALESCE(supplier_company.full_name_kk, '') AS supplier_full_name_kk,
    q.year,
    q.region_id,
    q.fakt_trade_name,
    q.ref_enstru_code,
    q.ref_enstru_name,
    q.ref_units_code,
    q.quantity,
    q.amount,
    q.unit_price,
    q.group_avg_unit_price,
    q.group_stddev_unit_price,
    q.zscore,
    q.group_size,
    q.calculated_at
FROM selected_ids
INNER JOIN indicators.unit_quantity_anomalies q ON q.id = selected_ids.id
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.customer_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) customer_company ON true
LEFT JOIN LATERAL (
    SELECT name_ru, full_name_ru, name_kk, full_name_kk FROM company
    WHERE bin = q.supplier_bin
    ORDER BY (year = q.year) DESC, year DESC, pid DESC LIMIT 1
) supplier_company ON true
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND sqlc.narg('sort_asc')::boolean THEN q.id END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ID' AND NOT sqlc.narg('sort_asc')::boolean THEN q.id END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'REF_ENSTRU_CODE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.ref_enstru_code END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND sqlc.narg('sort_asc')::boolean THEN q.quantity END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'QUANTITY' AND NOT sqlc.narg('sort_asc')::boolean THEN q.quantity END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.unit_price END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.unit_price END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_AVG_UNIT_PRICE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_avg_unit_price END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND sqlc.narg('sort_asc')::boolean THEN q.zscore END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'ZSCORE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.zscore END DESC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND sqlc.narg('sort_asc')::boolean THEN q.group_size END ASC,
    CASE WHEN sqlc.narg('sort_field')::text = 'GROUP_SIZE' AND NOT sqlc.narg('sort_asc')::boolean THEN q.group_size END DESC,
    ABS(q.zscore) DESC,
    q.id ASC;
