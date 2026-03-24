-- name: GetAvailableYearsContractSumIncrease :many
SELECT DISTINCT year
FROM indicators.contract_sum_increase
WHERE hidden = false
ORDER BY year DESC;

-- name: GetAvailableTradeMethodsContractSumIncrease :many
SELECT tm.name
FROM public.ref_trade_methods tm
WHERE EXISTS (
    SELECT 1 FROM indicators.contract_sum_increase
    WHERE trade_method_id = tm.id AND hidden = false
)
ORDER BY tm.name;

-- name: GetContractDiffs :many
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.first_contract_sum,
    cd.last_contract_sum,
    cd.status,
    cd.reason,
    cd.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(cd.last_contract_date::text, '') AS last_contract_date
FROM indicators.contract_sum_increase cd
LEFT JOIN users u ON cd.assigned_to = u.username
WHERE cd.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cd.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cd.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cd.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cd.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'customer_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'supplier_bin' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_sum_diff_percent' AND sqlc.narg('sort_asc')::bool IS TRUE THEN cd.contract_sum_diff_percent END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'contract_sum_diff_percent' AND sqlc.narg('sort_asc')::bool IS FALSE THEN cd.contract_sum_diff_percent END DESC NULLS LAST,
    cd.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetContractDiffsAll :many
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count,
    cd.first_contract_sum,
    cd.last_contract_sum,
    cd.status,
    cd.reason,
    cd.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(cd.last_contract_date::text, '') AS last_contract_date
FROM indicators.contract_sum_increase cd
LEFT JOIN users u ON cd.assigned_to = u.username
WHERE cd.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cd.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cd.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cd.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cd.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY cd.id ASC;

-- name: CountContractDiffs :one
SELECT COUNT(*)
FROM indicators.contract_sum_increase cd
WHERE cd.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR cd.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR cd.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR cd.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL
        OR cd.trade_method_id = (SELECT id FROM ref_trade_methods WHERE name = sqlc.narg('trade_method_name')))
    AND (sqlc.narg('customer_search')::text IS NULL
        OR cd.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR cd.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL
        OR CAST(cd.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');

-- name: GetContractDiffByRootID :one
SELECT
    cd.id,
    cd.last_id,
    cd.first_id,
    cd.contract_sum_diff_percent,
    cd.fakt_trade_name,
    cd.customer_bin,
    cd.supplier_bin,
    cd.contract_count
FROM indicators.contract_sum_increase cd
WHERE cd.first_id = sqlc.arg('root_contract_id')
    AND cd.status = sqlc.arg('status')
LIMIT 1;

-- name: GetContractsByRootID :many
SELECT
    c.contract_id,
    c.contract_sum,
    c.fakt_sum,
    c.root_id,
    c.parent_id,
    c.customer_bin,
    c.supplier_bin,
    c.crdate::text,
    c.last_update_date::text,
    c.fin_year
FROM indicators.contract_sum_increase_contracts c
WHERE c.root_id = sqlc.arg('root_id')
ORDER BY c.contract_id;
