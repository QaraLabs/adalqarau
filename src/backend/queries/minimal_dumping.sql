-- name: GetAvailableYearsMinimalDumping :many
SELECT DISTINCT year
FROM indicators.minimal_dumping
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsMinimalDumping :many
SELECT tm.name
FROM public.ref_trade_methods tm
WHERE EXISTS (
    SELECT 1 FROM indicators.minimal_dumping
    WHERE trade_method_id = tm.id AND hidden = false
)
ORDER BY tm.name;

-- name: GetMinimalDumpingContracts :many
SELECT
    mdc.id,
    mdc.dumping_percentage,
    mdc.total_planned_sum,
    mdc.total_contract_sum,
    mdc.fakt_trade_name,
    mdc.customer_bin,
    mdc.supplier_bin,
    mdc.region_id,
    mdc.year,
    mdc.status,
    mdc.reason,
    mdc.assigned_to,
    u.name AS assigned_to_name,
    mdc.created_at,
    COALESCE(mdc.last_contract_date::text, '') AS last_contract_date,
    COALESCE(customer.name_ru, '') AS customer_name,
    COALESCE(supplier.name_ru, '') AS supplier_name
FROM indicators.minimal_dumping mdc
LEFT JOIN company customer ON customer.bin = mdc.customer_bin
LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
LEFT JOIN users u ON mdc.assigned_to = u.username
WHERE mdc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR mdc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR mdc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR mdc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR mdc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.dumping_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'dumping_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.dumping_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN mdc.total_planned_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_planned_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN mdc.total_planned_sum END DESC NULLS LAST,
    mdc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetMinimalDumpingContractsAll :many
SELECT
    mdc.id,
    mdc.dumping_percentage,
    mdc.total_planned_sum,
    mdc.total_contract_sum,
    mdc.fakt_trade_name,
    mdc.customer_bin,
    mdc.supplier_bin,
    mdc.region_id,
    mdc.year,
    mdc.status,
    mdc.reason,
    mdc.assigned_to,
    u.name AS assigned_to_name,
    mdc.created_at,
    COALESCE(mdc.last_contract_date::text, '') AS last_contract_date,
    COALESCE(customer.name_ru, '') AS customer_name,
    COALESCE(supplier.name_ru, '') AS supplier_name
FROM indicators.minimal_dumping mdc
LEFT JOIN company customer ON customer.bin = mdc.customer_bin
LEFT JOIN company supplier ON supplier.bin = mdc.supplier_bin
LEFT JOIN users u ON mdc.assigned_to = u.username
WHERE mdc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR mdc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR mdc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR mdc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR mdc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY mdc.id ASC;

-- name: CountMinimalDumpingContracts :one
SELECT COUNT(*)
FROM indicators.minimal_dumping mdc
WHERE mdc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR mdc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR mdc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR mdc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR mdc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR mdc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR mdc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(mdc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');
