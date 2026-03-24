-- name: GetAvailableYearsAcceleratedPayments :many
SELECT DISTINCT year
FROM indicators.accelerated_payments
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsAcceleratedPayments :many
SELECT tm.name
FROM public.ref_trade_methods tm
WHERE EXISTS (
    SELECT 1 FROM indicators.accelerated_payments
    WHERE trade_method_id = tm.id AND hidden = false
)
ORDER BY tm.name;

-- name: GetProblematicContracts :many
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.status,
    pc.reason,
    pc.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(c.crdate::text, '') AS last_contract_date
FROM indicators.accelerated_payments pc
LEFT JOIN contracts c ON pc.id = c.id
LEFT JOIN users u ON pc.assigned_to = u.username
WHERE pc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR pc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR pc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR pc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR pc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.pay_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'pay_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.pay_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN pc.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN pc.status END DESC NULLS LAST,
    pc.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetProblematicContractsAll :many
SELECT
    pc.id,
    pc.contract_number_sys,
    pc.crdate::text,
    pc.pay_date::text,
    pc.pay_sum,
    COALESCE(pc.act_types, ARRAY[]::text[]) AS act_types,
    pc.customer_bin,
    pc.supplier_bin,
    pc.fakt_trade_name,
    pc.status,
    pc.reason,
    pc.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(c.crdate::text, '') AS last_contract_date
FROM indicators.accelerated_payments pc
LEFT JOIN contracts c ON pc.id = c.id
LEFT JOIN users u ON pc.assigned_to = u.username
WHERE pc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR pc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR pc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR pc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR pc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY pc.id ASC;

-- name: CountProblematicContracts :one
SELECT COUNT(*)
FROM indicators.accelerated_payments pc
WHERE pc.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR pc.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR pc.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR pc.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR pc.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR pc.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR pc.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(pc.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');
