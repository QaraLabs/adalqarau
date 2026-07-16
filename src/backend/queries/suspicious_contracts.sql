-- name: ListSuspiciousRecalcCandidatesWithPartnership :many
WITH candidate_contracts AS (
    SELECT
        c.id,
        COALESCE(c.contract_number_sys, '') AS contract_number,
        COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
        COALESCE(c.customer_bin, '') AS customer_bin,
        COALESCE(c.supplier_bin, '') AS supplier_bin,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.fakt_sum, 0)::double precision AS fakt_sum,
        COALESCE(c.ref_contract_status_id, 0) AS status_id,
        COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
        c.fin_year
    FROM contracts c
    WHERE c.id = c.root_id
        AND (
            CASE
                WHEN sqlc.arg(use_preventive)::bool
                    THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
                ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
            END
        )
        AND COALESCE(c.last_update_date, c.crdate, NOW()) >=
            NOW() - make_interval(days => sqlc.arg(lookback_days)::int)
    ORDER BY COALESCE(c.last_update_date, c.crdate, NOW()) DESC
    LIMIT sqlc.arg(limit_count)::int
),
participants AS (
    SELECT tp.trd_buy_id, COUNT(*)::int AS participant_count
    FROM tender_participants tp
    INNER JOIN (
        SELECT DISTINCT trd_buy_id
        FROM candidate_contracts
        WHERE trd_buy_id <> 0
    ) cc ON cc.trd_buy_id = tp.trd_buy_id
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
    ) cc ON cc.customer_bin = c.customer_bin
        AND cc.supplier_bin = c.supplier_bin
        AND cc.fin_year = c.fin_year
    GROUP BY c.customer_bin, c.supplier_bin, c.fin_year
),
indicator_counts AS (
    SELECT indicator_id::bigint AS contract_id, COUNT(*)::int AS events_count
    FROM indicator_events
    WHERE indicator = ANY(sqlc.arg(contract_scoped_indicators)::int[])
		AND e2e_run_id IS NULL
        AND indicator_id::bigint IN (SELECT id FROM candidate_contracts)
    GROUP BY indicator_id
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
    COALESCE(tp.participant_count, 0)::int AS participant_count,
    COALESCE(ps.siblings_count, 0)::int AS siblings_count,
    COALESCE(
        GREATEST(
            COALESCE(csp.customer_percentage, 0)::double precision,
            COALESCE(csp.supplier_percentage, 0)::double precision
        ),
        0
    )::double precision AS concentration,
    COALESCE(ie.events_count, 0)::int AS events_count
FROM candidate_contracts cc
LEFT JOIN participants tp ON tp.trd_buy_id = cc.trd_buy_id
LEFT JOIN siblings ps ON ps.customer_bin = cc.customer_bin
    AND ps.supplier_bin = cc.supplier_bin
    AND ps.fin_year = cc.fin_year
LEFT JOIN partnerships.partnership_intensity_years csp
    ON csp.customer_bin = cc.customer_bin
    AND csp.supplier_bin = cc.supplier_bin
    AND csp.year = cc.fin_year
LEFT JOIN indicator_counts ie ON ie.contract_id = cc.id
ORDER BY cc.last_update_date DESC;

-- name: GetSuspiciousScoreSnapshot :one
SELECT score, risk_level
FROM suspicious_contract_scores
WHERE contract_id = sqlc.arg(contract_id)::bigint;

-- name: UpsertSuspiciousContractScore :exec
INSERT INTO suspicious_contract_scores (
    contract_id,
    score,
    risk_level,
    factor_breakdown,
    top_reasons,
    calculated_at
)
VALUES (
    sqlc.arg(contract_id)::bigint,
    sqlc.arg(score)::int,
    sqlc.arg(risk_level)::text,
    convert_from(sqlc.arg(factor_breakdown)::bytea, 'UTF8')::jsonb,
    convert_from(sqlc.arg(top_reasons)::bytea, 'UTF8')::jsonb,
    NOW()
)
ON CONFLICT (contract_id) DO UPDATE SET
    score = EXCLUDED.score,
    risk_level = EXCLUDED.risk_level,
    factor_breakdown = EXCLUDED.factor_breakdown,
    top_reasons = EXCLUDED.top_reasons,
    calculated_at = EXCLUDED.calculated_at;

-- name: InsertSuspiciousScoreHistory :exec
INSERT INTO suspicious_contract_score_history (
    contract_id,
    score,
    risk_level,
    calculated_at
)
VALUES (
    sqlc.arg(contract_id)::bigint,
    sqlc.arg(score)::int,
    sqlc.arg(risk_level)::text,
    NOW()
);

-- name: DeleteSuspiciousScoresOutsidePreventiveStatuses :exec
DELETE FROM suspicious_contract_scores
WHERE contract_id IN (
    SELECT id
    FROM contracts
    WHERE ref_contract_status_id <> ALL(sqlc.arg(preventive_status_ids)::bigint[])
);

-- name: DeleteSuspiciousScoresInFinalStatuses :exec
DELETE FROM suspicious_contract_scores
WHERE contract_id IN (
    SELECT id
    FROM contracts
    WHERE ref_contract_status_id = ANY(sqlc.arg(final_status_ids)::bigint[])
);

-- name: UpsertSuspiciousCronInfo :exec
INSERT INTO cron_info (entity_type, last_processed_id)
VALUES (sqlc.arg(entity_type)::text, sqlc.arg(last_processed_id)::bigint)
ON CONFLICT (entity_type) DO UPDATE
SET last_processed_id = EXCLUDED.last_processed_id;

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
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    updated_at
)
VALUES (
    sqlc.arg(indicator_id)::text,
    sqlc.arg(base_weight)::double precision,
    sqlc.arg(base_weight)::double precision,
    sqlc.arg(base_weight)::double precision,
    0,
    0,
    sqlc.arg(phase)::text,
    NOW()
)
ON CONFLICT (indicator_id) DO NOTHING;

-- name: ListSuspiciousIndicatorWeights :many
SELECT
    indicator_id,
    base_weight,
    learned_weight,
    previous_learned_weight,
    feedback_count,
    precision,
    phase,
    updated_at
FROM indicator_weights;

-- name: ListSuspiciousFeedbackAggregates :many
SELECT
    indicator_id,
    COUNT(*) FILTER (WHERE indicator_verdict = sqlc.arg(confirmed_verdict)::text)::int AS confirmed_count,
    COUNT(*) FILTER (WHERE indicator_verdict = sqlc.arg(irrelevant_verdict)::text)::int AS irrelevant_count,
    COUNT(*) FILTER (WHERE indicator_verdict IS NOT NULL)::int AS feedback_count,
    COUNT(DISTINCT created_by)::int AS distinct_users
FROM indicator_feedback
WHERE e2e_run_id IS NULL
GROUP BY indicator_id;

-- name: CountSuspiciousFinalVerdicts :one
SELECT COUNT(*)::int
FROM suspicious_contract_verdicts
WHERE e2e_run_id IS NULL
    AND contract_verdict = ANY(sqlc.arg(final_verdicts)::text[]);

-- name: ListSuspiciousLogisticSamples :many
WITH latest_feedback AS (
    SELECT DISTINCT ON (f.contract_id, f.indicator_id)
        f.contract_id,
        f.indicator_id,
        COALESCE(f.indicator_verdict, '') AS indicator_verdict
    FROM indicator_feedback f
    WHERE f.e2e_run_id IS NULL
    ORDER BY f.contract_id, f.indicator_id, f.created_at DESC, f.id DESC
)
SELECT
    v.contract_id,
    v.contract_verdict,
    convert_to(
        COALESCE(
            jsonb_object_agg(lf.indicator_id, lf.indicator_verdict)
            FILTER (WHERE lf.indicator_id IS NOT NULL),
            '{}'::jsonb
        )::text,
        'UTF8'
    ) AS feedback
FROM suspicious_contract_verdicts v
LEFT JOIN latest_feedback lf ON lf.contract_id = v.contract_id
WHERE v.e2e_run_id IS NULL
    AND v.contract_verdict = ANY(sqlc.arg(final_verdicts)::text[])
GROUP BY v.contract_id, v.contract_verdict;

-- name: UpdateSuspiciousIndicatorWeight :exec
UPDATE indicator_weights
SET
    base_weight = sqlc.arg(base_weight)::double precision,
    previous_learned_weight = sqlc.arg(previous_learned_weight)::double precision,
    learned_weight = sqlc.arg(learned_weight)::double precision,
    feedback_count = sqlc.arg(feedback_count)::int,
    precision = sqlc.arg(precision)::double precision,
    phase = sqlc.arg(phase)::text,
    updated_at = sqlc.arg(updated_at)::timestamptz
WHERE indicator_id = sqlc.arg(indicator_id)::text;

-- name: InsertSuspiciousIndicatorWeightHistory :exec
INSERT INTO indicator_weight_history (
    indicator_id,
    base_weight,
    previous_learned_weight,
    learned_weight,
    feedback_count,
    precision,
    phase,
    reason,
    created_at
)
VALUES (
    sqlc.arg(indicator_id)::text,
    sqlc.arg(base_weight)::double precision,
    sqlc.arg(previous_learned_weight)::double precision,
    sqlc.arg(learned_weight)::double precision,
    sqlc.arg(feedback_count)::int,
    sqlc.arg(precision)::double precision,
    sqlc.arg(phase)::text,
    sqlc.arg(reason)::text,
    sqlc.arg(created_at)::timestamptz
);

-- name: HasPartnershipIntensityTable :one
SELECT EXISTS (
    SELECT 1
    FROM pg_catalog.pg_class c
    INNER JOIN pg_catalog.pg_namespace n ON n.oid = c.relnamespace
    WHERE n.nspname = sqlc.arg(schema_name)::text
        AND c.relname = sqlc.arg(table_name)::text
)::bool;

-- name: ListSuspiciousRecalcCandidatesWithoutPartnership :many
WITH candidate_contracts AS (
    SELECT
        c.id,
        COALESCE(c.contract_number_sys, '') AS contract_number,
        COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
        COALESCE(c.customer_bin, '') AS customer_bin,
        COALESCE(c.supplier_bin, '') AS supplier_bin,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.fakt_sum, 0)::double precision AS fakt_sum,
        COALESCE(c.ref_contract_status_id, 0) AS status_id,
        COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
        c.fin_year
    FROM contracts c
    WHERE c.id = c.root_id
        AND CASE
            WHEN sqlc.arg(use_preventive)::bool
                THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
            ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
        END
        AND COALESCE(c.last_update_date, c.crdate, NOW()) >=
            NOW() - make_interval(days => sqlc.arg(lookback_days)::int)
    ORDER BY COALESCE(c.last_update_date, c.crdate, NOW()) DESC
    LIMIT sqlc.arg(limit_count)::int
), participants AS (
    SELECT tp.trd_buy_id, COUNT(*)::int AS participant_count
    FROM tender_participants tp
    INNER JOIN (SELECT DISTINCT trd_buy_id FROM candidate_contracts WHERE trd_buy_id <> 0) cc
        ON cc.trd_buy_id = tp.trd_buy_id
    GROUP BY tp.trd_buy_id
), siblings AS (
    SELECT c.customer_bin, c.supplier_bin, c.fin_year,
        GREATEST(COUNT(*) - 1, 0)::int AS siblings_count
    FROM contracts c
    INNER JOIN (SELECT DISTINCT customer_bin, supplier_bin, fin_year FROM candidate_contracts) cc
        ON cc.customer_bin = c.customer_bin
        AND cc.supplier_bin = c.supplier_bin
        AND cc.fin_year = c.fin_year
    GROUP BY c.customer_bin, c.supplier_bin, c.fin_year
), indicator_counts AS (
    SELECT indicator_id::bigint AS contract_id, COUNT(*)::int AS events_count
    FROM indicator_events
    WHERE indicator = ANY(sqlc.arg(contract_scoped_indicators)::int[])
		AND e2e_run_id IS NULL
        AND indicator_id::bigint IN (SELECT id FROM candidate_contracts)
    GROUP BY indicator_id
)
SELECT cc.id, cc.contract_number, cc.trd_buy_id, cc.customer_bin, cc.supplier_bin,
    cc.contract_sum, cc.fakt_sum, cc.status_id, cc.last_update_date,
    COALESCE(tp.participant_count, 0)::int AS participant_count,
    COALESCE(ps.siblings_count, 0)::int AS siblings_count,
    0::double precision AS concentration,
    COALESCE(ie.events_count, 0)::int AS events_count
FROM candidate_contracts cc
LEFT JOIN participants tp ON tp.trd_buy_id = cc.trd_buy_id
LEFT JOIN siblings ps ON ps.customer_bin = cc.customer_bin
    AND ps.supplier_bin = cc.supplier_bin AND ps.fin_year = cc.fin_year
LEFT JOIN indicator_counts ie ON ie.contract_id = cc.id
ORDER BY cc.last_update_date DESC;

-- name: UpsertSuspiciousContractVerdict :exec
WITH guard AS (
    SELECT e2e_begin_mutation(sqlc.narg(e2e_run_id)::text::uuid) AS e2e_actor_id
)
INSERT INTO suspicious_contract_verdicts (
    contract_id, contract_verdict, comment, updated_at, updated_by, e2e_run_id, e2e_actor_id
)
SELECT
    sqlc.arg(contract_id)::bigint, sqlc.arg(contract_verdict)::text,
    sqlc.arg(comment)::text, sqlc.arg(updated_at)::timestamptz, sqlc.arg(updated_by)::bigint,
    sqlc.narg(e2e_run_id)::text::uuid, guard.e2e_actor_id
FROM guard
ON CONFLICT (contract_id) DO UPDATE SET
    contract_verdict = EXCLUDED.contract_verdict,
    comment = EXCLUDED.comment,
    updated_at = EXCLUDED.updated_at,
    updated_by = EXCLUDED.updated_by,
    e2e_run_id = EXCLUDED.e2e_run_id,
    e2e_actor_id = EXCLUDED.e2e_actor_id;

-- name: InsertSuspiciousContractVerdictHistory :exec
WITH guard AS (
    SELECT e2e_begin_mutation(sqlc.narg(e2e_run_id)::text::uuid) AS e2e_actor_id
)
INSERT INTO suspicious_contract_verdict_history (
    contract_id, contract_verdict, comment, created_at, created_by, e2e_run_id, e2e_actor_id
)
SELECT
    sqlc.arg(contract_id)::bigint, sqlc.arg(contract_verdict)::text,
    sqlc.arg(comment)::text, sqlc.arg(created_at)::timestamptz, sqlc.arg(created_by)::bigint,
    sqlc.narg(e2e_run_id)::text::uuid, guard.e2e_actor_id
FROM guard;

-- name: InsertSuspiciousIndicatorFeedback :exec
WITH guard AS (
    SELECT e2e_begin_mutation(sqlc.narg(e2e_run_id)::text::uuid) AS e2e_actor_id
)
INSERT INTO indicator_feedback (
    contract_id, indicator_id, contract_verdict, indicator_verdict, created_at, created_by,
    e2e_run_id, e2e_actor_id
)
SELECT
    sqlc.arg(contract_id)::bigint, sqlc.arg(indicator_id)::text,
    sqlc.arg(contract_verdict)::text, sqlc.arg(indicator_verdict)::text,
    sqlc.arg(created_at)::timestamptz, sqlc.arg(created_by)::bigint,
    sqlc.narg(e2e_run_id)::text::uuid, guard.e2e_actor_id
FROM guard;

-- name: GetSuspiciousContractScoresLastUpdated :one
SELECT MAX(calculated_at)::timestamptz FROM suspicious_contract_scores;

-- name: ListSuspiciousScoreHistory :many
SELECT sch.score, sch.risk_level, sch.calculated_at
FROM suspicious_contract_score_history sch
INNER JOIN contracts c ON c.id = sch.contract_id
WHERE sch.contract_id = sqlc.arg(contract_id)::bigint
    AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
    AND (sqlc.narg(from_date)::timestamptz IS NULL OR sch.calculated_at >= sqlc.narg(from_date)::timestamptz)
    AND (sqlc.narg(to_date)::timestamptz IS NULL OR sch.calculated_at <= sqlc.narg(to_date)::timestamptz)
ORDER BY sch.calculated_at DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListSuspiciousContracts :many
SELECT
    c.id,
    COALESCE(c.contract_number_sys, '') AS contract_number,
    COALESCE(c.trd_buy_id, 0) AS trd_buy_id,
    COALESCE(c.customer_bin, '') AS customer_bin,
    COALESCE((
        SELECT customer_company.name_ru FROM company customer_company
        WHERE customer_company.bin = c.customer_bin
        ORDER BY customer_company.year DESC NULLS LAST, customer_company.pid DESC LIMIT 1
    ), '')::text AS customer_name,
    COALESCE((
        SELECT customer_company.pid FROM company customer_company
        WHERE customer_company.bin = c.customer_bin
        ORDER BY customer_company.year DESC NULLS LAST, customer_company.pid DESC LIMIT 1
    ), 0)::bigint AS customer_pid,
    COALESCE(c.supplier_bin, '') AS supplier_bin,
    COALESCE((
        SELECT supplier_company.name_ru FROM company supplier_company
        WHERE supplier_company.bin = c.supplier_bin
        ORDER BY supplier_company.year DESC NULLS LAST, supplier_company.pid DESC LIMIT 1
    ), '')::text AS supplier_name,
    COALESCE((
        SELECT supplier_company.pid FROM company supplier_company
        WHERE supplier_company.bin = c.supplier_bin
        ORDER BY supplier_company.year DESC NULLS LAST, supplier_company.pid DESC LIMIT 1
    ), 0)::bigint AS supplier_pid,
    convert_to(COALESCE((
        SELECT jsonb_agg(jsonb_build_object(
            'supplierBin', participants.supplier_bin,
            'supplierName', participants.supplier_name,
            'supplierPid', participants.supplier_pid
        ) ORDER BY participants.supplier_name, participants.supplier_bin)
        FROM (
            SELECT tp.supplier_bin,
                COALESCE(NULLIF(MAX(tp.supplier_name), ''), MAX(tp.supplier_bin)) AS supplier_name,
                COALESCE((
                    SELECT company_participant.pid FROM company company_participant
                    WHERE company_participant.bin = tp.supplier_bin
                    ORDER BY company_participant.year DESC NULLS LAST, company_participant.pid DESC LIMIT 1
                ), 0)::bigint AS supplier_pid
            FROM tender_participants tp
            WHERE tp.trd_buy_id = c.trd_buy_id
            GROUP BY tp.supplier_bin
        ) participants
    ), '[]'::jsonb)::text, 'UTF8') AS participants,
    COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
    COALESCE(c.ref_contract_status_id, 0) AS status_id,
    COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
    scs.score,
    scs.risk_level,
    convert_to(scs.top_reasons::text, 'UTF8') AS top_reasons,
    convert_to(scs.factor_breakdown::text, 'UTF8') AS factor_breakdown,
    COALESCE((SELECT contract_verdict FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), sqlc.arg(in_review_verdict)::text)::text AS contract_verdict,
    COALESCE((SELECT comment FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), '')::text AS verdict_comment,
    (SELECT updated_at FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id) AS verdict_updated_at,
    COALESCE((SELECT updated_by FROM suspicious_contract_verdicts scv WHERE scv.contract_id = c.id), 0)::bigint AS verdict_updated_by,
    COALESCE((
        SELECT COALESCE(NULLIF(u.name, ''), u.username)
        FROM suspicious_contract_verdicts scv
        INNER JOIN users u ON u.id = scv.updated_by
        WHERE scv.contract_id = c.id
    ), '')::text AS verdict_updated_by_name,
    convert_to(COALESCE((
        SELECT jsonb_agg(jsonb_build_object(
            'verdict', h.contract_verdict,
            'comment', h.comment,
            'createdAt', h.created_at,
            'createdBy', h.created_by,
            'createdByName', COALESCE(NULLIF(u.name, ''), u.username)
        ) ORDER BY h.created_at DESC, h.id DESC)
        FROM suspicious_contract_verdict_history h
        INNER JOIN users u ON u.id = h.created_by
        WHERE h.contract_id = c.id
    ), '[]'::jsonb)::text, 'UTF8') AS verdict_history,
    convert_to(COALESCE((
        SELECT jsonb_agg(jsonb_build_object(
            'indicatorId', latest.indicator_id,
            'verdict', latest.indicator_verdict,
            'precision', COALESCE(iw.precision, 0)
        ) ORDER BY latest.indicator_id)
        FROM (
            SELECT DISTINCT ON (f.indicator_id) f.indicator_id,
                COALESCE(f.indicator_verdict, '') AS indicator_verdict
            FROM indicator_feedback f
            WHERE f.contract_id = c.id
            ORDER BY f.indicator_id, f.created_at DESC, f.id DESC
        ) latest
        LEFT JOIN indicator_weights iw ON iw.indicator_id = latest.indicator_id
    ), '[]'::jsonb)::text, 'UTF8') AS indicator_feedback
FROM contracts c
INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
WHERE CASE WHEN sqlc.arg(use_preventive)::bool
        THEN c.ref_contract_status_id = ANY(sqlc.arg(preventive_status_ids)::bigint[])
        ELSE c.ref_contract_status_id <> ALL(sqlc.arg(final_status_ids)::bigint[])
    END
    AND (NOT sqlc.arg(use_status_filter)::bool OR c.ref_contract_status_id = ANY(sqlc.arg(status_ids)::bigint[]))
    AND (NOT sqlc.arg(use_allowed_regions)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
    AND (sqlc.narg(contract_id)::bigint IS NULL OR c.id = sqlc.narg(contract_id)::bigint)
    AND (sqlc.narg(region_id)::bigint IS NULL OR c.region_id = sqlc.narg(region_id)::bigint)
    AND (sqlc.narg(from_date)::timestamptz IS NULL OR COALESCE(c.last_update_date, c.crdate) >= sqlc.narg(from_date)::timestamptz)
    AND (sqlc.narg(to_date)::timestamptz IS NULL OR COALESCE(c.last_update_date, c.crdate) <= sqlc.narg(to_date)::timestamptz)
    AND (sqlc.narg(min_score)::int IS NULL OR scs.score >= sqlc.narg(min_score)::int)
    AND (sqlc.narg(risk_level)::text IS NULL OR scs.risk_level = sqlc.narg(risk_level)::text)
    AND (sqlc.narg(customer_bin)::text IS NULL OR c.customer_bin = sqlc.narg(customer_bin)::text)
    AND (sqlc.narg(supplier_bin)::text IS NULL OR c.supplier_bin = sqlc.narg(supplier_bin)::text)
    AND (sqlc.narg(fakt_trade_method)::text IS NULL OR COALESCE(c.fakt_trade_name, '') = sqlc.narg(fakt_trade_method)::text)
ORDER BY
    CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND sqlc.arg(sort_ascending)::bool THEN COALESCE(c.last_update_date, c.crdate) END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'lastUpdateDate' AND NOT sqlc.arg(sort_ascending)::bool THEN COALESCE(c.last_update_date, c.crdate) END DESC,
    CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND sqlc.arg(sort_ascending)::bool THEN c.contract_sum END ASC,
    CASE WHEN sqlc.arg(sort_by)::text = 'contractSum' AND NOT sqlc.arg(sort_ascending)::bool THEN c.contract_sum END DESC,
    CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND sqlc.arg(sort_ascending)::bool THEN scs.score END ASC,
    CASE WHEN sqlc.arg(sort_by)::text NOT IN ('lastUpdateDate', 'contractSum') AND NOT sqlc.arg(sort_ascending)::bool THEN scs.score END DESC,
    COALESCE(c.last_update_date, c.crdate) DESC
LIMIT sqlc.arg(limit_count)::int
OFFSET sqlc.arg(offset_count)::int;
