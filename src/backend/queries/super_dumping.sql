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

-- name: ListDumpingContractsExportBatch :many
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
WHERE dc.id > sqlc.arg('after_id')
    AND dc.hidden = false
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
ORDER BY dc.id ASC
LIMIT sqlc.arg('limit_count');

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

-- name: ProcessDumpingContracts :one
WITH valid_contracts_base (
    id,
    calculated_dumping_percentage,
    total_planned,
    contract_sum,
    last_contract_date,
    fakt_trade_name,
    customer_bin,
    supplier_bin,
    region_id,
    fin_year
) AS (
    SELECT
        c.id,
        (((SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) - c.contract_sum) * 100.0)
            / (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) AS calculated_dumping_percentage,
        (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) AS total_planned,
        c.contract_sum,
        c.crdate::date AS last_contract_date,
        c.fakt_trade_name,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year
    FROM contracts c
    WHERE c.id = c.root_id
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
        AND c.contract_sum > 0
        AND (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) > c.contract_sum
        AND (((SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) - c.contract_sum) * 100.0)
            / (SELECT SUM(cp.amount) FROM contract_plans cp WHERE cp.contract_id = c.id AND cp.amount > 0) >= sqlc.arg('percentage_threshold')
),
valid_contracts AS (
    SELECT
        id,
        calculated_dumping_percentage AS dumping_percentage,
        total_planned,
        contract_sum,
        last_contract_date,
        fakt_trade_name,
        customer_bin,
        supplier_bin,
        region_id,
        fin_year
    FROM valid_contracts_base
),
hidden AS (
    UPDATE indicators.super_dumping dc
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = dc.id)
    RETURNING dc.id
),
unhidden AS (
    UPDATE indicators.super_dumping dc
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = dc.id)
    RETURNING dc.id
),
inserted AS (
    INSERT INTO indicators.super_dumping (
        id, dumping_percentage, total_planned_sum, total_contract_sum,
        last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, year, hidden
    )
    SELECT
        id, dumping_percentage, total_planned, contract_sum,
        last_contract_date, fakt_trade_name, customer_bin, supplier_bin, region_id, fin_year, false
    FROM valid_contracts
    ON CONFLICT (id) DO UPDATE SET
        dumping_percentage = EXCLUDED.dumping_percentage,
        total_planned_sum = EXCLUDED.total_planned_sum,
        total_contract_sum = EXCLUDED.total_contract_sum,
        last_contract_date = EXCLUDED.last_contract_date,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        region_id = EXCLUDED.region_id,
        year = EXCLUDED.year,
        hidden = false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: UpdateDumpingContract :exec
WITH input AS (
    SELECT
        sqlc.arg('status')::integer AS status,
        sqlc.arg('indicator_id')::bigint AS indicator_id,
        sqlc.arg('indicator')::integer AS indicator,
        sqlc.arg('login')::text AS login,
        sqlc.arg('created_at')::timestamptz AS created_at,
        sqlc.narg('reason')::text AS reason,
		sqlc.narg('e2e_run_id')::text::uuid AS e2e_run_id,
		e2e_begin_indicator_mutation(
			sqlc.narg('e2e_run_id')::text::uuid,
			sqlc.arg('indicator')::integer
		) AS e2e_actor_id,
        sqlc.arg('in_progress_status')::integer AS in_progress_status,
        sqlc.narg('assigned_to')::text AS assigned_to,
        sqlc.arg('in_review_status')::integer AS in_review_status
),
updated AS (
    UPDATE indicators.super_dumping AS sd
    SET (status, assigned_to, reason) = (
        input.status,
        CASE
            WHEN input.status = input.in_progress_status THEN COALESCE(input.assigned_to, input.login)
            WHEN input.status = input.in_review_status THEN NULL
            ELSE sd.assigned_to
        END,
        CASE
            WHEN input.status = input.in_review_status THEN NULL
            ELSE COALESCE(input.reason, sd.reason)
        END
    )
    FROM input
    WHERE sd.id = input.indicator_id
    RETURNING sd.id
),
last_event AS (
    SELECT ie.status, ie.reason, ie.e2e_run_id FROM indicator_events ie
    CROSS JOIN input
    WHERE ie.indicator = input.indicator AND ie.indicator_id = input.indicator_id
    ORDER BY ie.id DESC LIMIT 1
)
INSERT INTO indicator_events (
	indicator, indicator_id, status, login, created_at, reason,
	e2e_run_id, e2e_actor_id
)
SELECT
    input.indicator,
    updated.id,
    input.status,
    input.login,
    input.created_at,
    input.reason,
	input.e2e_run_id,
	input.e2e_actor_id
FROM updated
CROSS JOIN input
WHERE NOT EXISTS (
    SELECT 1 FROM last_event
    WHERE last_event.status = input.status
    AND COALESCE(last_event.reason, '') = COALESCE(input.reason, '')
    AND last_event.e2e_run_id IS NOT DISTINCT FROM input.e2e_run_id
);
