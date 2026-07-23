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

-- name: ListMinimalDumpingContractsExportBatch :many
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
WHERE mdc.id > sqlc.arg('after_id')
    AND mdc.hidden = false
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
ORDER BY mdc.id ASC
LIMIT sqlc.arg('limit_count');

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

-- name: ProcessMinimalDumpingContracts :one
WITH valid_contracts AS (
    SELECT
        c.id,
        ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned AS dumping_percentage,
        p.total_planned,
        c.contract_sum,
        c.crdate::date AS last_contract_date,
        c.fakt_trade_name,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year
    FROM contracts c
    INNER JOIN LATERAL (
        SELECT SUM(amount) AS total_planned
        FROM contract_plans cp
        WHERE cp.contract_id = c.id AND cp.amount > 0
    ) p ON p.total_planned IS NOT NULL
    WHERE c.id = c.root_id
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
        AND c.contract_sum > 0
        AND p.total_planned > c.contract_sum
        AND c.contract_sum >= (p.total_planned * (100.0 - sqlc.arg('percentage_threshold')) / 100.0)
        AND ((p.total_planned - c.contract_sum) * 100.0) / p.total_planned < sqlc.arg('percentage_threshold')
),
hidden AS (
    UPDATE indicators.minimal_dumping mdc
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = mdc.id)
    RETURNING mdc.id
),
unhidden AS (
    UPDATE indicators.minimal_dumping mdc
    SET hidden = false
    WHERE hidden = true
        AND EXISTS (SELECT 1 FROM valid_contracts vc WHERE vc.id = mdc.id)
    RETURNING mdc.id
),
inserted AS (
    INSERT INTO indicators.minimal_dumping (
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

-- name: UpdateMinimalDumpingContract :exec
WITH input AS (
    SELECT
        sqlc.arg('status')::integer AS status,
        sqlc.narg('reason')::text AS reason,
		sqlc.narg('e2e_run_id')::text::uuid AS e2e_run_id,
		e2e_begin_indicator_mutation(
			sqlc.narg('e2e_run_id')::text::uuid,
			sqlc.arg('indicator')::integer
		) AS e2e_actor_id,
        sqlc.arg('indicator_id')::bigint AS indicator_id,
        sqlc.arg('indicator')::integer AS indicator,
        sqlc.arg('login')::text AS login,
        sqlc.arg('created_at')::timestamptz AS created_at,
        sqlc.arg('in_progress_status')::integer AS in_progress_status,
        sqlc.arg('in_review_status')::integer AS in_review_status,
        sqlc.narg('assigned_to')::text AS assigned_to
),
updated AS (
    UPDATE indicators.minimal_dumping AS md
    SET (status, reason, assigned_to) = (
        input.status,
        CASE
            WHEN input.status = input.in_review_status THEN NULL
            ELSE COALESCE(input.reason, md.reason)
        END,
        CASE
            WHEN input.status = input.in_progress_status THEN COALESCE(input.assigned_to, input.login)
            WHEN input.status = input.in_review_status THEN NULL
            ELSE md.assigned_to
        END
    )
    FROM input
    WHERE md.id = input.indicator_id
    RETURNING md.id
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
