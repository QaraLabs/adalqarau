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

-- name: ListSeasonalYearEndSpikeYears :many
SELECT DISTINCT year
FROM indicators.seasonal_year_end_spike
WHERE hidden = false
ORDER BY year DESC;

-- name: ListSeasonalYearEndSpikes :many
SELECT
    s.id,
    s.evidence_key,
    s.evidence,
    s.customer_bin,
    s.supplier_bin,
    s.year,
    s.region_id,
    s.fakt_trade_name,
    s.total_sum,
    s.december_sum,
    s.december_share,
    s.payment_count,
    s.december_payment_count,
    s.contract_count,
    s.status,
    s.reason,
    s.assigned_to,
    u.name AS assigned_to_name,
    s.calculated_at
FROM indicators.seasonal_year_end_spike s
LEFT JOIN users u ON s.assigned_to = u.username
WHERE s.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR s.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR s.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR s.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR s.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('customer_search')::text IS NULL OR s.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR s.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(s.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY s.december_share DESC, s.december_sum DESC, s.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountSeasonalYearEndSpikes :one
SELECT COUNT(*)
FROM indicators.seasonal_year_end_spike s
WHERE s.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR s.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR s.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR s.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR s.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('customer_search')::text IS NULL OR s.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR s.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(s.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');

-- name: ProcessSeasonalYearEndSpike :one
WITH payment_base AS (
    SELECT
        c.id AS contract_id,
        c.contract_number_sys,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        EXTRACT(YEAR FROM p.pay_date)::integer AS year,
        c.fakt_trade_name,
        p.pay_date,
        p.pay_sum
    FROM contracts c
    INNER JOIN contract_payments p ON p.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND p.pay_date IS NOT NULL
        AND p.pay_sum > 0
),
aggregated AS (
    SELECT
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        SUM(pay_sum) AS total_sum,
        SUM(pay_sum) FILTER (WHERE EXTRACT(MONTH FROM pay_date) = 12) AS december_sum,
        COUNT(*)::integer AS payment_count,
        COUNT(*) FILTER (WHERE EXTRACT(MONTH FROM pay_date) = 12)::integer AS december_payment_count,
        COUNT(DISTINCT contract_id)::integer AS contract_count
    FROM payment_base
    GROUP BY customer_bin, supplier_bin, region_id, year, fakt_trade_name
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', customer_bin, supplier_bin, region_id, year, fakt_trade_name)) AS evidence_key,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        total_sum,
        COALESCE(december_sum, 0) AS december_sum,
        COALESCE(december_sum, 0) / NULLIF(total_sum, 0) AS december_share,
        payment_count,
        december_payment_count,
        contract_count
    FROM aggregated
    WHERE total_sum >= sqlc.arg('min_total_sum')::numeric
        AND payment_count >= sqlc.arg('min_payment_count')::integer
        AND COALESCE(december_sum, 0) / NULLIF(total_sum, 0) >= sqlc.arg('december_share_threshold')::numeric
),
contracts_json AS (
    SELECT
        v.evidence_key,
        jsonb_agg(
            jsonb_build_object(
                'contract_id', pb.contract_id,
                'contract_number_sys', pb.contract_number_sys,
                'pay_date', pb.pay_date,
                'pay_sum', pb.pay_sum
            )
            ORDER BY pb.pay_date, pb.contract_id
        ) AS payments
    FROM valid v
    INNER JOIN payment_base pb
        ON pb.customer_bin = v.customer_bin
        AND pb.supplier_bin = v.supplier_bin
        AND pb.region_id = v.region_id
        AND pb.year = v.year
        AND pb.fakt_trade_name = v.fakt_trade_name
    GROUP BY v.evidence_key
),
hidden AS (
    UPDATE indicators.seasonal_year_end_spike s
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = s.evidence_key
        )
    RETURNING s.id
),
inserted AS (
    INSERT INTO indicators.seasonal_year_end_spike (
        evidence_key,
        evidence,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        total_sum,
        december_sum,
        december_share,
        payment_count,
        december_payment_count,
        contract_count,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object('payments', COALESCE(cj.payments, '[]'::jsonb)),
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.total_sum,
        v.december_sum,
        v.december_share,
        v.payment_count,
        v.december_payment_count,
        v.contract_count,
        false,
        NOW()
    FROM valid v
    LEFT JOIN contracts_json cj ON cj.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        total_sum = EXCLUDED.total_sum,
        december_sum = EXCLUDED.december_sum,
        december_share = EXCLUDED.december_share,
        payment_count = EXCLUDED.payment_count,
        december_payment_count = EXCLUDED.december_payment_count,
        contract_count = EXCLUDED.contract_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.seasonal_year_end_spike.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.seasonal_year_end_spike.total_sum IS DISTINCT FROM EXCLUDED.total_sum
        OR indicators.seasonal_year_end_spike.december_sum IS DISTINCT FROM EXCLUDED.december_sum
        OR indicators.seasonal_year_end_spike.december_share IS DISTINCT FROM EXCLUDED.december_share
        OR indicators.seasonal_year_end_spike.payment_count IS DISTINCT FROM EXCLUDED.payment_count
        OR indicators.seasonal_year_end_spike.december_payment_count IS DISTINCT FROM EXCLUDED.december_payment_count
        OR indicators.seasonal_year_end_spike.contract_count IS DISTINCT FROM EXCLUDED.contract_count
        OR indicators.seasonal_year_end_spike.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetSeasonalYearEndSpikeLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.seasonal_year_end_spike
WHERE hidden = false;

-- name: UpdateSeasonalYearEndSpikeStatus :exec
WITH updated AS (
    UPDATE indicators.seasonal_year_end_spike
    SET status = sqlc.arg('status')::integer,
        assigned_to = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_progress')::integer
                THEN COALESCE(sqlc.narg('assigned_to')::text, sqlc.arg('login')::text)
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE assigned_to
        END,
        reason = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE COALESCE(sqlc.narg('reason')::text, reason)
        END
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id
),
last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')::integer
        AND indicator_id = sqlc.arg('id')::bigint
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    sqlc.arg('indicator')::integer,
    updated.id,
    sqlc.arg('event_status')::integer,
    sqlc.arg('login')::text,
    sqlc.arg('created_at')::timestamptz,
    sqlc.narg('reason')::text
FROM updated
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = sqlc.arg('event_status')::integer
        AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason')::text, '')
);

-- name: ListDuplicatePlanCostYears :many
SELECT DISTINCT year
FROM indicators.duplicate_plan_costs
WHERE hidden = false
ORDER BY year DESC;

-- name: ListDuplicatePlanCosts :many
SELECT
    d.id,
    d.evidence_key,
    d.evidence,
    d.customer_bin,
    d.supplier_bin,
    d.year,
    d.region_id,
    d.fakt_trade_name,
    d.ref_enstru_code,
    d.ref_enstru_name,
    d.ref_units_code,
    d.duplicate_sum,
    d.duplicate_count,
    d.contract_count,
    d.status,
    d.reason,
    d.assigned_to,
    u.name AS assigned_to_name,
    d.calculated_at
FROM indicators.duplicate_plan_costs d
LEFT JOIN users u ON d.assigned_to = u.username
WHERE d.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR d.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR d.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR d.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR d.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('tru_code')::text IS NULL OR d.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR d.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR d.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(d.id AS TEXT) ILIKE sqlc.narg('id_search') || '%')
ORDER BY d.duplicate_count DESC, d.duplicate_sum DESC, d.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountDuplicatePlanCosts :one
SELECT COUNT(*)
FROM indicators.duplicate_plan_costs d
WHERE d.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR d.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR d.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR d.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR d.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('tru_code')::text IS NULL OR d.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR d.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR d.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search')::text IS NULL OR CAST(d.id AS TEXT) ILIKE sqlc.narg('id_search') || '%');

-- name: ProcessDuplicatePlanCosts :one
WITH plan_items AS (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        c.fakt_trade_name,
        COALESCE(cp.ref_enstru_code, '') AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        LOWER(REGEXP_REPLACE(TRIM(CONCAT_WS(' ', cp.desc_ru, cp.extra_desc_ru)), '\s+', ' ', 'g')) AS normalized_description,
        ROUND(cp.price::numeric, 2) AS normalized_price,
        ROUND(cp.count::numeric, 6) AS normalized_quantity,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS plan_sum
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.ref_enstru_code, '') <> ''
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
),
grouped AS (
    SELECT
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        plan_sum,
        MAX(ref_enstru_name) AS ref_enstru_name,
        COUNT(*)::integer AS duplicate_count,
        COUNT(DISTINCT contract_id)::integer AS contract_count
    FROM plan_items
    GROUP BY
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        plan_sum
    HAVING COUNT(*) >= sqlc.arg('min_duplicate_count')::integer
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', contract_id, ref_enstru_code, ref_units_code, normalized_description, normalized_price, normalized_quantity, plan_sum)) AS evidence_key,
        contract_id,
        customer_bin,
        supplier_bin,
        region_id,
        year,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        normalized_description,
        normalized_price,
        normalized_quantity,
        plan_sum AS duplicate_sum,
        ref_enstru_name,
        duplicate_count,
        contract_count
    FROM grouped
),
evidence AS (
    SELECT
        v.evidence_key,
        jsonb_agg(
            jsonb_build_object(
                'contract_id', pi.contract_id,
                'contract_plan_id', pi.contract_plan_id,
                'normalized_description', pi.normalized_description,
                'price', pi.normalized_price,
                'count', pi.normalized_quantity,
                'plan_sum', pi.plan_sum
            )
            ORDER BY pi.contract_id, pi.contract_plan_id
        ) AS plan_items
    FROM valid v
    INNER JOIN plan_items pi
        ON pi.customer_bin = v.customer_bin
        AND pi.supplier_bin = v.supplier_bin
        AND pi.contract_id = v.contract_id
        AND pi.region_id = v.region_id
        AND pi.year = v.year
        AND pi.fakt_trade_name = v.fakt_trade_name
        AND pi.ref_enstru_code = v.ref_enstru_code
        AND pi.ref_units_code = v.ref_units_code
        AND pi.normalized_description = v.normalized_description
        AND pi.normalized_price = v.normalized_price
        AND pi.normalized_quantity = v.normalized_quantity
        AND pi.plan_sum = v.duplicate_sum
    GROUP BY v.evidence_key
),
hidden AS (
    UPDATE indicators.duplicate_plan_costs d
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = d.evidence_key
        )
    RETURNING d.id
),
inserted AS (
    INSERT INTO indicators.duplicate_plan_costs (
        evidence_key,
        evidence,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        duplicate_sum,
        duplicate_count,
        contract_count,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object('plan_items', COALESCE(e.plan_items, '[]'::jsonb)),
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.ref_enstru_code,
        v.ref_enstru_name,
        v.ref_units_code,
        v.duplicate_sum,
        v.duplicate_count,
        v.contract_count,
        false,
        NOW()
    FROM valid v
    LEFT JOIN evidence e ON e.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_units_code = EXCLUDED.ref_units_code,
        duplicate_sum = EXCLUDED.duplicate_sum,
        duplicate_count = EXCLUDED.duplicate_count,
        contract_count = EXCLUDED.contract_count,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.duplicate_plan_costs.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.duplicate_plan_costs.ref_enstru_name IS DISTINCT FROM EXCLUDED.ref_enstru_name
        OR indicators.duplicate_plan_costs.duplicate_sum IS DISTINCT FROM EXCLUDED.duplicate_sum
        OR indicators.duplicate_plan_costs.duplicate_count IS DISTINCT FROM EXCLUDED.duplicate_count
        OR indicators.duplicate_plan_costs.contract_count IS DISTINCT FROM EXCLUDED.contract_count
        OR indicators.duplicate_plan_costs.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetDuplicatePlanCostsLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.duplicate_plan_costs
WHERE hidden = false;

-- name: UpdateDuplicatePlanCostStatus :exec
WITH updated AS (
    UPDATE indicators.duplicate_plan_costs
    SET status = sqlc.arg('status')::integer,
        assigned_to = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_progress')::integer
                THEN COALESCE(sqlc.narg('assigned_to')::text, sqlc.arg('login')::text)
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE assigned_to
        END,
        reason = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE COALESCE(sqlc.narg('reason')::text, reason)
        END
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id
),
last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')::integer
        AND indicator_id = sqlc.arg('id')::bigint
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    sqlc.arg('indicator')::integer,
    updated.id,
    sqlc.arg('event_status')::integer,
    sqlc.arg('login')::text,
    sqlc.arg('created_at')::timestamptz,
    sqlc.narg('reason')::text
FROM updated
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = sqlc.arg('event_status')::integer
        AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason')::text, '')
);

-- name: ListUnitQuantityAnomalyYears :many
SELECT DISTINCT year
FROM indicators.unit_quantity_anomalies
WHERE hidden = false
ORDER BY year DESC;

-- name: ListUnitQuantityAnomalies :many
SELECT
    q.id,
    q.evidence_key,
    q.evidence,
    q.contract_id,
    q.contract_plan_id,
    q.customer_bin,
    q.supplier_bin,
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
    q.status,
    q.reason,
    q.assigned_to,
    u.name AS assigned_to_name,
    q.calculated_at
FROM indicators.unit_quantity_anomalies q
LEFT JOIN users u ON q.assigned_to = u.username
WHERE q.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR q.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR q.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR q.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR q.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('tru_code')::text IS NULL OR q.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR q.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR q.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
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
ORDER BY ABS(q.zscore) DESC, q.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountUnitQuantityAnomalies :one
SELECT COUNT(*)
FROM indicators.unit_quantity_anomalies q
WHERE q.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR q.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR q.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR q.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR q.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('tru_code')::text IS NULL OR q.ref_enstru_code ILIKE sqlc.narg('tru_code') || '%')
    AND (sqlc.narg('customer_search')::text IS NULL OR q.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR q.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR q.id = sqlc.narg('id_search_id')
        OR q.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(q.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        OR CAST(q.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    );

-- name: ProcessUnitQuantityAnomalies :one
WITH plan_items AS (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        c.fakt_trade_name,
        COALESCE(cp.ref_enstru_code, '') AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL
                AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        cp.count::numeric AS quantity,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) AS amount
    FROM contract_plans cp
    INNER JOIN contracts c ON c.id = cp.contract_id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND COALESCE(cp.ref_enstru_code, '') <> ''
        AND COALESCE(cp.ref_units_code, '') <> ''
        AND cp.count IS NOT NULL
        AND cp.count > 0
        AND COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0) > 0
),
priced AS (
    SELECT
        *,
        amount / NULLIF(quantity, 0) AS unit_price
    FROM plan_items
),
stats AS (
    SELECT
        ref_enstru_code,
        ref_units_code,
        year,
        COUNT(*)::integer AS group_size,
        AVG(unit_price) AS group_avg_unit_price,
        STDDEV_SAMP(unit_price) AS group_stddev_unit_price
    FROM priced
    GROUP BY ref_enstru_code, ref_units_code, year
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', p.contract_id, p.contract_plan_id)) AS evidence_key,
        p.contract_id,
        p.contract_plan_id,
        p.customer_bin,
        p.supplier_bin,
        p.region_id,
        p.year,
        p.fakt_trade_name,
        p.ref_enstru_code,
        p.ref_enstru_name,
        p.ref_units_code,
        p.quantity,
        p.amount,
        p.unit_price,
        s.group_avg_unit_price,
        s.group_stddev_unit_price,
        ((p.unit_price - s.group_avg_unit_price) / s.group_stddev_unit_price) AS zscore,
        s.group_size
    FROM priced p
    INNER JOIN stats s
        ON s.ref_enstru_code = p.ref_enstru_code
        AND s.ref_units_code = p.ref_units_code
        AND s.year = p.year
    WHERE s.group_size >= sqlc.arg('min_group_size')::integer
        AND s.group_stddev_unit_price > 0
        AND ABS((p.unit_price - s.group_avg_unit_price) / s.group_stddev_unit_price)
            >= sqlc.arg('zscore_threshold')::numeric
),
hidden AS (
    UPDATE indicators.unit_quantity_anomalies q
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = q.evidence_key
        )
    RETURNING q.id
),
inserted AS (
    INSERT INTO indicators.unit_quantity_anomalies (
        evidence_key,
        evidence,
        contract_id,
        contract_plan_id,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        quantity,
        amount,
        unit_price,
        group_avg_unit_price,
        group_stddev_unit_price,
        zscore,
        group_size,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object(
            'contract_id', v.contract_id,
            'contract_plan_id', v.contract_plan_id,
            'ref_enstru_code', v.ref_enstru_code,
            'ref_units_code', v.ref_units_code
        ),
        v.contract_id,
        v.contract_plan_id,
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.ref_enstru_code,
        v.ref_enstru_name,
        v.ref_units_code,
        v.quantity,
        v.amount,
        v.unit_price,
        v.group_avg_unit_price,
        v.group_stddev_unit_price,
        v.zscore,
        v.group_size,
        false,
        NOW()
    FROM valid v
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_id = EXCLUDED.contract_id,
        contract_plan_id = EXCLUDED.contract_plan_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_units_code = EXCLUDED.ref_units_code,
        quantity = EXCLUDED.quantity,
        amount = EXCLUDED.amount,
        unit_price = EXCLUDED.unit_price,
        group_avg_unit_price = EXCLUDED.group_avg_unit_price,
        group_stddev_unit_price = EXCLUDED.group_stddev_unit_price,
        zscore = EXCLUDED.zscore,
        group_size = EXCLUDED.group_size,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.unit_quantity_anomalies.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.unit_quantity_anomalies.quantity IS DISTINCT FROM EXCLUDED.quantity
        OR indicators.unit_quantity_anomalies.amount IS DISTINCT FROM EXCLUDED.amount
        OR indicators.unit_quantity_anomalies.unit_price IS DISTINCT FROM EXCLUDED.unit_price
        OR indicators.unit_quantity_anomalies.group_avg_unit_price IS DISTINCT FROM EXCLUDED.group_avg_unit_price
        OR indicators.unit_quantity_anomalies.group_stddev_unit_price IS DISTINCT FROM EXCLUDED.group_stddev_unit_price
        OR indicators.unit_quantity_anomalies.zscore IS DISTINCT FROM EXCLUDED.zscore
        OR indicators.unit_quantity_anomalies.group_size IS DISTINCT FROM EXCLUDED.group_size
        OR indicators.unit_quantity_anomalies.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetUnitQuantityAnomaliesLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.unit_quantity_anomalies
WHERE hidden = false;

-- name: UpdateUnitQuantityAnomalyStatus :exec
WITH updated AS (
    UPDATE indicators.unit_quantity_anomalies
    SET status = sqlc.arg('status')::integer,
        assigned_to = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_progress')::integer
                THEN COALESCE(sqlc.narg('assigned_to')::text, sqlc.arg('login')::text)
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE assigned_to
        END,
        reason = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE COALESCE(sqlc.narg('reason')::text, reason)
        END
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id
),
last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')::integer
        AND indicator_id = sqlc.arg('id')::bigint
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    sqlc.arg('indicator')::integer,
    updated.id,
    sqlc.arg('event_status')::integer,
    sqlc.arg('login')::text,
    sqlc.arg('created_at')::timestamptz,
    sqlc.narg('reason')::text
FROM updated
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = sqlc.arg('event_status')::integer
        AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason')::text, '')
);

-- name: ListPrePaymentSumMultiplierYears :many
SELECT DISTINCT year
FROM indicators.pre_payment_sum_multiplier
WHERE hidden = false
ORDER BY year DESC;

-- name: ListPrePaymentSumMultipliers :many
SELECT
    p.id,
    p.evidence_key,
    p.evidence,
    p.contract_id,
    p.customer_bin,
    p.supplier_bin,
    p.year,
    p.region_id,
    p.fakt_trade_name,
    p.contract_sum,
    p.pre_payment_sum,
    p.early_payment_sum,
    p.payment_multiplier,
    p.first_payment_date,
    p.last_payment_date,
    p.payment_count,
    p.payment_days,
    p.status,
    p.reason,
    p.assigned_to,
    u.name AS assigned_to_name,
    p.calculated_at
FROM indicators.pre_payment_sum_multiplier p
LEFT JOIN users u ON p.assigned_to = u.username
WHERE p.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR p.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR p.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR p.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR p.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('customer_search')::text IS NULL OR p.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR p.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR p.id = sqlc.narg('id_search_id')
        OR p.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(p.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        OR CAST(p.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
ORDER BY p.payment_multiplier DESC, p.early_payment_sum DESC, p.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountPrePaymentSumMultipliers :one
SELECT COUNT(*)
FROM indicators.pre_payment_sum_multiplier p
WHERE p.hidden = false
    AND (sqlc.narg('status')::int IS NULL OR p.status = sqlc.narg('status'))
    AND (sqlc.narg('year')::int IS NULL OR p.year = sqlc.narg('year'))
    AND (sqlc.narg('region_ids')::int[] IS NULL OR p.region_id = ANY(sqlc.narg('region_ids')))
    AND (sqlc.narg('trade_method_name')::text IS NULL OR p.fakt_trade_name = sqlc.narg('trade_method_name'))
    AND (sqlc.narg('customer_search')::text IS NULL OR p.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL OR p.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR p.id = sqlc.narg('id_search_id')
        OR p.contract_id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(p.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
        OR CAST(p.contract_id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    );

-- name: ProcessPrePaymentSumMultipliers :one
WITH root_contracts AS (
    SELECT
        c.id AS root_contract_id,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        c.fakt_trade_name,
        c.contract_sum AS root_contract_sum
    FROM contracts c
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND c.contract_sum > 0
),
latest_contracts AS (
    SELECT DISTINCT ON (c.root_id)
        c.root_id,
        c.id AS contract_id,
        c.contract_number_sys,
        c.contract_sum,
        c.crdate
    FROM contracts c
    WHERE c.ref_contract_year_type_id = 1
        AND c.ref_contract_type_id = 1
        AND c.contract_sum > 0
        AND c.crdate IS NOT NULL
    ORDER BY c.root_id, COALESCE(c.last_update_date, c.crdate) DESC NULLS LAST, c.id DESC
),
early_payments AS (
    SELECT
        lc.contract_id,
        SUM(p.pay_sum) AS early_payment_sum,
        MIN(p.pay_date) AS first_payment_date,
        MAX(p.pay_date) AS last_payment_date,
        COUNT(*)::integer AS payment_count
    FROM latest_contracts lc
    INNER JOIN contract_payments p ON p.contract_id = lc.contract_id
    WHERE p.pay_date IS NOT NULL
        AND p.pay_sum > 0
        AND p.pay_date >= lc.crdate
        AND p.pay_date <= lc.crdate + sqlc.arg('payment_days')::integer * INTERVAL '1 day'
    GROUP BY lc.contract_id
),
valid AS (
    SELECT
        md5(CONCAT_WS('|', r.root_contract_id, lc.contract_id)) AS evidence_key,
        lc.contract_id,
        r.customer_bin,
        r.supplier_bin,
        r.region_id,
        r.year,
        r.fakt_trade_name,
        lc.contract_sum,
        r.root_contract_sum AS pre_payment_sum,
        e.early_payment_sum,
        (lc.contract_sum - r.root_contract_sum) / NULLIF(r.root_contract_sum, 0) AS payment_multiplier,
        e.first_payment_date,
        e.last_payment_date,
        e.payment_count,
        sqlc.arg('payment_days')::integer AS payment_days
    FROM root_contracts r
    INNER JOIN latest_contracts lc ON lc.root_id = r.root_contract_id
    INNER JOIN early_payments e ON e.contract_id = lc.contract_id
    WHERE lc.contract_id <> r.root_contract_id
        AND (lc.contract_sum - r.root_contract_sum) / NULLIF(r.root_contract_sum, 0)
            >= sqlc.arg('growth_threshold')::numeric
),
payments_json AS (
    SELECT
        v.evidence_key,
        jsonb_agg(
            jsonb_build_object(
                'contract_id', v.contract_id,
                'root_contract_sum', v.pre_payment_sum,
                'latest_contract_sum', v.contract_sum,
                'growth_ratio', v.payment_multiplier,
                'pay_date', p.pay_date,
                'pay_sum', p.pay_sum
            )
            ORDER BY p.pay_date
        ) AS payments
    FROM valid v
    INNER JOIN latest_contracts lc ON lc.contract_id = v.contract_id
    INNER JOIN contract_payments p ON p.contract_id = v.contract_id
    WHERE p.pay_date IS NOT NULL
        AND p.pay_sum > 0
        AND p.pay_date >= lc.crdate
        AND p.pay_date <= lc.crdate + sqlc.arg('payment_days')::integer * INTERVAL '1 day'
    GROUP BY v.evidence_key
),
hidden AS (
    UPDATE indicators.pre_payment_sum_multiplier p
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1
            FROM valid v
            WHERE v.evidence_key = p.evidence_key
        )
    RETURNING p.id
),
inserted AS (
    INSERT INTO indicators.pre_payment_sum_multiplier (
        evidence_key,
        evidence,
        contract_id,
        customer_bin,
        supplier_bin,
        year,
        region_id,
        fakt_trade_name,
        contract_sum,
        pre_payment_sum,
        early_payment_sum,
        payment_multiplier,
        first_payment_date,
        last_payment_date,
        payment_count,
        payment_days,
        hidden,
        calculated_at
    )
    SELECT
        v.evidence_key,
        jsonb_build_object('payments', COALESCE(pj.payments, '[]'::jsonb)),
        v.contract_id,
        v.customer_bin,
        v.supplier_bin,
        v.year,
        v.region_id,
        v.fakt_trade_name,
        v.contract_sum,
        v.pre_payment_sum,
        v.early_payment_sum,
        v.payment_multiplier,
        v.first_payment_date,
        v.last_payment_date,
        v.payment_count,
        v.payment_days,
        false,
        NOW()
    FROM valid v
    LEFT JOIN payments_json pj ON pj.evidence_key = v.evidence_key
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_id = EXCLUDED.contract_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        year = EXCLUDED.year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        contract_sum = EXCLUDED.contract_sum,
        pre_payment_sum = EXCLUDED.pre_payment_sum,
        early_payment_sum = EXCLUDED.early_payment_sum,
        payment_multiplier = EXCLUDED.payment_multiplier,
        first_payment_date = EXCLUDED.first_payment_date,
        last_payment_date = EXCLUDED.last_payment_date,
        payment_count = EXCLUDED.payment_count,
        payment_days = EXCLUDED.payment_days,
        hidden = false,
        calculated_at = EXCLUDED.calculated_at
    WHERE indicators.pre_payment_sum_multiplier.evidence IS DISTINCT FROM EXCLUDED.evidence
        OR indicators.pre_payment_sum_multiplier.contract_sum IS DISTINCT FROM EXCLUDED.contract_sum
        OR indicators.pre_payment_sum_multiplier.pre_payment_sum IS DISTINCT FROM EXCLUDED.pre_payment_sum
        OR indicators.pre_payment_sum_multiplier.early_payment_sum IS DISTINCT FROM EXCLUDED.early_payment_sum
        OR indicators.pre_payment_sum_multiplier.payment_multiplier IS DISTINCT FROM EXCLUDED.payment_multiplier
        OR indicators.pre_payment_sum_multiplier.first_payment_date IS DISTINCT FROM EXCLUDED.first_payment_date
        OR indicators.pre_payment_sum_multiplier.last_payment_date IS DISTINCT FROM EXCLUDED.last_payment_date
        OR indicators.pre_payment_sum_multiplier.payment_count IS DISTINCT FROM EXCLUDED.payment_count
        OR indicators.pre_payment_sum_multiplier.payment_days IS DISTINCT FROM EXCLUDED.payment_days
        OR indicators.pre_payment_sum_multiplier.hidden IS DISTINCT FROM false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetPrePaymentSumMultipliersLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.pre_payment_sum_multiplier
WHERE hidden = false;

-- name: UpdatePrePaymentSumMultiplierStatus :exec
WITH updated AS (
    UPDATE indicators.pre_payment_sum_multiplier
    SET status = sqlc.arg('status')::integer,
        assigned_to = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_progress')::integer
                THEN COALESCE(sqlc.narg('assigned_to')::text, sqlc.arg('login')::text)
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE assigned_to
        END,
        reason = CASE
            WHEN sqlc.arg('status')::integer = sqlc.arg('in_review')::integer THEN NULL
            ELSE COALESCE(sqlc.narg('reason')::text, reason)
        END
    WHERE id = sqlc.arg('id')::bigint
    RETURNING id
),
last_event AS (
    SELECT status, reason
    FROM indicator_events
    WHERE indicator = sqlc.arg('indicator')::integer
        AND indicator_id = sqlc.arg('id')::bigint
    ORDER BY id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    sqlc.arg('indicator')::integer,
    updated.id,
    sqlc.arg('event_status')::integer,
    sqlc.arg('login')::text,
    sqlc.arg('created_at')::timestamptz,
    sqlc.narg('reason')::text
FROM updated
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = sqlc.arg('event_status')::integer
        AND COALESCE(last_event.reason, '') = COALESCE(sqlc.narg('reason')::text, '')
);
