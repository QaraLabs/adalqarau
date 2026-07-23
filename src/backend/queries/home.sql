-- name: ListIndicatorStatusCounts :many
SELECT
    summary.indicator,
    summary.pending,
    summary.in_progress,
    summary.resolved,
    summary.rejected
FROM (
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator,
        COUNT(*) FILTER (WHERE csi.status = sqlc.arg(status_pending)) AS pending,
        COUNT(*) FILTER (WHERE csi.status = sqlc.arg(status_in_progress)) AS in_progress,
        COUNT(*) FILTER (WHERE csi.status = sqlc.arg(status_resolved)) AS resolved,
        COUNT(*) FILTER (WHERE csi.status = sqlc.arg(status_rejected)) AS rejected
    FROM indicators.contract_sum_increase csi
    WHERE csi.hidden = false AND csi.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR csi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[2])::text,
        COUNT(*) FILTER (WHERE sd.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE sd.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE sd.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE sd.status = sqlc.arg(status_rejected))
    FROM indicators.super_dumping sd
    WHERE sd.hidden = false AND sd.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR sd.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[3])::text,
        COUNT(*) FILTER (WHERE md.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE md.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE md.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE md.status = sqlc.arg(status_rejected))
    FROM indicators.minimal_dumping md
    WHERE md.hidden = false AND md.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR md.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[4])::text,
        COUNT(*) FILTER (WHERE ap.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE ap.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE ap.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE ap.status = sqlc.arg(status_rejected))
    FROM indicators.accelerated_payments ap
    WHERE ap.hidden = false AND ap.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR ap.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[5])::text,
        COUNT(*) FILTER (WHERE anp.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE anp.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE anp.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE anp.status = sqlc.arg(status_rejected))
    FROM indicators.anomalous_prices anp
    WHERE anp.hidden = false AND anp.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR anp.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[6])::text,
        COUNT(*) FILTER (WHERE cf.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE cf.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE cf.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE cf.status = sqlc.arg(status_rejected))
    FROM indicators.contract_fragmentation cf
    WHERE cf.hidden = false AND cf.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR cf.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[7])::text,
        COUNT(*) FILTER (WHERE pi.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE pi.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE pi.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE pi.status = sqlc.arg(status_rejected))
    FROM partnerships.partnership_intensity_years pi
    WHERE pi.hidden = false AND pi.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[8])::text,
        COUNT(*) FILTER (WHERE jb2.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE jb2.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE jb2.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE jb2.status = sqlc.arg(status_rejected))
    FROM partnerships.joint_bidders_2_active jb2
    WHERE jb2.hidden = false AND jb2.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[9])::text,
        COUNT(*) FILTER (WHERE syes.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE syes.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE syes.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE syes.status = sqlc.arg(status_rejected))
    FROM indicators.seasonal_year_end_spike syes
    WHERE syes.hidden = false AND syes.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR syes.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[10])::text,
        COUNT(*) FILTER (WHERE dpc.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE dpc.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE dpc.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE dpc.status = sqlc.arg(status_rejected))
    FROM indicators.duplicate_plan_costs dpc
    WHERE dpc.hidden = false AND dpc.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR dpc.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT
        ((sqlc.arg(indicator_ids)::text[])[11])::text,
        COUNT(*) FILTER (WHERE uqa.status = sqlc.arg(status_pending)),
        COUNT(*) FILTER (WHERE uqa.status = sqlc.arg(status_in_progress)),
        COUNT(*) FILTER (WHERE uqa.status = sqlc.arg(status_resolved)),
        COUNT(*) FILTER (WHERE uqa.status = sqlc.arg(status_rejected))
    FROM indicators.unit_quantity_anomalies uqa
    WHERE uqa.hidden = false AND uqa.year = sqlc.arg(year)
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR uqa.region_id = ANY(sqlc.arg(region_ids)::int[]))
) summary;

-- name: ListHomeIndicatorAnalyticsUpdatedAt :many
SELECT indicator, MAX(updated_at)::timestamptz AS updated_at
FROM analytics_indicators_by_year
WHERE indicator = ANY(sqlc.arg(indicators)::text[])
GROUP BY indicator;

-- name: ListHomeMyTasks :many
SELECT indicator, entity_id, description, main_value, assigned_at, region_id,
    COUNT(*) OVER ()::bigint AS total_count
FROM (
    SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, id::bigint AS entity_id,
        supplier_bin::text AS description, COALESCE(contract_sum_diff_percent, 0)::float8 AS main_value,
        COALESCE(calculated_at, NOW()) AS assigned_at, region_id::integer AS region_id
    FROM indicators.contract_sum_increase csi
    WHERE csi.hidden = false AND csi.status = sqlc.arg(status) AND csi.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[1]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR csi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, id::bigint, supplier_bin::text, dumping_percentage::float8,
        COALESCE(last_contract_date, NOW()), region_id::integer
    FROM indicators.super_dumping sd
    WHERE sd.hidden = false AND sd.status = sqlc.arg(status) AND sd.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[2]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR sd.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, id::bigint, supplier_bin::text, dumping_percentage::float8,
        COALESCE(last_contract_date, created_at, NOW()), region_id::integer
    FROM indicators.minimal_dumping md
    WHERE md.hidden = false AND md.status = sqlc.arg(status) AND md.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[3]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR md.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, id::bigint, supplier_bin::text, pay_sum::float8,
        COALESCE(pay_date, crdate, NOW()), region_id::integer
    FROM indicators.accelerated_payments ap
    WHERE ap.hidden = false AND ap.status = sqlc.arg(status) AND ap.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[4]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR ap.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, id::bigint, ref_enstru_code::text, COALESCE(enstru_deviation_pct, 0)::float8,
        NOW(), region_id::integer
    FROM indicators.anomalous_prices anp
    WHERE anp.hidden = false AND anp.status = sqlc.arg(status) AND anp.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[5]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR anp.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, id::bigint, ref_enstru_code::text, total_sum::float8,
        COALESCE(assigned_at, NOW()), region_id::integer
    FROM indicators.contract_fragmentation cf
    WHERE cf.hidden = false AND cf.status = sqlc.arg(status) AND cf.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[6]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR cf.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, id::bigint, supplier_bin::text, COALESCE(count, 0)::float8,
        COALESCE(updated_at, created_at, NOW()), region_id::integer
    FROM partnerships.partnership_intensity_years pi
    WHERE pi.hidden = false AND pi.status = sqlc.arg(status) AND pi.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[7]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, id::bigint, participant_bin_1::text, max_percentage::float8,
        COALESCE(updated_at, created_at, NOW()), region_id::integer
    FROM partnerships.joint_bidders_2_active jb2
    WHERE jb2.hidden = false AND jb2.status = sqlc.arg(status) AND jb2.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[8]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, id::bigint, supplier_bin::text,
        total_sum::float8, calculated_at, region_id::integer
    FROM indicators.seasonal_year_end_spike syes
    WHERE syes.hidden = false AND syes.status = sqlc.arg(status) AND syes.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[9]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR syes.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[10])::text, id::bigint, ref_enstru_code::text,
        duplicate_sum::float8, calculated_at, region_id::integer
    FROM indicators.duplicate_plan_costs dpc
    WHERE dpc.hidden = false AND dpc.status = sqlc.arg(status) AND dpc.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[10]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR dpc.region_id = ANY(sqlc.arg(region_ids)::int[]))
    UNION ALL
    SELECT ((sqlc.arg(indicator_ids)::text[])[11])::text, id::bigint, ref_enstru_code::text,
        unit_price::float8, calculated_at, region_id::integer
    FROM indicators.unit_quantity_anomalies uqa
    WHERE uqa.hidden = false AND uqa.status = sqlc.arg(status) AND uqa.assigned_to = sqlc.arg(username)
        AND ((sqlc.arg(indicator_ids)::text[])[11]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR uqa.region_id = ANY(sqlc.arg(region_ids)::int[]))
) tasks
ORDER BY assigned_at DESC
LIMIT sqlc.arg(limit_count);

-- name: ListHomeActivity :many
WITH candidate_events AS (
    SELECT ie.id, ie.created_at, ie.status, ie.indicator, ie.indicator_id, ie.reason, ie.login,
        ie.joint_bidder_arity
    FROM indicator_events ie
    WHERE ie.indicator = ANY(sqlc.arg(indicator_ids)::int[])
        AND (sqlc.narg(username)::text IS NULL OR ie.login = sqlc.narg(username))
        AND (
            cardinality(sqlc.arg(statuses)::int[]) = 0
            OR ie.status = ANY(sqlc.arg(statuses)::int[])
        )
),
event_region_candidates AS (
    SELECT ce.id AS event_id, csi.region_id::integer AS region_id, csi.hidden
    FROM candidate_events ce
    JOIN indicators.contract_sum_increase csi
        ON ce.indicator = 1 AND csi.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, pi.region_id::integer, pi.hidden
    FROM candidate_events ce
    JOIN partnerships.partnership_intensity_years pi
        ON ce.indicator = 2 AND pi.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, ap.region_id::integer, ap.hidden
    FROM candidate_events ce
    JOIN indicators.accelerated_payments ap
        ON ce.indicator = 3 AND ap.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, sd.region_id::integer, sd.hidden
    FROM candidate_events ce
    JOIN indicators.super_dumping sd
        ON ce.indicator = 5 AND sd.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, md.region_id::integer, md.hidden
    FROM candidate_events ce
    JOIN indicators.minimal_dumping md
        ON ce.indicator = 6 AND md.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, identity.last_region_id::integer, workflow.hidden
    FROM candidate_events ce
    JOIN partnerships.joint_bidders_2_identity identity
        ON ce.indicator = 7 AND ce.joint_bidder_arity = 2 AND identity.id = ce.indicator_id
    JOIN partnerships.joint_bidders_2_workflow workflow ON workflow.id = identity.id
    UNION ALL
    SELECT ce.id, identity.last_region_id::integer, workflow.hidden
    FROM candidate_events ce
    JOIN partnerships.joint_bidders_3_identity identity
        ON ce.indicator = 7 AND ce.joint_bidder_arity = 3 AND identity.id = ce.indicator_id
    JOIN partnerships.joint_bidders_3_workflow workflow ON workflow.id = identity.id
    UNION ALL
    SELECT ce.id, anp.region_id::integer, anp.hidden
    FROM candidate_events ce
    JOIN indicators.anomalous_prices anp
        ON ce.indicator = 8 AND anp.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, cf.region_id::integer, cf.hidden
    FROM candidate_events ce
    JOIN indicators.contract_fragmentation cf
        ON ce.indicator = 9 AND cf.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, syes.region_id::integer, syes.hidden
    FROM candidate_events ce
    JOIN indicators.seasonal_year_end_spike syes
        ON ce.indicator = 11 AND syes.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, dpc.region_id::integer, dpc.hidden
    FROM candidate_events ce
    JOIN indicators.duplicate_plan_costs dpc
        ON ce.indicator = 12 AND dpc.id = ce.indicator_id
    UNION ALL
    SELECT ce.id, uqa.region_id::integer, uqa.hidden
    FROM candidate_events ce
    JOIN indicators.unit_quantity_anomalies uqa
        ON ce.indicator = 13 AND uqa.id = ce.indicator_id
),
event_regions AS (
    SELECT
        event_id,
        MAX(region_id)::integer AS region_id,
        BOOL_OR(hidden) AS hidden,
        COUNT(*)::integer AS candidate_count
    FROM event_region_candidates
    GROUP BY event_id
)
SELECT
    ce.id,
    ce.created_at,
    ce.status,
    ce.indicator,
    ce.indicator_id,
    ce.reason,
    ce.login,
    er.region_id
FROM candidate_events ce
JOIN event_regions er ON er.event_id = ce.id
WHERE er.candidate_count = 1
    AND er.hidden = false
    AND (
        cardinality(sqlc.arg(region_ids)::int[]) = 0
        OR er.region_id = ANY(sqlc.arg(region_ids)::int[])
    )
ORDER BY ce.created_at DESC
LIMIT sqlc.arg(limit_count);

-- name: ListHomeAllTasks :many
SELECT indicator, entity_id, description, main_value, assigned_at, region_id
FROM (
    (SELECT 1 AS table_order, ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, id::bigint AS entity_id,
        supplier_bin::text AS description, COALESCE(contract_sum_diff_percent, 0)::float8 AS main_value,
        COALESCE(calculated_at, NOW()) AS assigned_at, region_id::integer AS region_id
    FROM indicators.contract_sum_increase csi
    WHERE csi.hidden = false AND csi.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[1]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR csi.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR csi.assigned_to = sqlc.narg(assigned_to))
    ORDER BY assigned_at DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 2, ((sqlc.arg(indicator_ids)::text[])[2])::text, id::bigint, supplier_bin::text, dumping_percentage::float8,
        COALESCE(last_contract_date, NOW()), region_id::integer
    FROM indicators.super_dumping sd
    WHERE sd.hidden = false AND sd.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[2]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR sd.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR sd.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(last_contract_date, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 3, ((sqlc.arg(indicator_ids)::text[])[3])::text, id::bigint, supplier_bin::text, dumping_percentage::float8,
        COALESCE(last_contract_date, created_at, NOW()), region_id::integer
    FROM indicators.minimal_dumping md
    WHERE md.hidden = false AND md.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[3]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR md.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR md.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(last_contract_date, created_at, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 4, ((sqlc.arg(indicator_ids)::text[])[4])::text, id::bigint, supplier_bin::text, pay_sum::float8,
        COALESCE(pay_date, crdate, NOW()), region_id::integer
    FROM indicators.accelerated_payments ap
    WHERE ap.hidden = false AND ap.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[4]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR ap.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR ap.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(pay_date, crdate, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 5, ((sqlc.arg(indicator_ids)::text[])[5])::text, id::bigint, ref_enstru_code::text, COALESCE(enstru_deviation_pct, 0)::float8,
        NOW(), region_id::integer
    FROM indicators.anomalous_prices anp
    WHERE anp.hidden = false AND anp.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[5]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR anp.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR anp.assigned_to = sqlc.narg(assigned_to))
    ORDER BY NOW() DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 6, ((sqlc.arg(indicator_ids)::text[])[6])::text, id::bigint, ref_enstru_code::text, total_sum::float8,
        COALESCE(assigned_at, NOW()), region_id::integer
    FROM indicators.contract_fragmentation cf
    WHERE cf.hidden = false AND cf.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[6]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR cf.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR cf.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(assigned_at, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 7, ((sqlc.arg(indicator_ids)::text[])[7])::text, id::bigint, supplier_bin::text, COALESCE(count, 0)::float8,
        COALESCE(updated_at, created_at, NOW()), region_id::integer
    FROM partnerships.partnership_intensity_years pi
    WHERE pi.hidden = false AND pi.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[7]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR pi.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(updated_at, created_at, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 8, ((sqlc.arg(indicator_ids)::text[])[8])::text, id::bigint, participant_bin_1::text, max_percentage::float8,
        COALESCE(updated_at, created_at, NOW()), region_id::integer
    FROM partnerships.joint_bidders_2_active jb2
    WHERE jb2.hidden = false AND jb2.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[8]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR jb2.assigned_to = sqlc.narg(assigned_to))
    ORDER BY COALESCE(updated_at, created_at, NOW()) DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 9, ((sqlc.arg(indicator_ids)::text[])[9])::text, id::bigint, supplier_bin::text,
        total_sum::float8, calculated_at, region_id::integer
    FROM indicators.seasonal_year_end_spike syes
    WHERE syes.hidden = false AND syes.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[9]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR syes.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR syes.assigned_to = sqlc.narg(assigned_to))
    ORDER BY calculated_at DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 10, ((sqlc.arg(indicator_ids)::text[])[10])::text, id::bigint, ref_enstru_code::text,
        duplicate_sum::float8, calculated_at, region_id::integer
    FROM indicators.duplicate_plan_costs dpc
    WHERE dpc.hidden = false AND dpc.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[10]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR dpc.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR dpc.assigned_to = sqlc.narg(assigned_to))
    ORDER BY calculated_at DESC LIMIT sqlc.arg(limit_count))
    UNION ALL
    (SELECT 11, ((sqlc.arg(indicator_ids)::text[])[11])::text, id::bigint, ref_enstru_code::text,
        unit_price::float8, calculated_at, region_id::integer
    FROM indicators.unit_quantity_anomalies uqa
    WHERE uqa.hidden = false AND uqa.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[11]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR uqa.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR uqa.assigned_to = sqlc.narg(assigned_to))
    ORDER BY calculated_at DESC LIMIT sqlc.arg(limit_count))
) tasks
ORDER BY table_order, assigned_at DESC;

-- name: CountHomeAllTasks :one
SELECT SUM(task_count)::bigint AS task_count
FROM (
    SELECT COUNT(*) AS task_count FROM indicators.contract_sum_increase csi
    WHERE csi.hidden = false AND csi.status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[1]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR csi.region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR csi.assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.super_dumping sd
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[2]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.minimal_dumping md
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[3]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.accelerated_payments ap
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[4]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.anomalous_prices anp
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[5]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.contract_fragmentation cf
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[6]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM partnerships.partnership_intensity_years pi
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[7]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM partnerships.joint_bidders_2_active jb2
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[8]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.seasonal_year_end_spike syes
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[9]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.duplicate_plan_costs dpc
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[10]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
    UNION ALL SELECT COUNT(*) FROM indicators.unit_quantity_anomalies uqa
    WHERE hidden = false AND status = sqlc.arg(status)
        AND ((sqlc.arg(indicator_ids)::text[])[11]) = ANY(sqlc.arg(allowed_indicator_ids)::text[])
        AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR region_id = ANY(sqlc.arg(region_ids)::int[]))
        AND (sqlc.narg(assigned_to)::text IS NULL OR assigned_to = sqlc.narg(assigned_to))
) counts;

-- name: ListHomeAvailableYears :many
SELECT DISTINCT csi.year AS year
FROM indicators.contract_sum_increase csi
WHERE csi.hidden = false AND csi.year > 0
ORDER BY csi.year DESC;

-- name: ListHomeIndicatorsByYear :many
SELECT indicator, label, fin_year, pending_count
FROM analytics_indicators_by_year
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY indicator, fin_year;

-- name: ListProtectedHomeIndicatorsByYear :many
SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, syes.year AS fin_year, COUNT(*)::bigint AS pending_count FROM indicators.seasonal_year_end_spike syes WHERE syes.hidden = false AND syes.status = sqlc.arg(status_pending)::int AND ((sqlc.arg(indicator_ids)::text[])[1]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND syes.year >= sqlc.arg(from_year) AND syes.year <= sqlc.arg(to_year) GROUP BY syes.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, dpc.year, COUNT(*)::bigint FROM indicators.duplicate_plan_costs dpc WHERE dpc.hidden = false AND dpc.status = sqlc.arg(status_pending)::int AND ((sqlc.arg(indicator_ids)::text[])[2]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND dpc.year >= sqlc.arg(from_year) AND dpc.year <= sqlc.arg(to_year) GROUP BY dpc.year
UNION ALL
SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, uqa.year, COUNT(*)::bigint FROM indicators.unit_quantity_anomalies uqa WHERE uqa.hidden = false AND uqa.status = sqlc.arg(status_pending)::int AND ((sqlc.arg(indicator_ids)::text[])[3]) = ANY(sqlc.arg(allowed_indicator_ids)::text[]) AND uqa.year >= sqlc.arg(from_year) AND uqa.year <= sqlc.arg(to_year) GROUP BY uqa.year
ORDER BY indicator, fin_year;

-- name: ListHomeIndicatorsByRegion :many
SELECT region_id, region_name, indicator, label, pending_count, total_contracts,
    COALESCE(contracts_10m_count, 0)::bigint AS contracts_10m_count,
    COALESCE(direct_contracts_count, 0)::bigint AS direct_contracts_count,
    COALESCE(items_100k_count, 0)::bigint AS items_100k_count,
    COALESCE(unique_pairs_count, 0)::bigint AS unique_pairs_count
FROM analytics_indicators_by_region
WHERE fin_year = sqlc.arg(year)
ORDER BY region_id, indicator;

-- name: ListHomeRegions :many
SELECT region_id, COALESCE(values[1], '')::text AS region_name
FROM regions
WHERE region_id > 0
ORDER BY region_id;

-- name: ListPendingHomeIndicatorsForRegion :many
SELECT indicator, label, indicator_count
FROM (
    SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, COUNT(*) AS indicator_count
    FROM indicators.contract_sum_increase csi WHERE csi.status = sqlc.arg(status) AND csi.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR csi.year = sqlc.arg(year)) AND csi.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, COUNT(*) FROM indicators.super_dumping sd WHERE sd.status = sqlc.arg(status) AND sd.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR sd.year = sqlc.arg(year)) AND sd.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, COUNT(*) FROM indicators.minimal_dumping md WHERE md.status = sqlc.arg(status) AND md.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR md.year = sqlc.arg(year)) AND md.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, ((sqlc.arg(indicator_labels)::text[])[4])::text, COUNT(*) FROM indicators.accelerated_payments ap WHERE ap.status = sqlc.arg(status) AND ap.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR ap.year = sqlc.arg(year)) AND ap.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, ((sqlc.arg(indicator_labels)::text[])[5])::text, COUNT(*) FROM indicators.anomalous_prices anp WHERE anp.status = sqlc.arg(status) AND anp.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR anp.year = sqlc.arg(year)) AND anp.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, ((sqlc.arg(indicator_labels)::text[])[6])::text, COUNT(*) FROM indicators.contract_fragmentation cf WHERE cf.status = sqlc.arg(status) AND cf.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR cf.year = sqlc.arg(year)) AND cf.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, ((sqlc.arg(indicator_labels)::text[])[7])::text, COUNT(*) FROM partnerships.partnership_intensity_years pi WHERE pi.status = sqlc.arg(status) AND pi.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR pi.year = sqlc.arg(year)) AND pi.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, ((sqlc.arg(indicator_labels)::text[])[8])::text, COUNT(*) FROM partnerships.joint_bidders_2_active jb2 WHERE jb2.status = sqlc.arg(status) AND jb2.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR jb2.year = sqlc.arg(year)) AND jb2.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, ((sqlc.arg(indicator_labels)::text[])[9])::text, COUNT(*) FROM indicators.seasonal_year_end_spike syes WHERE syes.status = sqlc.arg(status) AND syes.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR syes.year = sqlc.arg(year)) AND syes.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[10])::text, ((sqlc.arg(indicator_labels)::text[])[10])::text, COUNT(*) FROM indicators.duplicate_plan_costs dpc WHERE dpc.status = sqlc.arg(status) AND dpc.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR dpc.year = sqlc.arg(year)) AND dpc.hidden = false
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[11])::text, ((sqlc.arg(indicator_labels)::text[])[11])::text, COUNT(*) FROM indicators.unit_quantity_anomalies uqa WHERE uqa.status = sqlc.arg(status) AND uqa.region_id = sqlc.arg(region_id) AND (sqlc.arg(year)::int <= 0 OR uqa.year = sqlc.arg(year)) AND uqa.hidden = false
) indicators;

-- name: GetHomeRegionContractsCountByYear :one
SELECT COALESCE(contracts_count, 0)::bigint
FROM analytics_regional_trends
WHERE region_id = sqlc.arg(region_id) AND fin_year = sqlc.arg(year);

-- name: GetHomeRegionContractsCount :one
SELECT COALESCE(total_contracts, 0)::bigint
FROM analytics_indicators_by_region
WHERE region_id = sqlc.arg(region_id)
LIMIT 1;

-- name: ListHomeMarketStats :many
SELECT fin_year, contract_count, unique_suppliers, unique_customers,
    COALESCE(contracts_10m_count, 0)::bigint AS contracts_10m_count,
    COALESCE(direct_contracts_count, 0)::bigint AS direct_contracts_count,
    COALESCE(items_100k_count, 0)::bigint AS items_100k_count,
    COALESCE(unique_pairs_count, 0)::bigint AS unique_pairs_count
FROM analytics_market_stats
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeTenderCompetition :many
SELECT fin_year, avg_participants::float8 AS avg_participants, total_tenders
FROM analytics_tender_competition
WHERE exclude_direct_procurement = sqlc.arg(exclude_direct_procurement)
    AND fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeParticipantDistribution :many
SELECT participant_count, tender_count, label, total_tenders
FROM analytics_participant_distribution
WHERE exclude_direct_procurement = sqlc.arg(exclude_direct_procurement)
ORDER BY participant_count ASC;

-- name: ListHomeHighRiskCobidderPairs :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_2_active jb2
WHERE jb2.year >= sqlc.arg(from_year) AND jb2.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb2.year ORDER BY year ASC;

-- name: ListHomeHighRiskCobidderTriples :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_3_active jb3
WHERE jb3.year >= sqlc.arg(from_year) AND jb3.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb3.year ORDER BY year ASC;

-- name: ListHomeHighRiskCobidderQuadruples :many
SELECT year, COUNT(*)::bigint AS pair_count
FROM partnerships.joint_bidders_4_years jb4
WHERE jb4.year >= sqlc.arg(from_year) AND jb4.year <= sqlc.arg(to_year)
    AND max_percentage >= sqlc.arg(threshold)
GROUP BY jb4.year ORDER BY year ASC;

-- name: ListHomePartnershipByTradeMethod :many
SELECT trade_method, trade_method_kk, fin_year, pair_count
FROM analytics_partnership_by_trade_method
WHERE fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY trade_method, fin_year;

-- name: ListHomeRegionalTrends :many
SELECT fin_year, contracts_count, contracts_10m_count, direct_contracts_count,
    items_100k_count, unique_pairs_count
FROM analytics_regional_trends
WHERE region_id = sqlc.arg(region_id)
    AND fin_year >= sqlc.arg(from_year) AND fin_year <= sqlc.arg(to_year)
ORDER BY fin_year ASC;

-- name: ListHomeRegionalIndicatorCounts :many
WITH all_indicators AS (
    SELECT ((sqlc.arg(indicator_ids)::text[])[1])::text AS indicator, ((sqlc.arg(indicator_labels)::text[])[1])::text AS label, csi.year AS year, COUNT(*) AS indicator_count
    FROM indicators.contract_sum_increase csi WHERE csi.status = sqlc.arg(status) AND csi.region_id = sqlc.arg(region_id) AND csi.year >= sqlc.arg(from_year) AND csi.year <= sqlc.arg(to_year) AND csi.hidden = false GROUP BY csi.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[2])::text, ((sqlc.arg(indicator_labels)::text[])[2])::text, sd.year, COUNT(*) FROM indicators.super_dumping sd WHERE sd.status = sqlc.arg(status) AND sd.region_id = sqlc.arg(region_id) AND sd.year >= sqlc.arg(from_year) AND sd.year <= sqlc.arg(to_year) AND sd.hidden = false GROUP BY sd.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[3])::text, ((sqlc.arg(indicator_labels)::text[])[3])::text, md.year, COUNT(*) FROM indicators.minimal_dumping md WHERE md.status = sqlc.arg(status) AND md.region_id = sqlc.arg(region_id) AND md.year >= sqlc.arg(from_year) AND md.year <= sqlc.arg(to_year) AND md.hidden = false GROUP BY md.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[4])::text, ((sqlc.arg(indicator_labels)::text[])[4])::text, ap.year, COUNT(*) FROM indicators.accelerated_payments ap WHERE ap.status = sqlc.arg(status) AND ap.region_id = sqlc.arg(region_id) AND ap.year >= sqlc.arg(from_year) AND ap.year <= sqlc.arg(to_year) AND ap.hidden = false GROUP BY ap.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[5])::text, ((sqlc.arg(indicator_labels)::text[])[5])::text, anp.year, COUNT(*) FROM indicators.anomalous_prices anp WHERE anp.status = sqlc.arg(status) AND anp.region_id = sqlc.arg(region_id) AND anp.year >= sqlc.arg(from_year) AND anp.year <= sqlc.arg(to_year) AND anp.hidden = false GROUP BY anp.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[6])::text, ((sqlc.arg(indicator_labels)::text[])[6])::text, cf.year, COUNT(*) FROM indicators.contract_fragmentation cf WHERE cf.status = sqlc.arg(status) AND cf.region_id = sqlc.arg(region_id) AND cf.year >= sqlc.arg(from_year) AND cf.year <= sqlc.arg(to_year) AND cf.hidden = false GROUP BY cf.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[9])::text, ((sqlc.arg(indicator_labels)::text[])[9])::text, syes.year, COUNT(*) FROM indicators.seasonal_year_end_spike syes WHERE syes.status = sqlc.arg(status) AND syes.region_id = sqlc.arg(region_id) AND syes.year >= sqlc.arg(from_year) AND syes.year <= sqlc.arg(to_year) AND syes.hidden = false GROUP BY syes.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[10])::text, ((sqlc.arg(indicator_labels)::text[])[10])::text, dpc.year, COUNT(*) FROM indicators.duplicate_plan_costs dpc WHERE dpc.status = sqlc.arg(status) AND dpc.region_id = sqlc.arg(region_id) AND dpc.year >= sqlc.arg(from_year) AND dpc.year <= sqlc.arg(to_year) AND dpc.hidden = false GROUP BY dpc.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[11])::text, ((sqlc.arg(indicator_labels)::text[])[11])::text, uqa.year, COUNT(*) FROM indicators.unit_quantity_anomalies uqa WHERE uqa.status = sqlc.arg(status) AND uqa.region_id = sqlc.arg(region_id) AND uqa.year >= sqlc.arg(from_year) AND uqa.year <= sqlc.arg(to_year) AND uqa.hidden = false GROUP BY uqa.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[7])::text, ((sqlc.arg(indicator_labels)::text[])[7])::text, pi.year, COUNT(*) FROM partnerships.partnership_intensity_years pi WHERE pi.status = sqlc.arg(status) AND pi.region_id = sqlc.arg(region_id) AND pi.year >= sqlc.arg(from_year) AND pi.year <= sqlc.arg(to_year) AND pi.hidden = false GROUP BY pi.year
    UNION ALL SELECT ((sqlc.arg(indicator_ids)::text[])[8])::text, ((sqlc.arg(indicator_labels)::text[])[8])::text, jb2.year, COUNT(*) FROM partnerships.joint_bidders_2_active jb2 WHERE jb2.status = sqlc.arg(status) AND jb2.region_id = sqlc.arg(region_id) AND jb2.year >= sqlc.arg(from_year) AND jb2.year <= sqlc.arg(to_year) AND jb2.hidden = false GROUP BY jb2.year
)
SELECT indicator, label, year, indicator_count FROM all_indicators ORDER BY indicator, year;

-- name: ListHomePartnershipGraphEdges :many
SELECT customer_bin AS source_bin, supplier_bin AS target_bin, COALESCE(count, 0)::bigint AS edge_count,
    COALESCE(customer_percentage, 0)::float8 AS customer_percentage,
    COALESCE(supplier_percentage, 0)::float8 AS supplier_percentage,
    region_id, COALESCE(status, 0)::int AS status, id AS indicator_id
FROM partnerships.partnership_intensity_years pi
WHERE pi.year = sqlc.arg(year) AND pi.hidden = false AND COALESCE(count, 0) >= sqlc.arg(min_edge_weight)::int
    AND (
        sqlc.arg(min_percentage_fraction)::float8 <= 0
        OR GREATEST(COALESCE(customer_percentage, 0), COALESCE(supplier_percentage, 0))::float8 >= sqlc.arg(min_percentage_fraction)::float8
    )
    AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR pi.region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (sqlc.arg(focus_bin)::text = '' OR customer_bin = sqlc.arg(focus_bin) OR supplier_bin = sqlc.arg(focus_bin))
ORDER BY count DESC
LIMIT CASE WHEN sqlc.arg(max_edges)::int > 0 THEN sqlc.arg(max_edges)::int ELSE NULL END;

-- name: ListHomeJointBiddersGraphEdges :many
SELECT participant_bin_1 AS source_bin, participant_bin_2 AS target_bin, joint_tender_count::bigint AS edge_count,
    max_percentage::float8 AS customer_percentage, max_percentage::float8 AS supplier_percentage,
    region_id, 0::int AS status, id AS indicator_id
FROM partnerships.joint_bidders_2_active jb2
WHERE jb2.year = sqlc.arg(year) AND jb2.hidden = false AND joint_tender_count >= sqlc.arg(min_edge_weight)
    AND (sqlc.arg(min_percentage)::double precision <= 0 OR max_percentage >= sqlc.arg(min_percentage))
    AND (cardinality(sqlc.arg(region_ids)::int[]) = 0 OR jb2.region_id = ANY(sqlc.arg(region_ids)::int[]))
    AND (sqlc.arg(focus_bin)::text = '' OR participant_bin_1 = sqlc.arg(focus_bin) OR participant_bin_2 = sqlc.arg(focus_bin))
ORDER BY joint_tender_count DESC
LIMIT CASE WHEN sqlc.arg(max_edges)::int > 0 THEN sqlc.arg(max_edges)::int ELSE NULL END;

-- name: ListHomeCompanyNames :many
SELECT DISTINCT ON (bin) bin, COALESCE(name_ru, '')::text AS name
FROM company
WHERE bin = ANY(sqlc.arg(bins)::text[]);
