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

-- name: ListProblematicContractsExportBatch :many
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
WHERE pc.id > sqlc.arg('after_id')
    AND pc.hidden = false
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
ORDER BY pc.id ASC
LIMIT sqlc.arg('limit_count');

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

-- name: ProcessProblematicContracts :one
WITH valid_contracts AS (
    SELECT
        c.id,
        c.contract_number_sys,
        c.crdate,
        cp.pay_date,
        cp.pay_sum,
        COALESCE(array_agg(a.type_act::text) FILTER (WHERE a.type_act IS NOT NULL), ARRAY[]::text[]) AS act_types,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year,
        c.fakt_trade_name
    FROM contracts c
    INNER JOIN LATERAL (
        SELECT cp.pay_date, cp.pay_sum
        FROM contract_payments cp
        WHERE cp.contract_id = c.id
            AND cp.pay_date - c.crdate < make_interval(days => sqlc.arg('payment_days')::int)
        ORDER BY cp.pay_date ASC
        LIMIT 1
    ) cp ON TRUE
    LEFT JOIN acts a ON a.contract_id = c.id
    WHERE c.ref_contract_status_id = sqlc.arg('contract_status_id')::int
        AND c.ref_contract_year_type_id = sqlc.arg('contract_year_type_id')::int
        AND c.ref_contract_type_id = sqlc.arg('contract_type_id')::int
        AND c.organizer = false
        AND c.ref_subject_type_id IN (
            sqlc.arg('subject_type_customer')::int,
            sqlc.arg('subject_type_supplier')::int
        )
        AND (c.contract_sum >= sqlc.arg('sum_threshold') OR c.fakt_sum >= sqlc.arg('sum_threshold'))
    GROUP BY c.id, c.contract_number_sys, c.crdate, cp.pay_date, cp.pay_sum
),
deleted AS (
    DELETE FROM indicators.accelerated_payments pc
    WHERE NOT EXISTS (
        SELECT 1 FROM valid_contracts vc
        WHERE vc.contract_number_sys = pc.contract_number_sys
    )
    RETURNING pc.id
),
inserted AS (
    INSERT INTO indicators.accelerated_payments (
        id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
        customer_bin, supplier_bin, year, region_id, fakt_trade_name
    )
    SELECT
        id, contract_number_sys, crdate, pay_date, act_types, pay_sum,
        customer_bin, supplier_bin, fin_year, region_id, fakt_trade_name
    FROM valid_contracts
    ON CONFLICT (contract_number_sys) DO UPDATE SET
        id = EXCLUDED.id,
        crdate = EXCLUDED.crdate,
        pay_date = EXCLUDED.pay_date,
        act_types = EXCLUDED.act_types,
        pay_sum = EXCLUDED.pay_sum,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM deleted)::bigint AS deleted_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: UpdateProblematicContract :exec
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
    UPDATE indicators.accelerated_payments AS ap
    SET (status, assigned_to, reason) = (
        input.status,
        CASE
            WHEN input.status = input.in_progress_status THEN COALESCE(input.assigned_to, input.login)
            WHEN input.status = input.in_review_status THEN NULL
            ELSE ap.assigned_to
        END,
        CASE
            WHEN input.status = input.in_review_status THEN NULL
            ELSE COALESCE(input.reason, ap.reason)
        END
    )
    FROM input
    WHERE ap.id = input.indicator_id
    RETURNING ap.id AS updated_id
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
    updated.updated_id,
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
