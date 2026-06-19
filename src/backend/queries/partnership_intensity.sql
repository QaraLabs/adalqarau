-- name: ListPartnershipIntensities :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.status,
    csp.reason,
    csp.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(csp.hidden, false)::bool AS hidden,
    csp.year
FROM partnerships.partnership_intensity_years csp
LEFT JOIN users u ON csp.assigned_to = u.username
WHERE (sqlc.narg('status')::int IS NULL OR csp.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR csp.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR csp.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND csp.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND csp.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR csp.year = sqlc.arg('year'))
        )
    )
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%')
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'missing_bins' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
            OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'status' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.status END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'status' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.status END DESC NULLS LAST,
    CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
        OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END ASC,
    csp.customer_percentage DESC,
    csp.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListPartnershipIntensitiesAll :many
SELECT
    csp.id,
    csp.customer_bin,
    csp.supplier_bin,
    COALESCE(csp.count, 0)::int AS count,
    COALESCE(csp.customer_percentage, 0)::double precision AS customer_percentage,
    COALESCE(csp.supplier_percentage, 0)::double precision AS supplier_percentage,
    csp.status,
    csp.reason,
    csp.assigned_to,
    u.name AS assigned_to_name,
    COALESCE(csp.hidden, false)::bool AS hidden,
    csp.year
FROM partnerships.partnership_intensity_years csp
LEFT JOIN users u ON csp.assigned_to = u.username
WHERE (sqlc.narg('status')::int IS NULL OR csp.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR csp.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR csp.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND csp.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND csp.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR csp.year = sqlc.arg('year'))
        )
    )
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%')
ORDER BY
    CASE WHEN sqlc.arg('sort_field')::text = 'missing_bins' AND sqlc.arg('sort_asc')::bool IS TRUE
        THEN CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
            OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END
    END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.id END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'id' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.id END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_bin END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_bin' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_bin END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.count END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'count' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.count END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.customer_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'customer_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.customer_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.supplier_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'supplier_percentage' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.supplier_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'status' AND sqlc.arg('sort_asc')::bool IS TRUE THEN csp.status END ASC NULLS LAST,
    CASE WHEN sqlc.arg('sort_field')::text = 'status' AND sqlc.arg('sort_asc')::bool IS FALSE THEN csp.status END DESC NULLS LAST,
    CASE WHEN csp.customer_bin IS NULL OR TRIM(csp.customer_bin) = ''
        OR csp.supplier_bin IS NULL OR TRIM(csp.supplier_bin) = '' THEN 1 ELSE 0 END ASC,
    csp.customer_percentage DESC,
    csp.id ASC;

-- name: CountPartnershipIntensities :one
SELECT COUNT(*)
FROM partnerships.partnership_intensity_years csp
WHERE (sqlc.narg('status')::int IS NULL OR csp.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR csp.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR csp.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND csp.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND csp.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR csp.year = sqlc.arg('year'))
        )
    )
    AND (sqlc.narg('customer_search')::text IS NULL
        OR csp.customer_bin ILIKE sqlc.narg('customer_search') || '%')
    AND (sqlc.narg('supplier_search')::text IS NULL
        OR csp.supplier_bin ILIKE sqlc.narg('supplier_search') || '%')
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR csp.id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL
        OR CAST(csp.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%');

-- name: ListPartnershipContracts :many
SELECT
    id,
    contract_sum,
    fakt_sum,
    root_id,
    parent_id,
    customer_bin,
    supplier_bin,
    COALESCE(crdate::text, '') AS crdate,
    COALESCE(last_update_date::text, '') AS last_update_date,
    fin_year,
    fakt_trade_name
FROM contracts
WHERE customer_bin = sqlc.arg('customer_bin')::text
    AND supplier_bin = sqlc.arg('supplier_bin')::text
    AND id = root_id
    AND parent_id = 0
    AND (sqlc.arg('year')::int = 0 OR fin_year = sqlc.arg('year'))
    AND region_id = ANY(sqlc.arg('region_ids')::int[])
ORDER BY crdate DESC NULLS LAST, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountPartnershipContracts :one
SELECT COUNT(*)
FROM contracts
WHERE customer_bin = sqlc.arg('customer_bin')::text
    AND supplier_bin = sqlc.arg('supplier_bin')::text
    AND id = root_id
    AND parent_id = 0
    AND (sqlc.arg('year')::int = 0 OR fin_year = sqlc.arg('year'))
    AND region_id = ANY(sqlc.arg('region_ids')::int[]);

-- name: UpdatePartnershipIntensityStatus :exec
WITH updated AS (
    UPDATE partnerships.partnership_intensity_years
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

-- name: ProcessPartnershipIntensityBasePairsByYear :exec
INSERT INTO partnerships.partnership_intensity_years (
    customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year, status
)
SELECT
    customer_bin,
    supplier_bin,
    COUNT(*),
    0,
    0,
    false,
    MODE() WITHIN GROUP (ORDER BY region_id),
    fin_year,
    1
FROM contracts
WHERE id = root_id
    AND parent_id = 0
    AND ref_contract_year_type_id = 1
    AND ref_contract_type_id = 1
    AND customer_bin IS NOT NULL
    AND supplier_bin IS NOT NULL
    AND fin_year >= 2016
GROUP BY customer_bin, supplier_bin, fin_year
ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
    count = EXCLUDED.count,
    region_id = EXCLUDED.region_id;

-- name: UpdatePartnershipIntensitySupplierPercentageByYear :exec
WITH supplier_totals AS (
    SELECT supplier_bin, year, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year > 0
    GROUP BY supplier_bin, year
)
UPDATE partnerships.partnership_intensity_years csp
SET supplier_percentage = csp.count * 1.0 / st.total
FROM supplier_totals st
WHERE csp.supplier_bin = st.supplier_bin
    AND csp.year = st.year
    AND csp.year > 0;

-- name: UpdatePartnershipIntensityCustomerPercentageByYear :exec
WITH customer_totals AS (
    SELECT customer_bin, year, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year > 0
    GROUP BY customer_bin, year
)
UPDATE partnerships.partnership_intensity_years csp
SET customer_percentage = csp.count * 1.0 / ct.total
FROM customer_totals ct
WHERE csp.customer_bin = ct.customer_bin
    AND csp.year = ct.year
    AND csp.year > 0;

-- name: UpdatePartnershipIntensityHiddenByYear :exec
UPDATE partnerships.partnership_intensity_years
SET hidden = (
    count < sqlc.arg('min_count')::integer
    OR (supplier_percentage < sqlc.arg('threshold') AND customer_percentage < sqlc.arg('threshold'))
)
WHERE year > 0;

-- name: ProcessPartnershipIntensityAllTime :exec
INSERT INTO partnerships.partnership_intensity_years (
    customer_bin, supplier_bin, count, supplier_percentage, customer_percentage, hidden, region_id, year, status
)
SELECT
    customer_bin,
    supplier_bin,
    SUM(count),
    0,
    0,
    false,
    MODE() WITHIN GROUP (ORDER BY region_id),
    0,
    1
FROM partnerships.partnership_intensity_years
WHERE year > 0
GROUP BY customer_bin, supplier_bin
ON CONFLICT (customer_bin, supplier_bin, year) DO UPDATE SET
    count = EXCLUDED.count,
    region_id = EXCLUDED.region_id;

-- name: UpdatePartnershipIntensityPercentagesAllTime :exec
WITH supplier_totals AS (
    SELECT supplier_bin, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year = 0
    GROUP BY supplier_bin
),
customer_totals AS (
    SELECT customer_bin, SUM(count) AS total
    FROM partnerships.partnership_intensity_years
    WHERE year = 0
    GROUP BY customer_bin
)
UPDATE partnerships.partnership_intensity_years csp
SET
    supplier_percentage = csp.count * 1.0 / st.total,
    customer_percentage = csp.count * 1.0 / ct.total
FROM supplier_totals st, customer_totals ct
WHERE csp.supplier_bin = st.supplier_bin
    AND csp.customer_bin = ct.customer_bin
    AND csp.year = 0;

-- name: UpdatePartnershipIntensityHiddenAllTime :exec
UPDATE partnerships.partnership_intensity_years
SET hidden = (
    count < sqlc.arg('min_count')::integer
    OR (supplier_percentage < sqlc.arg('threshold') AND customer_percentage < sqlc.arg('threshold'))
)
WHERE year = 0;
