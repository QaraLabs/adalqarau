-- name: ListSuspiciousRecalcCandidatesWithPartnership :many
WITH selected_roots AS MATERIALIZED (
    SELECT c.id
    FROM contracts c
    LEFT JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
    WHERE c.id > sqlc.arg(after_id)::bigint
        AND c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
        AND CASE WHEN sqlc.arg(use_preventive)::bool
            THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
            ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
        END
        AND (scs.contract_id IS NULL OR scs.algorithm_version < 2
            OR COALESCE(c.last_update_date, c.crdate) > scs.calculated_at
            OR scs.calculated_at < DATE_TRUNC('month', NOW())
            OR EXISTS (SELECT 1 FROM contracts child
                WHERE child.root_id = c.id AND child.id <> c.id
                    AND COALESCE(child.last_update_date, child.crdate) > scs.calculated_at)
            OR EXISTS (SELECT 1 FROM tender_participant_sync_queue sync_change
                WHERE sync_change.trd_buy_id = c.trd_buy_id
                    AND sync_change.completed_at > scs.calculated_at))
    ORDER BY c.id
    LIMIT sqlc.arg(limit_count)::int
), candidate_contracts AS (
    SELECT
        c.id,
        COALESCE(c.contract_number_sys, '') AS contract_number,
        COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
        COALESCE(c.customer_bin, '') AS customer_bin,
        COALESCE(c.supplier_bin, '') AS supplier_bin,
        c.fakt_trade_name,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.fakt_sum, 0)::double precision AS fakt_sum,
        COALESCE(c.ref_contract_status_id, 0) AS status_id,
        COALESCE(chain.last_update_date, c.last_update_date, c.crdate, NOW())::timestamptz AS last_update_date,
        c.fin_year,
        COALESCE(composition.dumping_percentage, 0)::double precision AS dumping_percentage,
        COALESCE(composition.sum_increase_percentage, 0)::double precision AS sum_increase_percentage,
        COALESCE(composition.first_increase_days, 0)::int AS first_increase_days,
        convert_to(COALESCE(roadmap.signals, '[]'::jsonb)::text, 'UTF8') AS roadmap_signals
    FROM selected_roots roots
    INNER JOIN contracts c ON c.id = roots.id
    LEFT JOIN LATERAL (
        SELECT MAX(COALESCE(child.last_update_date, child.crdate)) AS last_update_date
        FROM contracts child
        WHERE child.root_id = c.id
    ) chain ON true
    LEFT JOIN LATERAL (
        SELECT
            sd.dumping_percentage::double precision AS dumping_percentage,
            increase.contract_sum_diff_percent::double precision AS sum_increase_percentage,
            (first_increase.crdate::date - c.crdate::date)::int AS first_increase_days
        FROM indicators.super_dumping sd
        CROSS JOIN LATERAL (
            SELECT csi.contract_sum_diff_percent
            FROM indicators.contract_sum_increase csi
            WHERE csi.first_id = c.id
                AND csi.hidden = false
                AND csi.contract_sum_diff_percent >= 15
            ORDER BY csi.last_contract_date DESC, csi.last_id DESC
            LIMIT 1
        ) increase
        CROSS JOIN LATERAL (
            SELECT child.crdate
            FROM contracts child
            WHERE child.root_id = c.id
                AND child.id <> c.id
                AND child.contract_sum > c.contract_sum
                AND child.crdate >= c.crdate
            ORDER BY child.crdate, child.id
            LIMIT 1
        ) first_increase
        WHERE sd.id = c.id
            AND sd.hidden = false
            AND sd.dumping_percentage >= 20
            AND first_increase.crdate <= c.crdate + INTERVAL '120 days'
        LIMIT 1
    ) composition ON true
    LEFT JOIN LATERAL (
        SELECT indicators.contract_roadmap_signals(c.id, c.trd_buy_id, c.supplier_bin) AS signals
    ) roadmap ON true
    ORDER BY c.id
),
participants AS (
    SELECT tp.trd_buy_id, COUNT(DISTINCT tp.supplier_bin)::int AS participant_count
    FROM tender_participants tp
    INNER JOIN (
        SELECT DISTINCT trd_buy_id
        FROM candidate_contracts
        WHERE trd_buy_id <> 0
    ) cc ON cc.trd_buy_id = tp.trd_buy_id
    WHERE tp.supplier_bin <> ''
    GROUP BY tp.trd_buy_id
),
siblings AS (
    SELECT
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        GREATEST(COUNT(*) - 1, 0)::int AS siblings_count
    FROM contracts c
    INNER JOIN (
        SELECT DISTINCT customer_bin, supplier_bin, fin_year
        FROM candidate_contracts
        WHERE customer_bin <> '' AND supplier_bin <> '' AND fin_year > 0
    ) cc ON cc.customer_bin = c.customer_bin
        AND cc.supplier_bin = c.supplier_bin
        AND cc.fin_year = c.fin_year
    WHERE c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
    GROUP BY c.customer_bin, c.supplier_bin, c.fin_year
)
SELECT
    cc.id,
    cc.contract_number,
    cc.trd_buy_id,
    cc.customer_bin,
    cc.supplier_bin,
    cc.contract_sum,
    cc.fakt_sum,
    cc.status_id,
    cc.last_update_date,
    CASE WHEN sync.status = 'completed'
        AND cc.fakt_trade_name = ANY(sqlc.arg(competitive_trade_methods)::text[])
        THEN COALESCE(tp.participant_count, 0) ELSE 0 END::int AS participant_count,
    COALESCE(ps.siblings_count, -1)::int AS siblings_count,
    COALESCE(
        GREATEST(
            COALESCE(csp.customer_percentage, 0)::double precision,
            COALESCE(csp.supplier_percentage, 0)::double precision
        ),
        0
    )::double precision AS concentration,
    cc.dumping_percentage,
    cc.sum_increase_percentage,
    cc.first_increase_days,
    cc.roadmap_signals
FROM candidate_contracts cc
LEFT JOIN participants tp ON tp.trd_buy_id = cc.trd_buy_id
LEFT JOIN tender_participant_sync_queue sync ON sync.trd_buy_id = cc.trd_buy_id
LEFT JOIN siblings ps ON ps.customer_bin = cc.customer_bin
    AND ps.supplier_bin = cc.supplier_bin
    AND ps.fin_year = cc.fin_year
LEFT JOIN partnerships.partnership_intensity_years csp
    ON csp.customer_bin = cc.customer_bin
    AND csp.supplier_bin = cc.supplier_bin
    AND csp.year = cc.fin_year
ORDER BY cc.last_update_date DESC;

-- name: UpsertSuspiciousContractScoresBatch :exec
WITH input AS MATERIALIZED (
    SELECT (item ->> 'contract_id')::bigint AS contract_id,
        (item ->> 'score')::int AS score,
        item ->> 'risk_level' AS risk_level,
        item -> 'factor_breakdown' AS factor_breakdown,
        item -> 'top_reasons' AS top_reasons
    FROM jsonb_array_elements(convert_from(sqlc.arg(scores)::bytea, 'UTF8')::jsonb) AS item
), changed AS MATERIALIZED (
    SELECT input.contract_id, input.score, input.risk_level, old.score AS old_score,
        old.risk_level AS old_risk,
        old.algorithm_version AS old_version
    FROM input
    LEFT JOIN suspicious_contract_scores old ON old.contract_id = input.contract_id
), written AS (
    INSERT INTO suspicious_contract_scores (
        contract_id, score, risk_level, factor_breakdown, top_reasons, algorithm_version, calculated_at
    )
    SELECT contract_id, score, risk_level, factor_breakdown, top_reasons, 2, NOW()
    FROM input
    WHERE TRUE
    ON CONFLICT (contract_id) DO UPDATE SET
        score = EXCLUDED.score,
        risk_level = EXCLUDED.risk_level,
        factor_breakdown = EXCLUDED.factor_breakdown,
        top_reasons = EXCLUDED.top_reasons,
        algorithm_version = EXCLUDED.algorithm_version,
        calculated_at = EXCLUDED.calculated_at
    RETURNING contract_id
)
INSERT INTO suspicious_contract_score_history (
    contract_id, score, risk_level, algorithm_version, calculated_at
)
SELECT changed.contract_id, changed.score, changed.risk_level, 2, NOW()
FROM changed
INNER JOIN written ON written.contract_id = changed.contract_id
WHERE changed.old_version IS DISTINCT FROM 2
    OR changed.old_score IS DISTINCT FROM changed.score
    OR changed.old_risk IS DISTINCT FROM changed.risk_level
    OR NOT EXISTS (
        SELECT 1 FROM suspicious_contract_score_history recent
        WHERE recent.contract_id = changed.contract_id
            AND recent.algorithm_version = 2
            AND recent.calculated_at >= DATE_TRUNC('month', NOW())
    );

-- name: DeleteSuspiciousScoresOutsidePreventiveStatuses :exec
DELETE FROM suspicious_contract_scores
WHERE NOT EXISTS (
    SELECT 1 FROM contracts c
    WHERE c.id = suspicious_contract_scores.contract_id
        AND c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
        AND c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
);

-- name: DeleteSuspiciousScoresInFinalStatuses :exec
DELETE FROM suspicious_contract_scores
WHERE NOT EXISTS (
    SELECT 1 FROM contracts c
    WHERE c.id = suspicious_contract_scores.contract_id
        AND c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
        AND c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
);

-- name: UpsertSuspiciousCronInfo :exec
INSERT INTO cron_info (entity_type, last_processed_id)
VALUES (sqlc.arg(entity_type)::text, sqlc.arg(last_processed_id)::bigint)
ON CONFLICT (entity_type) DO UPDATE
SET last_processed_id = EXCLUDED.last_processed_id;

-- name: GetSuspiciousCronCheckpoint :one
SELECT COALESCE((SELECT last_processed_id FROM cron_info
    WHERE entity_type = 'suspicious_contracts'), 0)::bigint;

-- name: CleanupSuspiciousScoreHistory :exec
DELETE FROM suspicious_contract_score_history
WHERE calculated_at < NOW() - make_interval(days => sqlc.arg(keep_days)::int);

-- name: RefreshCompanyRiskView :exec
REFRESH MATERIALIZED VIEW CONCURRENTLY mv_company_risk;

-- name: RefreshCompanyRiskTrendView :exec
REFRESH MATERIALIZED VIEW CONCURRENTLY mv_company_risk_trend;

-- name: EnsureSuspiciousIndicatorWeight :exec
INSERT INTO indicator_weights (
    indicator_id,
    base_weight,
    learned_weight,
    updated_at
)
VALUES (
    sqlc.arg(indicator_id)::text,
    sqlc.arg(base_weight)::double precision,
    sqlc.arg(base_weight)::double precision,
    NOW()
)
ON CONFLICT (indicator_id) DO NOTHING;

-- name: ListSuspiciousIndicatorWeights :many
SELECT
    indicator_id,
    base_weight,
    learned_weight,
    updated_at
FROM indicator_weights;

-- name: HasPartnershipIntensityTable :one
SELECT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_class c
    INNER JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = sqlc.arg(schema_name)::text
        AND c.relname = sqlc.arg(table_name)::text
)::bool;

-- name: ListSuspiciousRecalcCandidatesWithoutPartnership :many
WITH selected_roots AS MATERIALIZED (
    SELECT c.id
    FROM contracts c
    LEFT JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
    WHERE c.id > sqlc.arg(after_id)::bigint
        AND c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
        AND CASE WHEN sqlc.arg(use_preventive)::bool
            THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
            ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
        END
        AND (scs.contract_id IS NULL OR scs.algorithm_version < 2
            OR COALESCE(c.last_update_date, c.crdate) > scs.calculated_at
            OR scs.calculated_at < DATE_TRUNC('month', NOW())
            OR EXISTS (SELECT 1 FROM contracts child
                WHERE child.root_id = c.id AND child.id <> c.id
                    AND COALESCE(child.last_update_date, child.crdate) > scs.calculated_at)
            OR EXISTS (SELECT 1 FROM tender_participant_sync_queue sync_change
                WHERE sync_change.trd_buy_id = c.trd_buy_id
                    AND sync_change.completed_at > scs.calculated_at))
    ORDER BY c.id
    LIMIT sqlc.arg(limit_count)::int
), candidate_contracts AS (
    SELECT
        c.id,
        COALESCE(c.contract_number_sys, '') AS contract_number,
        COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
        COALESCE(c.customer_bin, '') AS customer_bin,
        COALESCE(c.supplier_bin, '') AS supplier_bin,
        c.fakt_trade_name,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.fakt_sum, 0)::double precision AS fakt_sum,
        COALESCE(c.ref_contract_status_id, 0) AS status_id,
        COALESCE(chain.last_update_date, c.last_update_date, c.crdate, NOW())::timestamptz AS last_update_date,
        c.fin_year,
        COALESCE(composition.dumping_percentage, 0)::double precision AS dumping_percentage,
        COALESCE(composition.sum_increase_percentage, 0)::double precision AS sum_increase_percentage,
        COALESCE(composition.first_increase_days, 0)::int AS first_increase_days,
        convert_to(COALESCE(roadmap.signals, '[]'::jsonb)::text, 'UTF8') AS roadmap_signals
    FROM selected_roots roots
    INNER JOIN contracts c ON c.id = roots.id
    LEFT JOIN LATERAL (
        SELECT MAX(COALESCE(child.last_update_date, child.crdate)) AS last_update_date
        FROM contracts child
        WHERE child.root_id = c.id
    ) chain ON true
    LEFT JOIN LATERAL (
        SELECT
            sd.dumping_percentage::double precision AS dumping_percentage,
            increase.contract_sum_diff_percent::double precision AS sum_increase_percentage,
            (first_increase.crdate::date - c.crdate::date)::int AS first_increase_days
        FROM indicators.super_dumping sd
        CROSS JOIN LATERAL (
            SELECT csi.contract_sum_diff_percent
            FROM indicators.contract_sum_increase csi
            WHERE csi.first_id = c.id
                AND csi.hidden = false
                AND csi.contract_sum_diff_percent >= 15
            ORDER BY csi.last_contract_date DESC, csi.last_id DESC
            LIMIT 1
        ) increase
        CROSS JOIN LATERAL (
            SELECT child.crdate
            FROM contracts child
            WHERE child.root_id = c.id
                AND child.id <> c.id
                AND child.contract_sum > c.contract_sum
                AND child.crdate >= c.crdate
            ORDER BY child.crdate, child.id
            LIMIT 1
        ) first_increase
        WHERE sd.id = c.id
            AND sd.hidden = false
            AND sd.dumping_percentage >= 20
            AND first_increase.crdate <= c.crdate + INTERVAL '120 days'
        LIMIT 1
    ) composition ON true
    LEFT JOIN LATERAL (
        SELECT indicators.contract_roadmap_signals(c.id, c.trd_buy_id, c.supplier_bin) AS signals
    ) roadmap ON true
    ORDER BY c.id
), participants AS (
    SELECT tp.trd_buy_id, COUNT(DISTINCT tp.supplier_bin)::int AS participant_count
    FROM tender_participants tp
    INNER JOIN (SELECT DISTINCT trd_buy_id FROM candidate_contracts WHERE trd_buy_id <> 0) cc
        ON cc.trd_buy_id = tp.trd_buy_id
    WHERE tp.supplier_bin <> ''
    GROUP BY tp.trd_buy_id
), siblings AS (
    SELECT c.customer_bin, c.supplier_bin, c.fin_year,
        GREATEST(COUNT(*) - 1, 0)::int AS siblings_count
    FROM contracts c
    INNER JOIN (SELECT DISTINCT customer_bin, supplier_bin, fin_year FROM candidate_contracts
        WHERE customer_bin <> '' AND supplier_bin <> '' AND fin_year > 0) cc
        ON cc.customer_bin = c.customer_bin
        AND cc.supplier_bin = c.supplier_bin
        AND cc.fin_year = c.fin_year
    WHERE c.id = c.root_id AND c.parent_id = 0 AND c.deleted = 0
    GROUP BY c.customer_bin, c.supplier_bin, c.fin_year
)
SELECT cc.id, cc.contract_number, cc.trd_buy_id, cc.customer_bin, cc.supplier_bin,
    cc.contract_sum, cc.fakt_sum, cc.status_id, cc.last_update_date,
    CASE WHEN sync.status = 'completed'
        AND cc.fakt_trade_name = ANY(sqlc.arg(competitive_trade_methods)::text[])
        THEN COALESCE(tp.participant_count, 0) ELSE 0 END::int AS participant_count,
    COALESCE(ps.siblings_count, -1)::int AS siblings_count,
    0::double precision AS concentration,
    cc.dumping_percentage,
    cc.sum_increase_percentage,
    cc.first_increase_days,
    cc.roadmap_signals
FROM candidate_contracts cc
LEFT JOIN participants tp ON tp.trd_buy_id = cc.trd_buy_id
LEFT JOIN tender_participant_sync_queue sync ON sync.trd_buy_id = cc.trd_buy_id
LEFT JOIN siblings ps ON ps.customer_bin = cc.customer_bin
    AND ps.supplier_bin = cc.supplier_bin AND ps.fin_year = cc.fin_year
ORDER BY cc.last_update_date DESC;

-- name: GetSuspiciousContractScoresLastUpdated :one
SELECT MAX(calculated_at)::timestamptz FROM suspicious_contract_scores WHERE algorithm_version = 2;

-- name: GetSuspiciousRecalculationGeneration :one
SELECT requested_generation
FROM suspicious_recalculation_state
WHERE singleton = TRUE;

-- name: GetSuspiciousScoringBackfillInProgress :one
SELECT NOT EXISTS (
    SELECT 1 FROM suspicious_recalculation_state
    WHERE singleton = TRUE AND requested_generation = processed_generation
) OR EXISTS (
    SELECT 1 FROM cron_info
    WHERE entity_type = 'suspicious_contracts' AND last_processed_id > 0
) AS backfill_in_progress;

-- name: CompleteSuspiciousRecalculationGeneration :exec
UPDATE suspicious_recalculation_state
SET processed_generation = GREATEST(processed_generation, sqlc.arg('generation')::bigint),
	updated_at = NOW()
WHERE singleton = TRUE
	AND requested_generation >= sqlc.arg('generation')::bigint;

-- name: ListSuspiciousScoreHistory :many
SELECT sch.score, sch.risk_level, sch.calculated_at, sch.algorithm_version
FROM suspicious_contract_score_history sch
INNER JOIN contracts c ON c.id = sch.contract_id
WHERE sch.contract_id = sqlc.arg(contract_id)::bigint
    AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
    AND (sqlc.narg(from_date)::timestamptz IS NULL OR sch.calculated_at >= sqlc.narg(from_date)::timestamptz)
    AND (sqlc.narg(to_date)::timestamptz IS NULL OR sch.calculated_at < sqlc.narg(to_date)::timestamptz)
ORDER BY sch.calculated_at DESC, sch.id DESC
LIMIT sqlc.arg(limit_count)::int;

-- Execution dates are consumed by JavaScript Date; TZH:TZM preserves RFC 3339's
-- colonized offset, including +00:00 (which the OF token can shorten to +00).
-- name: GetContractExecutionDetails :one
SELECT
    c.id,
    c.ref_contract_status_id AS status_id,
    c.ref_contract_status_name AS status_name,
    c.ref_contract_status_name_kk AS status_name_kk,
    (c.deleted <> 0) AS deleted,
    c.fakt_sum::double precision AS actual_sum,
    COALESCE(c.ref_contract_cancel_id, 0)::bigint AS cancellation_basis_id,
    c.ref_contract_cancel_name AS cancellation_basis,
    c.ref_contract_cancel_name_kk AS cancellation_basis_kk,
    COALESCE(to_char(c.sign_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS signed_at,
    COALESCE(to_char(c.ec_end_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS electronic_end_at,
    COALESCE(to_char(c.plan_exec_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS planned_execution_at,
    COALESCE(to_char(c.fakt_exec_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS actual_execution_at,
    COALESCE(to_char(c.contract_end_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS ended_at,
    c.ref_currency_code AS currency,
    c.exchange_rate::double precision AS exchange_rate,
    (CASE WHEN c.root_id > 0 THEN c.root_id ELSE c.id END)::bigint AS chain_root_id
FROM contracts c
WHERE c.id = sqlc.arg(contract_id)::bigint
    AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]));

-- name: ListContractExecutionAmendments :many
SELECT
    c.id,
    c.parent_id,
    c.ref_contract_type_id AS contract_type_id,
    c.contract_sum::double precision AS contract_sum,
    c.fakt_sum::double precision AS actual_sum,
    c.ref_contract_status_id AS status_id,
    c.ref_contract_status_name AS status_name,
    c.ref_contract_status_name_kk AS status_name_kk,
    COALESCE(to_char(c.sign_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS signed_at,
    COALESCE(to_char(c.last_update_date, 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS updated_at,
    (c.deleted <> 0) AS deleted
FROM contracts c
WHERE (CASE WHEN c.root_id > 0 THEN c.root_id ELSE c.id END) = sqlc.arg(chain_root_id)::bigint
    AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
ORDER BY c.sign_date NULLS FIRST, c.id;

-- name: ListContractExecutionEvents :many
WITH chain AS (
    SELECT c.id
    FROM contracts c
    WHERE (CASE WHEN c.root_id > 0 THEN c.root_id ELSE c.id END) = sqlc.arg(chain_root_id)::bigint
        AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
)
SELECT *
FROM (
    SELECT
        'payment'::text AS event_type,
        COALESCE(p.id, 0)::bigint AS source_id,
        p.contract_id,
        COALESCE(to_char(COALESCE(p.pay_date, p.create_date), 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text AS event_date,
        p.pay_sum::double precision AS amount,
        p.currency,
        p.rate::double precision AS exchange_rate,
        ''::text AS number,
        0::bigint AS status_id,
        ''::text AS status_name,
        ''::text AS status_name_kk,
        false AS revoked,
        0::int AS overdue_days,
        0::double precision AS fine_sum
    FROM contract_payments p
    INNER JOIN chain c ON c.id = p.contract_id

    UNION ALL

    SELECT
        'act'::text,
        COALESCE(a.id, 0)::bigint,
        a.contract_id,
        COALESCE(to_char(COALESCE(a.approve_date, a.akt_date, a.create_date_act), 'YYYY-MM-DD"T"HH24:MI:SSTZH:TZM'), '')::text,
        0::double precision,
        ''::text,
        0::double precision,
        a.number_act,
        a.status_id,
        a.status_name_ru,
        a.status_name_kk,
        a.revoke_date IS NOT NULL,
        a.day_overdue::int,
        a.sum_fine::double precision
    FROM acts a
    INNER JOIN chain c ON c.id = a.contract_id
    WHERE a.is_deleted = 0
) events
ORDER BY NULLIF(event_date, '') NULLS LAST, event_type, source_id;

-- name: ListSuspiciousContracts :many
WITH filtered_candidates AS MATERIALIZED (
    SELECT
        c.id,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
        scs.score
    FROM contracts c
    INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id AND scs.algorithm_version = 2
    WHERE CASE WHEN sqlc.arg(use_preventive)::bool
            THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
            ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
        END
        AND (NOT sqlc.arg(use_status_filter)::bool OR c.ref_contract_status_id = ANY(sqlc.arg(status_ids)::bigint[]))
        AND (NOT sqlc.arg(use_allowed_regions)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
        AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR c.fin_year = ANY(sqlc.arg('year_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXTRACT(MONTH FROM COALESCE(c.crdate, c.last_update_date))::int = ANY(sqlc.arg('month_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR c.region_id = ANY(sqlc.arg('region_ids')::int[]))
        AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
        AND (sqlc.narg(contract_id)::bigint IS NULL OR c.id = sqlc.narg(contract_id)::bigint)
        AND (sqlc.narg(region_id)::bigint IS NULL OR c.region_id = sqlc.narg(region_id)::bigint)
        AND (sqlc.narg(from_date)::timestamptz IS NULL OR COALESCE(c.last_update_date, c.crdate) >= sqlc.narg(from_date)::timestamptz)
        AND (sqlc.narg(to_date)::timestamptz IS NULL OR COALESCE(c.last_update_date, c.crdate) < sqlc.narg(to_date)::timestamptz)
        AND (sqlc.narg(min_score)::int IS NULL OR scs.score >= sqlc.narg(min_score)::int)
        AND (sqlc.narg(max_score)::int IS NULL OR scs.score <= sqlc.narg(max_score)::int)
        AND (sqlc.narg(risk_level)::text IS NULL OR scs.risk_level = sqlc.narg(risk_level)::text)
        AND (sqlc.narg(customer_bin)::text IS NULL OR c.customer_bin = sqlc.narg(customer_bin)::text)
        AND (sqlc.narg(supplier_bin)::text IS NULL OR c.supplier_bin = sqlc.narg(supplier_bin)::text)
        AND (sqlc.narg(fakt_trade_method)::text IS NULL OR COALESCE(c.fakt_trade_name, '') = sqlc.narg(fakt_trade_method)::text)
        AND (
            sqlc.narg('customer_search')::text IS NULL
            OR c.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
            OR EXISTS (SELECT 1 FROM company company_customer WHERE company_customer.bin = c.customer_bin AND company_customer.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
        )
        AND (
            sqlc.narg('supplier_search')::text IS NULL
            OR c.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
            OR EXISTS (SELECT 1 FROM company company_supplier WHERE company_supplier.bin = c.supplier_bin AND company_supplier.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
        )
        AND (
            sqlc.narg('id_search_id')::bigint IS NULL
            OR c.id = sqlc.narg('id_search_id')
            OR c.trd_buy_id = sqlc.narg('id_search_id')
        )
        AND (
            sqlc.narg('id_search_text')::text IS NULL
            OR CAST(c.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%'
            OR CAST(c.trd_buy_id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%'
            OR c.contract_number_sys ILIKE '%' || sqlc.narg('id_search_text') || '%'
        )
), total AS (
    SELECT COUNT(*)::bigint AS total_count
    FROM filtered_candidates
), page_ids AS MATERIALIZED (
    SELECT id, contract_sum, last_update_date, score
    FROM filtered_candidates
    ORDER BY
        CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND sqlc.arg(sort_ascending)::bool THEN last_update_date END ASC,
        CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND NOT sqlc.arg(sort_ascending)::bool THEN last_update_date END DESC,
        CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND sqlc.arg(sort_ascending)::bool THEN contract_sum END ASC,
        CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND NOT sqlc.arg(sort_ascending)::bool THEN contract_sum END DESC,
        CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND sqlc.arg(sort_ascending)::bool THEN score END ASC,
        CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND NOT sqlc.arg(sort_ascending)::bool THEN score END DESC,
        last_update_date DESC,
        id
    LIMIT sqlc.arg(limit_count)::bigint
    OFFSET sqlc.arg(offset_count)::bigint
), candidate_page AS MATERIALIZED (
    SELECT
        c.id,
        COALESCE(c.contract_number_sys, '') AS contract_number,
        COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
        COALESCE(c.customer_bin, '') AS customer_bin,
        COALESCE(c.supplier_bin, '') AS supplier_bin,
        page_ids.contract_sum,
        COALESCE(c.ref_contract_status_id, 0) AS status_id,
        page_ids.last_update_date,
        page_ids.score,
        scs.risk_level,
        convert_to(scs.top_reasons::text, 'UTF8') AS top_reasons,
        convert_to(scs.factor_breakdown::text, 'UTF8') AS factor_breakdown
    FROM page_ids
    INNER JOIN contracts c ON c.id = page_ids.id
    INNER JOIN suspicious_contract_scores scs ON scs.contract_id = page_ids.id AND scs.algorithm_version = 2
), participant_rows AS MATERIALIZED (
    SELECT
        page_tenders.trd_buy_id,
        limited.supplier_bin,
        limited.supplier_name
    FROM (
        SELECT DISTINCT trd_buy_id
        FROM candidate_page
        WHERE trd_buy_id <> 0
    ) page_tenders
    INNER JOIN LATERAL (
        SELECT
            tp.supplier_bin,
            COALESCE(NULLIF(MAX(tp.supplier_name), ''), MAX(tp.supplier_bin)) AS supplier_name
        FROM tender_participants tp
        WHERE tp.trd_buy_id = page_tenders.trd_buy_id
        GROUP BY tp.supplier_bin
        ORDER BY
            COALESCE(NULLIF(MAX(tp.supplier_name), ''), MAX(tp.supplier_bin)),
            tp.supplier_bin
        LIMIT 501
    ) limited ON TRUE
), participant_payload AS (
    SELECT
        pr.trd_buy_id,
        jsonb_agg(jsonb_build_object(
            'supplierBin', pr.supplier_bin,
            'supplierName', pr.supplier_name,
            'supplierPid', COALESCE(participant_company.pid, 0)
        ) ORDER BY pr.supplier_name, pr.supplier_bin)
            FILTER (WHERE participant_position <= 500) AS participants,
        COUNT(*) > 500 AS participants_overflow
    FROM (
        SELECT
            participant_rows.*,
            ROW_NUMBER() OVER (
                PARTITION BY participant_rows.trd_buy_id
                ORDER BY participant_rows.supplier_name, participant_rows.supplier_bin
            ) AS participant_position
        FROM participant_rows
    ) pr
    LEFT JOIN LATERAL (
        SELECT company_participant.pid
        FROM company company_participant
        WHERE company_participant.bin = pr.supplier_bin
        ORDER BY company_participant.year DESC NULLS LAST, company_participant.pid DESC
        LIMIT 1
    ) participant_company ON TRUE
    GROUP BY pr.trd_buy_id
), hydrated AS (
SELECT
    page_contract.id,
    page_contract.contract_number,
    page_contract.trd_buy_id,
    page_contract.customer_bin,
    COALESCE(customer_company.name_ru, '')::text AS customer_name,
    COALESCE(customer_company.pid, 0)::bigint AS customer_pid,
    page_contract.supplier_bin,
    COALESCE(supplier_company.name_ru, '')::text AS supplier_name,
    COALESCE(supplier_company.pid, 0)::bigint AS supplier_pid,
    convert_to(COALESCE(participant_payload.participants, '[]'::jsonb)::text, 'UTF8') AS participants,
	COALESCE(participant_payload.participants_overflow, FALSE)::boolean AS participants_overflow,
    page_contract.contract_sum,
    page_contract.status_id,
    page_contract.last_update_date,
    page_contract.score,
    page_contract.risk_level,
    page_contract.top_reasons,
    page_contract.factor_breakdown
FROM candidate_page page_contract
LEFT JOIN LATERAL (
    SELECT customer.name_ru, customer.pid
    FROM company customer
    WHERE customer.bin = page_contract.customer_bin
    ORDER BY customer.year DESC NULLS LAST, customer.pid DESC
    LIMIT 1
) customer_company ON TRUE
LEFT JOIN LATERAL (
    SELECT supplier.name_ru, supplier.pid
    FROM company supplier
    WHERE supplier.bin = page_contract.supplier_bin
    ORDER BY supplier.year DESC NULLS LAST, supplier.pid DESC
    LIMIT 1
) supplier_company ON TRUE
LEFT JOIN participant_payload ON participant_payload.trd_buy_id = page_contract.trd_buy_id
)
SELECT
    COALESCE(hydrated.id, 0)::bigint AS id,
    COALESCE(hydrated.contract_number, '')::text AS contract_number,
    COALESCE(hydrated.trd_buy_id, 0)::bigint AS trd_buy_id,
    COALESCE(hydrated.customer_bin, '')::text AS customer_bin,
    COALESCE(hydrated.customer_name, '')::text AS customer_name,
    COALESCE(hydrated.customer_pid, 0)::bigint AS customer_pid,
    COALESCE(hydrated.supplier_bin, '')::text AS supplier_bin,
    COALESCE(hydrated.supplier_name, '')::text AS supplier_name,
    COALESCE(hydrated.supplier_pid, 0)::bigint AS supplier_pid,
    COALESCE(hydrated.participants, convert_to('[]', 'UTF8')) AS participants,
	COALESCE(hydrated.participants_overflow, FALSE)::boolean AS participants_overflow,
    COALESCE(hydrated.contract_sum, 0)::double precision AS contract_sum,
    COALESCE(hydrated.status_id, 0)::bigint AS status_id,
    COALESCE(hydrated.last_update_date, NOW())::timestamptz AS last_update_date,
    COALESCE(hydrated.score, 0)::int AS score,
    COALESCE(hydrated.risk_level, '')::text AS risk_level,
    COALESCE(hydrated.top_reasons, convert_to('[]', 'UTF8')) AS top_reasons,
    COALESCE(hydrated.factor_breakdown, convert_to('[]', 'UTF8')) AS factor_breakdown,
    total.total_count,
    CASE WHEN hydrated.id IS NULL THEN FALSE ELSE TRUE END::boolean AS has_row
FROM total
LEFT JOIN hydrated ON TRUE
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND sqlc.arg(sort_ascending)::bool THEN hydrated.last_update_date END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND NOT sqlc.arg(sort_ascending)::bool THEN hydrated.last_update_date END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND sqlc.arg(sort_ascending)::bool THEN hydrated.contract_sum END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND NOT sqlc.arg(sort_ascending)::bool THEN hydrated.contract_sum END DESC,
    CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND sqlc.arg(sort_ascending)::bool THEN hydrated.score END ASC,
    CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND NOT sqlc.arg(sort_ascending)::bool THEN hydrated.score END DESC,
    hydrated.last_update_date DESC,
    hydrated.id;

-- name: SuspiciousContractExistsForRegions :one
SELECT EXISTS (
    SELECT 1
    FROM suspicious_contract_scores scs
    INNER JOIN contracts c ON c.id = scs.contract_id
    WHERE c.id = sqlc.arg(contract_id)::bigint
        AND scs.algorithm_version = 2
        AND (NOT sqlc.arg(use_allowed_regions)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
)::bool;

-- name: ListSuspiciousContractFilterYears :many
SELECT DISTINCT c.fin_year::int
FROM contracts c
INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id AND scs.algorithm_version = 2
WHERE c.fin_year IS NOT NULL
ORDER BY c.fin_year DESC;

-- name: ListSuspiciousContractFilterTradeMethods :many
SELECT DISTINCT c.fakt_trade_name::text
FROM contracts c
INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id AND scs.algorithm_version = 2
WHERE c.fakt_trade_name <> ''
ORDER BY c.fakt_trade_name;

-- name: ListSuspiciousContractsExportBatch :many
WITH cursor AS (
    SELECT scs.score, COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date, c.id
    FROM contracts c
    INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id AND scs.algorithm_version = 2
    WHERE c.id = sqlc.arg('after_id')
)
SELECT
    c.id,
    COALESCE(c.contract_number_sys, '')::text AS contract_number,
    COALESCE(c.customer_bin, '')::text AS customer_bin,
    COALESCE(c.supplier_bin, '')::text AS supplier_bin,
    COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
    COALESCE(c.ref_contract_status_id, 0)::bigint AS status_id,
    scs.score,
    scs.risk_level,
    convert_to(scs.top_reasons::text, 'UTF8') AS top_reasons,
    COALESCE(c.last_update_date, c.crdate, NOW())::timestamptz AS last_update_date
FROM contracts c
INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id AND scs.algorithm_version = 2
WHERE (sqlc.arg('after_id')::bigint = 0 OR
       scs.score < (SELECT score FROM cursor) OR
       (scs.score = (SELECT score FROM cursor) AND COALESCE(c.last_update_date, c.crdate, NOW()) < (SELECT last_update_date FROM cursor)) OR
       (scs.score = (SELECT score FROM cursor) AND COALESCE(c.last_update_date, c.crdate, NOW()) = (SELECT last_update_date FROM cursor) AND c.id > (SELECT id FROM cursor)))
    AND CASE WHEN sqlc.arg('use_preventive')::bool
        THEN c.ref_contract_status_id = ANY(sqlc.arg('preventive_status_ids')::bigint[])
        ELSE c.ref_contract_status_id <> ALL(sqlc.arg('final_status_ids')::bigint[])
    END
    AND (NOT sqlc.arg('use_allowed_regions')::bool OR c.region_id = ANY(sqlc.arg('allowed_region_ids')::bigint[]))
    AND (COALESCE(cardinality(sqlc.arg('year_ids')::int[]), 0) = 0 OR c.fin_year = ANY(sqlc.arg('year_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('month_ids')::int[]), 0) = 0 OR EXTRACT(MONTH FROM COALESCE(c.crdate, c.last_update_date))::int = ANY(sqlc.arg('month_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('region_ids')::int[]), 0) = 0 OR c.region_id = ANY(sqlc.arg('region_ids')::int[]))
    AND (COALESCE(cardinality(sqlc.arg('trade_method_names')::text[]), 0) = 0 OR c.fakt_trade_name = ANY(sqlc.arg('trade_method_names')::text[]))
    AND (sqlc.narg('min_score')::int IS NULL OR scs.score >= sqlc.narg('min_score')::int)
    AND (sqlc.narg('max_score')::int IS NULL OR scs.score <= sqlc.narg('max_score')::int)
    AND (
        sqlc.narg('customer_search')::text IS NULL
        OR c.customer_bin ILIKE '%' || sqlc.narg('customer_search') || '%'
        OR EXISTS (SELECT 1 FROM company company_customer WHERE company_customer.bin = c.customer_bin AND company_customer.name_ru ILIKE '%' || sqlc.narg('customer_search') || '%')
    )
    AND (
        sqlc.narg('supplier_search')::text IS NULL
        OR c.supplier_bin ILIKE '%' || sqlc.narg('supplier_search') || '%'
        OR EXISTS (SELECT 1 FROM company company_supplier WHERE company_supplier.bin = c.supplier_bin AND company_supplier.name_ru ILIKE '%' || sqlc.narg('supplier_search') || '%')
    )
    AND (sqlc.narg('id_search_id')::bigint IS NULL OR c.id = sqlc.narg('id_search_id') OR c.trd_buy_id = sqlc.narg('id_search_id'))
    AND (sqlc.narg('id_search_text')::text IS NULL OR CAST(c.id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%' OR CAST(c.trd_buy_id AS text) ILIKE '%' || sqlc.narg('id_search_text') || '%' OR c.contract_number_sys ILIKE '%' || sqlc.narg('id_search_text') || '%')
ORDER BY scs.score DESC, COALESCE(c.last_update_date, c.crdate, NOW()) DESC, c.id ASC
LIMIT sqlc.arg('limit_count');
