-- name: GetJointBiddersPairs :many
SELECT
    fc.id,
    fc.participant_bin_1,
    fc.participant_bin_2,
    fc.joint_tender_count,
    fc.participant_1_total,
    fc.participant_2_total,
    fc.participant_1_percentage,
    fc.participant_2_percentage,
    fc.max_percentage,
    fc.region_id,
    fc.year,
    fc.status,
    fc.reason,
    fc.assigned_to,
    u.name AS assigned_to_name,
    fc.hidden
FROM partnerships.joint_bidders_2_years fc
LEFT JOIN users u ON fc.assigned_to = u.username
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 1
        OR fc.participant_bin_1 = (sqlc.arg('filter_bins')::text[])[1]
        OR fc.participant_bin_2 = (sqlc.arg('filter_bins')::text[])[1]
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 2
        OR (
            fc.participant_bin_1 = ANY(sqlc.arg('filter_bins')::text[])
            AND fc.participant_bin_2 = ANY(sqlc.arg('filter_bins')::text[])
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'joint_tender_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.joint_tender_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'joint_tender_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.joint_tender_count END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_total' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_1_total END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_total' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_1_total END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_total' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_2_total END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_total' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_2_total END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_1_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_1_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_2_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_2_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'max_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.max_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'max_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.max_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.region_id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text IS NULL THEN fc.max_percentage END DESC NULLS LAST,
    fc.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetJointBiddersPairsAll :many
SELECT
    fc.id,
    fc.participant_bin_1,
    fc.participant_bin_2,
    fc.joint_tender_count,
    fc.participant_1_total,
    fc.participant_2_total,
    fc.participant_1_percentage,
    fc.participant_2_percentage,
    fc.max_percentage,
    fc.region_id,
    fc.year,
    fc.status,
    fc.reason,
    fc.assigned_to,
    u.name AS assigned_to_name,
    fc.hidden
FROM partnerships.joint_bidders_2_years fc
LEFT JOIN users u ON fc.assigned_to = u.username
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 1
        OR fc.participant_bin_1 = (sqlc.arg('filter_bins')::text[])[1]
        OR fc.participant_bin_2 = (sqlc.arg('filter_bins')::text[])[1]
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 2
        OR (
            fc.participant_bin_1 = ANY(sqlc.arg('filter_bins')::text[])
            AND fc.participant_bin_2 = ANY(sqlc.arg('filter_bins')::text[])
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id DESC;

-- name: CountJointBiddersPairs :one
SELECT COUNT(*)
FROM partnerships.joint_bidders_2_years fc
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 1
        OR fc.participant_bin_1 = (sqlc.arg('filter_bins')::text[])[1]
        OR fc.participant_bin_2 = (sqlc.arg('filter_bins')::text[])[1]
    )
    AND (
        sqlc.arg('filter_bins_count')::int <> 2
        OR (
            fc.participant_bin_1 = ANY(sqlc.arg('filter_bins')::text[])
            AND fc.participant_bin_2 = ANY(sqlc.arg('filter_bins')::text[])
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    );

-- name: GetJointBiddersTriples :many
SELECT
    fc.id,
    fc.participant_bin_1,
    fc.participant_bin_2,
    fc.participant_bin_3,
    fc.joint_tender_count,
    fc.participant_1_total,
    fc.participant_2_total,
    fc.participant_3_total,
    fc.participant_1_percentage,
    fc.participant_2_percentage,
    fc.participant_3_percentage,
    fc.max_percentage,
    fc.region_id,
    fc.year,
    fc.status,
    fc.reason,
    fc.assigned_to,
    u.name AS assigned_to_name,
    fc.hidden
FROM partnerships.joint_bidders_3_years fc
LEFT JOIN users u ON fc.assigned_to = u.username
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
ORDER BY
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'joint_tender_count' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.joint_tender_count END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'joint_tender_count' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.joint_tender_count END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_total' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_1_total END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_total' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_1_total END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_total' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_2_total END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_total' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_2_total END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_3_total' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_3_total END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_3_total' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_3_total END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_1_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_1_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_1_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_2_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_2_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_2_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_3_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.participant_3_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'participant_3_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.participant_3_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'max_percentage' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.max_percentage END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'max_percentage' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.max_percentage END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.region_id END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'region_id' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.region_id END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.year END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'year' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.year END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS TRUE THEN fc.status END ASC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text = 'status' AND sqlc.narg('sort_asc')::bool IS FALSE THEN fc.status END DESC NULLS LAST,
    CASE WHEN sqlc.narg('sort_field')::text IS NULL THEN fc.max_percentage END DESC NULLS LAST,
    fc.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetJointBiddersTriplesAll :many
SELECT
    fc.id,
    fc.participant_bin_1,
    fc.participant_bin_2,
    fc.participant_bin_3,
    fc.joint_tender_count,
    fc.participant_1_total,
    fc.participant_2_total,
    fc.participant_3_total,
    fc.participant_1_percentage,
    fc.participant_2_percentage,
    fc.participant_3_percentage,
    fc.max_percentage,
    fc.region_id,
    fc.year,
    fc.status,
    fc.reason,
    fc.assigned_to,
    u.name AS assigned_to_name,
    fc.hidden
FROM partnerships.joint_bidders_3_years fc
LEFT JOIN users u ON fc.assigned_to = u.username
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    )
ORDER BY fc.max_percentage DESC NULLS LAST, fc.id DESC;

-- name: CountJointBiddersTriples :one
SELECT COUNT(*)
FROM partnerships.joint_bidders_3_years fc
WHERE
    (sqlc.narg('status')::int IS NULL OR sqlc.narg('status')::int = 0 OR fc.status = sqlc.narg('status'))
    AND (sqlc.arg('include_hidden')::bool OR fc.hidden = false)
    AND (sqlc.narg('region_ids')::int[] IS NULL OR fc.region_id = ANY(sqlc.narg('region_ids')))
    AND (
        (sqlc.arg('year_filter_mode')::int = 1 AND fc.year = 0)
        OR (sqlc.arg('year_filter_mode')::int = 2 AND fc.year > 0)
        OR (
            sqlc.arg('year_filter_mode')::int = 0
            AND (sqlc.arg('year')::int = 0 OR fc.year = sqlc.arg('year')::int)
        )
    )
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('customer_search') || '%'
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR fc.participant_bin_1 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_2 ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR fc.participant_bin_3 ILIKE '%' || sqlc.narg('supplier_search') || '%'
    )
    AND (
        sqlc.narg('id_search_id')::bigint IS NULL
        OR fc.id = sqlc.narg('id_search_id')
    )
    AND (
        sqlc.narg('id_search_text')::text IS NULL
        OR CAST(fc.id AS TEXT) ILIKE sqlc.narg('id_search_text') || '%'
    );

-- name: ListJointBiddersYears :many
SELECT DISTINCT year
FROM partnerships.joint_bidders_2_years
ORDER BY year DESC;

-- name: UpdateJointBiddersPairStatus :exec
WITH input AS (
    SELECT
        sqlc.arg('status')::integer AS status,
        sqlc.arg('id')::bigint AS indicator_id,
        sqlc.arg('indicator')::integer AS indicator,
        sqlc.arg('login')::text AS login,
        sqlc.arg('created_at')::timestamptz AS created_at,
        sqlc.narg('reason')::text AS reason,
        sqlc.arg('in_progress_status')::integer AS in_progress_status,
        sqlc.narg('assigned_to')::text AS assigned_to,
        sqlc.arg('in_review_status')::integer AS in_review_status
),
updated AS (
    UPDATE partnerships.joint_bidders_2_years AS jb
    SET (status, reason, assigned_to, updated_at) = (
        input.status,
        CASE
            WHEN input.status = input.in_review_status THEN NULL
            ELSE COALESCE(input.reason, jb.reason)
        END,
        CASE
            WHEN input.status = input.in_progress_status THEN COALESCE(input.assigned_to, input.login)
            WHEN input.status = input.in_review_status THEN NULL
            ELSE jb.assigned_to
        END,
        CURRENT_TIMESTAMP
    )
    FROM input
    WHERE jb.id = input.indicator_id
    RETURNING jb.id AS updated_id
),
last_event AS (
    SELECT ie.status, ie.reason
    FROM indicator_events ie
    CROSS JOIN input
    WHERE ie.indicator = input.indicator AND ie.indicator_id = input.indicator_id
    ORDER BY ie.id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    input.indicator,
    updated.updated_id,
    input.status,
    input.login,
    input.created_at,
    input.reason
FROM updated
CROSS JOIN input
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = input.status
        AND COALESCE(last_event.reason, '') = COALESCE(input.reason, '')
);

-- name: UpdateJointBiddersTripleStatus :exec
WITH input AS (
    SELECT
        sqlc.arg('status')::integer AS status,
        sqlc.arg('id')::bigint AS indicator_id,
        sqlc.arg('indicator')::integer AS indicator,
        sqlc.arg('login')::text AS login,
        sqlc.arg('created_at')::timestamptz AS created_at,
        sqlc.narg('reason')::text AS reason,
        sqlc.arg('in_progress_status')::integer AS in_progress_status,
        sqlc.narg('assigned_to')::text AS assigned_to,
        sqlc.arg('in_review_status')::integer AS in_review_status
),
updated AS (
    UPDATE partnerships.joint_bidders_3_years AS jb
    SET (status, reason, assigned_to, updated_at) = (
        input.status,
        CASE
            WHEN input.status = input.in_review_status THEN NULL
            ELSE COALESCE(input.reason, jb.reason)
        END,
        CASE
            WHEN input.status = input.in_progress_status THEN COALESCE(input.assigned_to, input.login)
            WHEN input.status = input.in_review_status THEN NULL
            ELSE jb.assigned_to
        END,
        CURRENT_TIMESTAMP
    )
    FROM input
    WHERE jb.id = input.indicator_id
    RETURNING jb.id AS updated_id
),
last_event AS (
    SELECT ie.status, ie.reason
    FROM indicator_events ie
    CROSS JOIN input
    WHERE ie.indicator = input.indicator AND ie.indicator_id = input.indicator_id
    ORDER BY ie.id DESC
    LIMIT 1
)
INSERT INTO indicator_events (indicator, indicator_id, status, login, created_at, reason)
SELECT
    input.indicator,
    updated.updated_id,
    input.status,
    input.login,
    input.created_at,
    input.reason
FROM updated
CROSS JOIN input
WHERE NOT EXISTS (
    SELECT 1
    FROM last_event
    WHERE last_event.status = input.status
        AND COALESCE(last_event.reason, '') = COALESCE(input.reason, '')
);

-- name: ListJointBidderContracts :many
WITH joint_tenders AS (
    SELECT tp.trd_buy_id
    FROM tender_participants tp
    WHERE tp.supplier_bin = ANY(sqlc.arg('bins')::text[])
    GROUP BY tp.trd_buy_id
    HAVING COUNT(DISTINCT tp.supplier_bin) = cardinality(sqlc.arg('bins')::text[])
)
SELECT
    c.id,
    c.contract_sum,
    c.fakt_sum,
    c.root_id,
    c.parent_id,
    c.customer_bin,
    c.supplier_bin,
    COALESCE(c.crdate::text, '') AS crdate,
    COALESCE(c.last_update_date::text, '') AS last_update_date,
    c.fin_year,
    c.fakt_trade_name
FROM contracts c
WHERE c.trd_buy_id IN (SELECT trd_buy_id FROM joint_tenders)
    AND (sqlc.arg('year')::integer = 0 OR c.fin_year = sqlc.arg('year')::integer)
    AND (
        cardinality(sqlc.arg('region_ids')::integer[]) = 0
        OR c.region_id = ANY(sqlc.arg('region_ids')::integer[])
    )
ORDER BY c.crdate DESC NULLS LAST, c.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: CountJointBidderContracts :one
WITH joint_tenders AS (
    SELECT tp.trd_buy_id
    FROM tender_participants tp
    WHERE tp.supplier_bin = ANY(sqlc.arg('bins')::text[])
    GROUP BY tp.trd_buy_id
    HAVING COUNT(DISTINCT tp.supplier_bin) = cardinality(sqlc.arg('bins')::text[])
)
SELECT COUNT(*)
FROM contracts c
WHERE c.trd_buy_id IN (SELECT trd_buy_id FROM joint_tenders)
    AND (sqlc.arg('year')::integer = 0 OR c.fin_year = sqlc.arg('year')::integer)
    AND (
        cardinality(sqlc.arg('region_ids')::integer[]) = 0
        OR c.region_id = ANY(sqlc.arg('region_ids')::integer[])
    );

-- name: ProcessJointBiddersPairsByYear :one
WITH input AS (
    SELECT sqlc.arg('threshold')::numeric AS threshold
),
tender_pairs AS (
    SELECT DISTINCT
        LEAST(tp1.supplier_bin, tp2.supplier_bin) AS bin1,
        GREATEST(tp1.supplier_bin, tp2.supplier_bin) AS bin2,
        c.trd_buy_id,
        c.region_id,
        c.fin_year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
    FROM tender_participants tp1
    JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
        AND tp1.supplier_bin < tp2.supplier_bin
    JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
    WHERE c.fin_year >= 2016
),
supplier_totals AS (
    SELECT
        tp.supplier_bin,
        c.fin_year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month,
        COUNT(DISTINCT c.trd_buy_id) AS total_tenders
    FROM tender_participants tp
    JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
    WHERE c.fin_year >= 2016
    GROUP BY tp.supplier_bin, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
),
pair_stats (
    bin1,
    bin2,
    fin_year,
    month,
    region_id,
    joint_count,
    bin1_total,
    bin2_total,
    bin1_pct,
    bin2_pct
) AS (
    SELECT
        p.bin1,
        p.bin2,
        p.fin_year,
        p.month,
        MODE() WITHIN GROUP (ORDER BY p.region_id) AS region_id,
        COUNT(DISTINCT p.trd_buy_id) AS joint_count,
        st1.total_tenders AS bin1_total,
        st2.total_tenders AS bin2_total,
        ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
        ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct
    FROM tender_pairs p
    CROSS JOIN input
    JOIN supplier_totals st1 ON st1.supplier_bin = p.bin1
        AND st1.fin_year = p.fin_year
        AND st1.month = p.month
    JOIN supplier_totals st2 ON st2.supplier_bin = p.bin2
        AND st2.fin_year = p.fin_year
        AND st2.month = p.month
    GROUP BY p.bin1, p.bin2, p.fin_year, p.month, st1.total_tenders, st2.total_tenders, input.threshold
    HAVING COUNT(DISTINCT p.trd_buy_id) >= 3
        AND GREATEST(
            ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1)
        ) >= input.threshold
),
filtered_pairs AS (
    SELECT
        bin1,
        bin2,
        joint_count,
        bin1_total,
        bin2_total,
        bin1_pct,
        bin2_pct,
        GREATEST(bin1_pct, bin2_pct) AS max_pct,
        region_id,
        fin_year,
        month
    FROM pair_stats
),
hidden_updated AS (
    UPDATE partnerships.joint_bidders_2_years fc
    SET hidden = true, updated_at = CURRENT_TIMESTAMP
    WHERE NOT EXISTS (
        SELECT 1
        FROM filtered_pairs fp
        WHERE fp.bin1 = fc.participant_bin_1
            AND fp.bin2 = fc.participant_bin_2
            AND fp.fin_year = fc.year
            AND fp.month = fc.month
    ) AND hidden = false
    RETURNING id
),
inserted AS (
    INSERT INTO partnerships.joint_bidders_2_years (
        participant_bin_1, participant_bin_2, joint_tender_count,
        participant_1_total, participant_2_total, participant_1_percentage,
        participant_2_percentage, max_percentage, region_id, year, month, status, hidden
    )
    SELECT
        bin1, bin2, joint_count, bin1_total, bin2_total,
        bin1_pct, bin2_pct, max_pct, region_id, fin_year, month, 1, false
    FROM filtered_pairs
    ON CONFLICT (participant_bin_1, participant_bin_2, year, month) DO UPDATE SET
        joint_tender_count = EXCLUDED.joint_tender_count,
        participant_1_total = EXCLUDED.participant_1_total,
        participant_2_total = EXCLUDED.participant_2_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage,
        participant_2_percentage = EXCLUDED.participant_2_percentage,
        max_percentage = EXCLUDED.max_percentage,
        region_id = EXCLUDED.region_id,
        hidden = false,
        updated_at = CURRENT_TIMESTAMP
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden_updated)::int AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::int AS upserted_count;

-- name: ProcessJointBiddersPairsAllTime :one
WITH input AS (
    SELECT sqlc.arg('threshold')::numeric AS threshold
),
tender_pairs AS (
    SELECT DISTINCT
        LEAST(tp1.supplier_bin, tp2.supplier_bin) AS bin1,
        GREATEST(tp1.supplier_bin, tp2.supplier_bin) AS bin2,
        c.trd_buy_id,
        c.region_id
    FROM tender_participants tp1
    JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
        AND tp1.supplier_bin < tp2.supplier_bin
    JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
    WHERE c.fin_year >= 2016
),
supplier_totals AS (
    SELECT
        tp.supplier_bin,
        COUNT(DISTINCT c.trd_buy_id) AS total_tenders
    FROM tender_participants tp
    JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
    WHERE c.fin_year >= 2016
    GROUP BY tp.supplier_bin
),
pair_stats (
    bin1,
    bin2,
    region_id,
    joint_count,
    bin1_total,
    bin2_total,
    bin1_pct,
    bin2_pct
) AS (
    SELECT
        p.bin1,
        p.bin2,
        MODE() WITHIN GROUP (ORDER BY p.region_id) AS region_id,
        COUNT(DISTINCT p.trd_buy_id) AS joint_count,
        st1.total_tenders AS bin1_total,
        st2.total_tenders AS bin2_total,
        ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
        ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct
    FROM tender_pairs p
    CROSS JOIN input
    JOIN supplier_totals st1 ON st1.supplier_bin = p.bin1
    JOIN supplier_totals st2 ON st2.supplier_bin = p.bin2
    GROUP BY p.bin1, p.bin2, st1.total_tenders, st2.total_tenders, input.threshold
    HAVING COUNT(DISTINCT p.trd_buy_id) >= 3
        AND GREATEST(
            ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st1.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT p.trd_buy_id)::numeric / st2.total_tenders * 100), 1)
        ) >= input.threshold
),
filtered_pairs AS (
    SELECT
        bin1,
        bin2,
        joint_count,
        bin1_total,
        bin2_total,
        bin1_pct,
        bin2_pct,
        GREATEST(bin1_pct, bin2_pct) AS max_pct,
        region_id,
        0 AS fin_year,
        0 AS month
    FROM pair_stats
),
hidden_updated AS (
    UPDATE partnerships.joint_bidders_2_years fc
    SET hidden = true, updated_at = CURRENT_TIMESTAMP
    WHERE fc.year = 0 AND fc.month = 0 AND NOT EXISTS (
        SELECT 1
        FROM filtered_pairs fp
        WHERE fp.bin1 = fc.participant_bin_1
            AND fp.bin2 = fc.participant_bin_2
    ) AND hidden = false
    RETURNING id
),
inserted AS (
    INSERT INTO partnerships.joint_bidders_2_years (
        participant_bin_1, participant_bin_2, joint_tender_count,
        participant_1_total, participant_2_total, participant_1_percentage,
        participant_2_percentage, max_percentage, region_id, year, month, status, hidden
    )
    SELECT
        bin1, bin2, joint_count, bin1_total, bin2_total,
        bin1_pct, bin2_pct, max_pct, region_id, fin_year, month, 1, false
    FROM filtered_pairs
    ON CONFLICT (participant_bin_1, participant_bin_2, year, month) DO UPDATE SET
        joint_tender_count = EXCLUDED.joint_tender_count,
        participant_1_total = EXCLUDED.participant_1_total,
        participant_2_total = EXCLUDED.participant_2_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage,
        participant_2_percentage = EXCLUDED.participant_2_percentage,
        max_percentage = EXCLUDED.max_percentage,
        region_id = EXCLUDED.region_id,
        hidden = false,
        updated_at = CURRENT_TIMESTAMP
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden_updated)::int AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::int AS upserted_count;

-- name: InsertJointBiddersTriplesByYear :exec
INSERT INTO partnerships.joint_bidders_3_years (
    participant_bin_1, participant_bin_2, participant_bin_3,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage,
    max_percentage, region_id, year, month, status, hidden
)
SELECT
    tp1.supplier_bin,
    tp2.supplier_bin,
    tp3.supplier_bin,
    COUNT(DISTINCT tp1.trd_buy_id),
    0, 0, 0,
    0, 0, 0,
    0,
    MODE() WITHIN GROUP (ORDER BY c.region_id),
    c.fin_year,
    COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0),
    1,
    false
FROM tender_participants tp1
JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
    AND tp1.supplier_bin < tp2.supplier_bin
JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
    AND tp2.supplier_bin < tp3.supplier_bin
JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
WHERE c.fin_year >= 2016
GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin,
    c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
DO UPDATE SET
    joint_tender_count = EXCLUDED.joint_tender_count,
    region_id = EXCLUDED.region_id,
    updated_at = CURRENT_TIMESTAMP;

-- name: UpdateJointBiddersTriplesTotalsByYear :exec
UPDATE partnerships.joint_bidders_3_years fc
SET
    participant_1_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year = fc.year
            AND COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) = fc.month
            AND tp.supplier_bin = fc.participant_bin_1
    ),
    participant_2_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year = fc.year
            AND COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) = fc.month
            AND tp.supplier_bin = fc.participant_bin_2
    ),
    participant_3_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year = fc.year
            AND COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) = fc.month
            AND tp.supplier_bin = fc.participant_bin_3
    ),
    updated_at = CURRENT_TIMESTAMP
WHERE fc.year > 0;

-- name: UpdateJointBiddersTriplesPercentagesByYear :exec
UPDATE partnerships.joint_bidders_3_years
SET
    participant_1_percentage = CASE WHEN participant_1_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_1_total * 100), 1) ELSE 0 END,
    participant_2_percentage = CASE WHEN participant_2_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_2_total * 100), 1) ELSE 0 END,
    participant_3_percentage = CASE WHEN participant_3_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_3_total * 100), 1) ELSE 0 END,
    updated_at = CURRENT_TIMESTAMP
WHERE year > 0;

-- name: UpdateJointBiddersTriplesMaxPercentageByYear :exec
UPDATE partnerships.joint_bidders_3_years
SET max_percentage = GREATEST(
    participant_1_percentage, participant_2_percentage, participant_3_percentage
),
updated_at = CURRENT_TIMESTAMP
WHERE year > 0;

-- name: UpdateJointBiddersTriplesHiddenByYear :exec
UPDATE partnerships.joint_bidders_3_years
SET hidden = (joint_tender_count < 3 OR max_percentage < sqlc.arg('threshold')),
    updated_at = CURRENT_TIMESTAMP
WHERE year > 0;

-- name: InsertJointBiddersTriplesAllTime :exec
INSERT INTO partnerships.joint_bidders_3_years (
    participant_bin_1, participant_bin_2, participant_bin_3,
    joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
    participant_1_percentage, participant_2_percentage, participant_3_percentage,
    max_percentage, region_id, year, month, status, hidden
)
SELECT
    tp1.supplier_bin,
    tp2.supplier_bin,
    tp3.supplier_bin,
    COUNT(DISTINCT tp1.trd_buy_id),
    0, 0, 0,
    0, 0, 0,
    0,
    MODE() WITHIN GROUP (ORDER BY c.region_id),
    0,
    0,
    1,
    false
FROM tender_participants tp1
JOIN tender_participants tp2 ON tp1.trd_buy_id = tp2.trd_buy_id
    AND tp1.supplier_bin < tp2.supplier_bin
JOIN tender_participants tp3 ON tp1.trd_buy_id = tp3.trd_buy_id
    AND tp2.supplier_bin < tp3.supplier_bin
JOIN contracts c ON c.trd_buy_id = tp1.trd_buy_id
WHERE c.fin_year >= 2016
GROUP BY tp1.supplier_bin, tp2.supplier_bin, tp3.supplier_bin
HAVING COUNT(DISTINCT tp1.trd_buy_id) >= 3
ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
DO UPDATE SET
    joint_tender_count = EXCLUDED.joint_tender_count,
    region_id = EXCLUDED.region_id,
    updated_at = CURRENT_TIMESTAMP;

-- name: UpdateJointBiddersTriplesTotalsAllTime :exec
UPDATE partnerships.joint_bidders_3_years fc
SET
    participant_1_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year >= 2016 AND tp.supplier_bin = fc.participant_bin_1
    ),
    participant_2_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year >= 2016 AND tp.supplier_bin = fc.participant_bin_2
    ),
    participant_3_total = (
        SELECT COALESCE(COUNT(DISTINCT c.trd_buy_id), 0)
        FROM tender_participants tp
        JOIN contracts c ON c.trd_buy_id = tp.trd_buy_id
        WHERE c.fin_year >= 2016 AND tp.supplier_bin = fc.participant_bin_3
    ),
    updated_at = CURRENT_TIMESTAMP
WHERE fc.year = 0;

-- name: UpdateJointBiddersTriplesPercentagesAllTime :exec
UPDATE partnerships.joint_bidders_3_years
SET
    participant_1_percentage = CASE WHEN participant_1_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_1_total * 100), 1) ELSE 0 END,
    participant_2_percentage = CASE WHEN participant_2_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_2_total * 100), 1) ELSE 0 END,
    participant_3_percentage = CASE WHEN participant_3_total > 0
        THEN ROUND((joint_tender_count::numeric / participant_3_total * 100), 1) ELSE 0 END,
    updated_at = CURRENT_TIMESTAMP
WHERE year = 0;

-- name: UpdateJointBiddersTriplesMaxPercentageAllTime :exec
UPDATE partnerships.joint_bidders_3_years
SET max_percentage = GREATEST(
    participant_1_percentage, participant_2_percentage, participant_3_percentage
),
updated_at = CURRENT_TIMESTAMP
WHERE year = 0;

-- name: UpdateJointBiddersTriplesHiddenAllTime :exec
UPDATE partnerships.joint_bidders_3_years
SET hidden = (joint_tender_count < 3 OR max_percentage < sqlc.arg('threshold')),
    updated_at = CURRENT_TIMESTAMP
WHERE year = 0;

-- name: ProcessJointBiddersTriplesForYear :one
WITH input AS (
    SELECT
        sqlc.arg('threshold')::numeric AS threshold,
        sqlc.arg('year')::int AS target_year,
        50::int AS max_participants_per_tender
),
contract_tenders AS (
    SELECT
        c.trd_buy_id,
        MODE() WITHIN GROUP (ORDER BY c.region_id) AS region_id,
        c.fin_year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
    FROM contracts c
    CROSS JOIN input
    WHERE c.fin_year = input.target_year
        AND c.trd_buy_id > 0
    GROUP BY c.trd_buy_id, c.fin_year, COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0)
),
tender_suppliers AS (
    SELECT DISTINCT
        tp.trd_buy_id,
        tp.supplier_bin,
        ct.region_id,
        ct.fin_year,
        ct.month
    FROM tender_participants tp
    INNER JOIN contract_tenders ct ON ct.trd_buy_id = tp.trd_buy_id
    WHERE tp.supplier_bin <> ''
),
bounded_tenders AS (
    SELECT ts.trd_buy_id, ts.fin_year, ts.month
    FROM tender_suppliers ts
    CROSS JOIN input
    GROUP BY ts.trd_buy_id, ts.fin_year, ts.month, input.max_participants_per_tender
    HAVING COUNT(*) BETWEEN 3 AND input.max_participants_per_tender
),
tender_triples AS (
    SELECT
        ts1.supplier_bin AS bin1,
        ts2.supplier_bin AS bin2,
        ts3.supplier_bin AS bin3,
        ts1.trd_buy_id,
        ts1.region_id,
        ts1.fin_year,
        ts1.month
    FROM tender_suppliers ts1
    INNER JOIN bounded_tenders bt
        ON bt.trd_buy_id = ts1.trd_buy_id
        AND bt.fin_year = ts1.fin_year
        AND bt.month = ts1.month
    INNER JOIN tender_suppliers ts2
        ON ts2.trd_buy_id = ts1.trd_buy_id
        AND ts2.fin_year = ts1.fin_year
        AND ts2.month = ts1.month
        AND ts1.supplier_bin < ts2.supplier_bin
    INNER JOIN tender_suppliers ts3
        ON ts3.trd_buy_id = ts1.trd_buy_id
        AND ts3.fin_year = ts1.fin_year
        AND ts3.month = ts1.month
        AND ts2.supplier_bin < ts3.supplier_bin
),
supplier_totals AS (
    SELECT
        ts.supplier_bin,
        ts.fin_year,
        ts.month,
        COUNT(DISTINCT ts.trd_buy_id) AS total_tenders
    FROM tender_suppliers ts
    GROUP BY ts.supplier_bin, ts.fin_year, ts.month
),
triple_stats AS (
    SELECT
        tt.bin1,
        tt.bin2,
        tt.bin3,
        tt.fin_year,
        tt.month,
        MODE() WITHIN GROUP (ORDER BY tt.region_id) AS region_id,
        COUNT(DISTINCT tt.trd_buy_id) AS joint_count,
        st1.total_tenders AS bin1_total,
        st2.total_tenders AS bin2_total,
        st3.total_tenders AS bin3_total,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct
    FROM tender_triples tt
    CROSS JOIN input
    INNER JOIN supplier_totals st1
        ON st1.supplier_bin = tt.bin1
        AND st1.fin_year = tt.fin_year
        AND st1.month = tt.month
    INNER JOIN supplier_totals st2
        ON st2.supplier_bin = tt.bin2
        AND st2.fin_year = tt.fin_year
        AND st2.month = tt.month
    INNER JOIN supplier_totals st3
        ON st3.supplier_bin = tt.bin3
        AND st3.fin_year = tt.fin_year
        AND st3.month = tt.month
    GROUP BY
        tt.bin1, tt.bin2, tt.bin3, tt.fin_year, tt.month,
        st1.total_tenders, st2.total_tenders, st3.total_tenders, input.threshold
    HAVING COUNT(DISTINCT tt.trd_buy_id) >= 3
        AND GREATEST(
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st1.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st2.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st3.total_tenders * 100), 1)
        ) >= input.threshold
),
filtered_triples AS (
    SELECT
        bin1,
        bin2,
        bin3,
        fin_year,
        month,
        region_id,
        joint_count,
        bin1_total,
        bin2_total,
        bin3_total,
        bin1_pct,
        bin2_pct,
        bin3_pct,
        GREATEST(bin1_pct, bin2_pct, bin3_pct) AS max_pct
    FROM triple_stats
),
hidden_updated AS (
    UPDATE partnerships.joint_bidders_3_years jb
    SET hidden = true, updated_at = CURRENT_TIMESTAMP
    FROM input
    WHERE jb.year = input.target_year
        AND NOT EXISTS (
            SELECT 1
            FROM filtered_triples ft
            WHERE ft.bin1 = jb.participant_bin_1
                AND ft.bin2 = jb.participant_bin_2
                AND ft.bin3 = jb.participant_bin_3
                AND ft.fin_year = jb.year
                AND ft.month = jb.month
        )
        AND jb.hidden = false
    RETURNING jb.id
),
inserted AS (
    INSERT INTO partnerships.joint_bidders_3_years (
        participant_bin_1, participant_bin_2, participant_bin_3,
        joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
        participant_1_percentage, participant_2_percentage, participant_3_percentage,
        max_percentage, region_id, year, month, status, hidden
    )
    SELECT
        bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
        bin1_pct, bin2_pct, bin3_pct, max_pct, region_id, fin_year, month, 1, false
    FROM filtered_triples
    ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
    DO UPDATE SET
        joint_tender_count = EXCLUDED.joint_tender_count,
        participant_1_total = EXCLUDED.participant_1_total,
        participant_2_total = EXCLUDED.participant_2_total,
        participant_3_total = EXCLUDED.participant_3_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage,
        participant_2_percentage = EXCLUDED.participant_2_percentage,
        participant_3_percentage = EXCLUDED.participant_3_percentage,
        max_percentage = EXCLUDED.max_percentage,
        region_id = EXCLUDED.region_id,
        hidden = false,
        updated_at = CURRENT_TIMESTAMP
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden_updated)::int AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::int AS upserted_count;

-- name: ProcessJointBiddersTriplesAllTime :one
WITH input AS (
    SELECT
        sqlc.arg('threshold')::numeric AS threshold,
        50::int AS max_participants_per_tender
),
contract_tenders AS (
    SELECT
        c.trd_buy_id,
        MODE() WITHIN GROUP (ORDER BY c.region_id) AS region_id
    FROM contracts c
    WHERE c.fin_year >= 2016
        AND c.trd_buy_id > 0
    GROUP BY c.trd_buy_id
),
tender_suppliers AS (
    SELECT DISTINCT
        tp.trd_buy_id,
        tp.supplier_bin,
        ct.region_id
    FROM tender_participants tp
    INNER JOIN contract_tenders ct ON ct.trd_buy_id = tp.trd_buy_id
    WHERE tp.supplier_bin <> ''
),
bounded_tenders AS (
    SELECT ts.trd_buy_id
    FROM tender_suppliers ts
    CROSS JOIN input
    GROUP BY ts.trd_buy_id, input.max_participants_per_tender
    HAVING COUNT(*) BETWEEN 3 AND input.max_participants_per_tender
),
tender_triples AS (
    SELECT
        ts1.supplier_bin AS bin1,
        ts2.supplier_bin AS bin2,
        ts3.supplier_bin AS bin3,
        ts1.trd_buy_id,
        ts1.region_id
    FROM tender_suppliers ts1
    INNER JOIN bounded_tenders bt ON bt.trd_buy_id = ts1.trd_buy_id
    INNER JOIN tender_suppliers ts2
        ON ts2.trd_buy_id = ts1.trd_buy_id
        AND ts1.supplier_bin < ts2.supplier_bin
    INNER JOIN tender_suppliers ts3
        ON ts3.trd_buy_id = ts1.trd_buy_id
        AND ts2.supplier_bin < ts3.supplier_bin
),
supplier_totals AS (
    SELECT
        ts.supplier_bin,
        COUNT(DISTINCT ts.trd_buy_id) AS total_tenders
    FROM tender_suppliers ts
    GROUP BY ts.supplier_bin
),
triple_stats AS (
    SELECT
        tt.bin1,
        tt.bin2,
        tt.bin3,
        MODE() WITHIN GROUP (ORDER BY tt.region_id) AS region_id,
        COUNT(DISTINCT tt.trd_buy_id) AS joint_count,
        st1.total_tenders AS bin1_total,
        st2.total_tenders AS bin2_total,
        st3.total_tenders AS bin3_total,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st1.total_tenders * 100), 1) AS bin1_pct,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st2.total_tenders * 100), 1) AS bin2_pct,
        ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st3.total_tenders * 100), 1) AS bin3_pct
    FROM tender_triples tt
    CROSS JOIN input
    INNER JOIN supplier_totals st1 ON st1.supplier_bin = tt.bin1
    INNER JOIN supplier_totals st2 ON st2.supplier_bin = tt.bin2
    INNER JOIN supplier_totals st3 ON st3.supplier_bin = tt.bin3
    GROUP BY
        tt.bin1, tt.bin2, tt.bin3,
        st1.total_tenders, st2.total_tenders, st3.total_tenders, input.threshold
    HAVING COUNT(DISTINCT tt.trd_buy_id) >= 3
        AND GREATEST(
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st1.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st2.total_tenders * 100), 1),
            ROUND((COUNT(DISTINCT tt.trd_buy_id)::numeric / st3.total_tenders * 100), 1)
        ) >= input.threshold
),
filtered_triples AS (
    SELECT
        bin1,
        bin2,
        bin3,
        region_id,
        joint_count,
        bin1_total,
        bin2_total,
        bin3_total,
        bin1_pct,
        bin2_pct,
        bin3_pct,
        GREATEST(bin1_pct, bin2_pct, bin3_pct) AS max_pct
    FROM triple_stats
),
hidden_updated AS (
    UPDATE partnerships.joint_bidders_3_years jb
    SET hidden = true, updated_at = CURRENT_TIMESTAMP
    WHERE jb.year = 0
        AND jb.month = 0
        AND NOT EXISTS (
            SELECT 1
            FROM filtered_triples ft
            WHERE ft.bin1 = jb.participant_bin_1
                AND ft.bin2 = jb.participant_bin_2
                AND ft.bin3 = jb.participant_bin_3
        )
        AND jb.hidden = false
    RETURNING jb.id
),
inserted AS (
    INSERT INTO partnerships.joint_bidders_3_years (
        participant_bin_1, participant_bin_2, participant_bin_3,
        joint_tender_count, participant_1_total, participant_2_total, participant_3_total,
        participant_1_percentage, participant_2_percentage, participant_3_percentage,
        max_percentage, region_id, year, month, status, hidden
    )
    SELECT
        bin1, bin2, bin3, joint_count, bin1_total, bin2_total, bin3_total,
        bin1_pct, bin2_pct, bin3_pct, max_pct, region_id, 0, 0, 1, false
    FROM filtered_triples
    ON CONFLICT (participant_bin_1, participant_bin_2, participant_bin_3, year, month)
    DO UPDATE SET
        joint_tender_count = EXCLUDED.joint_tender_count,
        participant_1_total = EXCLUDED.participant_1_total,
        participant_2_total = EXCLUDED.participant_2_total,
        participant_3_total = EXCLUDED.participant_3_total,
        participant_1_percentage = EXCLUDED.participant_1_percentage,
        participant_2_percentage = EXCLUDED.participant_2_percentage,
        participant_3_percentage = EXCLUDED.participant_3_percentage,
        max_percentage = EXCLUDED.max_percentage,
        region_id = EXCLUDED.region_id,
        hidden = false,
        updated_at = CURRENT_TIMESTAMP
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden_updated)::int AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::int AS upserted_count;
