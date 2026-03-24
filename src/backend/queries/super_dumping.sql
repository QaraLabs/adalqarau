-- name: GetAvailableYearsSuperDumping :many
SELECT DISTINCT year
FROM indicators.super_dumping
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsSuperDumping :many
SELECT tm.name
FROM public.ref_trade_methods tm
WHERE EXISTS (
    SELECT 1 FROM indicators.super_dumping
    WHERE trade_method_id = tm.id AND hidden = false
)
ORDER BY tm.name;

-- name: GetDumpingContracts :many
SELECT
    dc.id,
    dc.dumping_percentage,
    dc.total_planned_sum,
    dc.total_contract_sum,
    dc.fakt_trade_name,
    dc.customer_bin,
    dc.supplier_bin,
    dc.region_id,
    dc.year,
    dc.status,
    COALESCE(dc.reason, '') AS reason,
    dc.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(dc.last_contract_date::text, '') AS last_contract_date
FROM indicators.super_dumping dc
LEFT JOIN users u ON dc.assigned_to = u.username
WHERE dc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR dc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR dc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR dc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR dc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.dumping_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.dumping_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN dc.total_planned_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN dc.total_planned_sum END DESC NULLS LAST,
    dc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetDumpingContractsAll :many
SELECT
    dc.id,
    dc.dumping_percentage,
    dc.total_planned_sum,
    dc.total_contract_sum,
    dc.fakt_trade_name,
    dc.customer_bin,
    dc.supplier_bin,
    dc.region_id,
    dc.year,
    dc.status,
    COALESCE(dc.reason, '') AS reason,
    dc.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(dc.last_contract_date::text, '') AS last_contract_date
FROM indicators.super_dumping dc
LEFT JOIN users u ON dc.assigned_to = u.username
WHERE dc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR dc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR dc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR dc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR dc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY dc.id ASC;

-- name: CountDumpingContracts :one
SELECT COUNT(*)
FROM indicators.super_dumping dc
WHERE dc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR dc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR dc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR dc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR dc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR dc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR dc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(dc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');
