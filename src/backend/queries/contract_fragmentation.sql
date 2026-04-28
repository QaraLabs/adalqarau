-- name: GetAvailableYearsContractFragmentation :many
SELECT DISTINCT year
FROM indicators.contract_fragmentation
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsContractFragmentation :many
SELECT tm.name
FROM public.ref_trade_methods tm
WHERE EXISTS (
    SELECT 1 FROM indicators.contract_fragmentation
    WHERE trade_method_id = tm.id AND hidden = false
)
ORDER BY tm.name;

-- name: GetContractFragmentations :many
SELECT
    cf.id,
    cf.customer_bin,
    cf.supplier_bin,
    cf.ref_enstru_code,
    cf.ref_enstru_name,
    cf.ref_enstru_desc,
    cf.ref_enstru_extra_desc,
    cf.fakt_trade_name,
    cf.region_id,
    cf.year,
    cf.month_start,
    cf.month_end,
    cf.total_sum,
    cf.avg_month_sum,
    cf.months_count,
    cf.contract_count,
    cf.month_sums,
    cf.status,
    cf.reason,
    cf.assigned_to,
    cf.assigned_at,
    u.name AS assigned_to_name
FROM indicators.contract_fragmentation cf
LEFT JOIN users u ON cf.assigned_to = u.username
WHERE cf.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cf.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cf.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cf.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cf.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_sum' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.total_sum END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'total_sum' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.total_sum END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'months_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.months_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'months_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.months_count END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cf.contract_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cf.contract_count END DESC NULLS LAST,
    cf.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractFragmentationsAll :many
SELECT
    cf.id,
    cf.customer_bin,
    cf.supplier_bin,
    cf.ref_enstru_code,
    cf.ref_enstru_name,
    cf.ref_enstru_desc,
    cf.ref_enstru_extra_desc,
    cf.fakt_trade_name,
    cf.region_id,
    cf.year,
    cf.month_start,
    cf.month_end,
    cf.total_sum,
    cf.avg_month_sum,
    cf.months_count,
    cf.contract_count,
    cf.month_sums,
    cf.status,
    cf.reason,
    cf.assigned_to,
    cf.assigned_at,
    u.name AS assigned_to_name
FROM indicators.contract_fragmentation cf
LEFT JOIN users u ON cf.assigned_to = u.username
WHERE cf.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cf.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cf.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cf.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cf.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY cf.id ASC;

-- name: CountContractFragmentations :one
SELECT COUNT(*)
FROM indicators.contract_fragmentation cf
WHERE cf.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cf.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cf.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cf.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cf.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('tru_code')::text IS NULL
        OR cf.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cf.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cf.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cf.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');

-- name: GetMaxContractID :one
SELECT COALESCE(MAX(id), 0)::bigint
FROM contracts;

-- name: ListContractFragmentationContracts :many
SELECT
    id,
    COALESCE(contracts, '[]'::jsonb) AS contracts
FROM indicators.contract_fragmentation
WHERE id = ANY($1::bigint[])
ORDER BY id;
