-- name: ListSuspiciousRecalcCandidates :many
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
VALUES ('suspicious_contracts', 1)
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
    COUNT(*) FILTER (WHERE indicator_verdict = 'CONFIRMED')::int AS confirmed_count,
    COUNT(*) FILTER (WHERE indicator_verdict = 'IRRELEVANT')::int AS irrelevant_count,
    COUNT(*) FILTER (WHERE indicator_verdict IS NOT NULL)::int AS feedback_count,
    COUNT(DISTINCT created_by)::int AS distinct_users
FROM indicator_feedback
GROUP BY indicator_id;

-- name: CountSuspiciousFinalVerdicts :one
SELECT COUNT(*)::int
FROM suspicious_contract_verdicts
WHERE contract_verdict IN ('DONE', 'CANCELLED', 'RESOLVED', 'DISMISSED');

-- name: ListSuspiciousLogisticSamples :many
WITH latest_feedback AS (
    SELECT DISTINCT ON (f.contract_id, f.indicator_id)
        f.contract_id,
        f.indicator_id,
        COALESCE(f.indicator_verdict, '') AS indicator_verdict
    FROM indicator_feedback f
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
WHERE v.contract_verdict IN ('DONE', 'CANCELLED', 'RESOLVED', 'DISMISSED')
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
