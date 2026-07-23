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

-- name: InsertSuspiciousIndicatorFeedbackBatch :exec
WITH guard AS (
    SELECT e2e_begin_mutation(sqlc.narg(e2e_run_id)::text::uuid) AS e2e_actor_id
)
INSERT INTO indicator_feedback (
    contract_id, indicator_id, contract_verdict, indicator_verdict, created_at, created_by,
    e2e_run_id, e2e_actor_id
)
SELECT
    sqlc.arg(contract_id)::bigint,
    ids.indicator_id,
    sqlc.arg(contract_verdict)::text,
    verdicts.indicator_verdict,
    sqlc.arg(created_at)::timestamptz,
    sqlc.arg(created_by)::bigint,
    sqlc.narg(e2e_run_id)::text::uuid,
    guard.e2e_actor_id
FROM guard
CROSS JOIN UNNEST(sqlc.arg(indicator_ids)::text[]) WITH ORDINALITY AS ids(indicator_id, position)
INNER JOIN UNNEST(sqlc.arg(indicator_verdicts)::text[]) WITH ORDINALITY AS verdicts(indicator_verdict, position)
    USING (position);

-- name: GetSuspiciousContractScoresLastUpdated :one
SELECT MAX(calculated_at)::timestamptz FROM suspicious_contract_scores;

-- name: RequestSuspiciousRecalculation :exec
INSERT INTO suspicious_recalculation_state (
	singleton,
	requested_generation,
	processed_generation,
	updated_at
)
VALUES (TRUE, 1, 0, NOW())
ON CONFLICT (singleton) DO UPDATE
SET requested_generation = suspicious_recalculation_state.requested_generation + 1,
	updated_at = NOW();

-- name: GetSuspiciousRecalculationGeneration :one
SELECT requested_generation
FROM suspicious_recalculation_state
WHERE singleton = TRUE;

-- name: CompleteSuspiciousRecalculationGeneration :exec
UPDATE suspicious_recalculation_state
SET processed_generation = GREATEST(processed_generation, sqlc.arg('generation')::bigint),
	updated_at = NOW()
WHERE singleton = TRUE
	AND requested_generation >= sqlc.arg('generation')::bigint;

-- name: ListSuspiciousScoreHistory :many
SELECT sch.score, sch.risk_level, sch.calculated_at
FROM suspicious_contract_score_history sch
INNER JOIN contracts c ON c.id = sch.contract_id
WHERE sch.contract_id = sqlc.arg(contract_id)::bigint
    AND (NOT sqlc.arg(use_region_filter)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
    AND (sqlc.narg(from_date)::timestamptz IS NULL OR sch.calculated_at >= sqlc.narg(from_date)::timestamptz)
    AND (sqlc.narg(to_date)::timestamptz IS NULL OR sch.calculated_at < sqlc.narg(to_date)::timestamptz)
ORDER BY sch.calculated_at DESC, sch.id DESC
LIMIT sqlc.arg(limit_count)::int;

-- name: ListSuspiciousContracts :many
WITH filtered_candidates AS MATERIALIZED (
    SELECT
        c.id,
        COALESCE(c.contract_sum, 0)::double precision AS contract_sum,
        COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date,
        scs.score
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
        AND (sqlc.narg(to_date)::timestamptz IS NULL OR COALESCE(c.last_update_date, c.crdate) < sqlc.narg(to_date)::timestamptz)
        AND (sqlc.narg(min_score)::int IS NULL OR scs.score >= sqlc.narg(min_score)::int)
        AND (sqlc.narg(risk_level)::text IS NULL OR scs.risk_level = sqlc.narg(risk_level)::text)
        AND (sqlc.narg(customer_bin)::text IS NULL OR c.customer_bin = sqlc.narg(customer_bin)::text)
        AND (sqlc.narg(supplier_bin)::text IS NULL OR c.supplier_bin = sqlc.narg(supplier_bin)::text)
        AND (sqlc.narg(fakt_trade_method)::text IS NULL OR COALESCE(c.fakt_trade_name, '') = sqlc.narg(fakt_trade_method)::text)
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
    INNER JOIN suspicious_contract_scores scs ON scs.contract_id = page_ids.id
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
), verdict_history_rows AS MATERIALIZED (
    SELECT
        page_contract.id AS contract_id,
        limited.contract_verdict,
        limited.comment,
        limited.created_at,
        limited.created_by,
        limited.created_by_name,
        limited.history_position
    FROM candidate_page page_contract
    INNER JOIN LATERAL (
        SELECT
            h.contract_verdict,
            h.comment,
            h.created_at,
            h.created_by,
            COALESCE(NULLIF(u.name, ''), u.username) AS created_by_name,
            ROW_NUMBER() OVER (ORDER BY h.created_at DESC, h.id DESC) AS history_position
        FROM suspicious_contract_verdict_history h
        INNER JOIN users u ON u.id = h.created_by
        WHERE h.contract_id = page_contract.id
        ORDER BY h.created_at DESC, h.id DESC
        LIMIT 501
    ) limited ON TRUE
), verdict_history AS (
    SELECT
        h.contract_id,
        jsonb_agg(jsonb_build_object(
            'verdict', h.contract_verdict,
            'comment', h.comment,
            'createdAt', h.created_at,
            'createdBy', h.created_by,
            'createdByName', h.created_by_name
        ) ORDER BY h.history_position)
            FILTER (WHERE h.history_position <= 500) AS history,
        COUNT(*) > 500 AS history_overflow
    FROM verdict_history_rows h
    GROUP BY h.contract_id
), indicator_feedback_rows AS MATERIALIZED (
    SELECT
        page_contract.id AS contract_id,
        limited.indicator_id,
        limited.indicator_verdict
    FROM candidate_page page_contract
    INNER JOIN LATERAL (
        SELECT latest.indicator_id, latest.indicator_verdict
        FROM (
            SELECT DISTINCT ON (f.indicator_id)
                f.indicator_id,
                COALESCE(f.indicator_verdict, '') AS indicator_verdict
            FROM indicator_feedback f
            WHERE f.contract_id = page_contract.id
            ORDER BY f.indicator_id, f.created_at DESC, f.id DESC
        ) latest
        ORDER BY latest.indicator_id
        LIMIT 501
    ) limited ON TRUE
), indicator_feedback_payload AS (
    SELECT
        ranked.contract_id,
        jsonb_agg(jsonb_build_object(
            'indicatorId', ranked.indicator_id,
            'verdict', ranked.indicator_verdict,
            'precision', COALESCE(iw.precision, 0)
        ) ORDER BY ranked.indicator_id)
            FILTER (WHERE ranked.feedback_position <= 500) AS feedback,
        COUNT(*) > 500 AS feedback_overflow
    FROM (
        SELECT
            indicator_feedback_rows.*,
            ROW_NUMBER() OVER (
                PARTITION BY indicator_feedback_rows.contract_id
                ORDER BY indicator_feedback_rows.indicator_id
            ) AS feedback_position
        FROM indicator_feedback_rows
    ) ranked
    LEFT JOIN indicator_weights iw ON iw.indicator_id = ranked.indicator_id
    GROUP BY ranked.contract_id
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
    page_contract.factor_breakdown,
    COALESCE(scv.contract_verdict, sqlc.arg(in_review_verdict)::text)::text AS contract_verdict,
    COALESCE(scv.comment, '')::text AS verdict_comment,
    scv.updated_at AS verdict_updated_at,
    COALESCE(scv.updated_by, 0)::bigint AS verdict_updated_by,
    COALESCE(NULLIF(verdict_user.name, ''), verdict_user.username, '')::text AS verdict_updated_by_name,
    convert_to(COALESCE(verdict_history.history, '[]'::jsonb)::text, 'UTF8') AS verdict_history,
    COALESCE(verdict_history.history_overflow, FALSE)::boolean AS verdict_history_overflow,
    convert_to(COALESCE(indicator_feedback_payload.feedback, '[]'::jsonb)::text, 'UTF8') AS indicator_feedback,
	COALESCE(indicator_feedback_payload.feedback_overflow, FALSE)::boolean AS indicator_feedback_overflow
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
LEFT JOIN suspicious_contract_verdicts scv ON scv.contract_id = page_contract.id
LEFT JOIN users verdict_user ON verdict_user.id = scv.updated_by
LEFT JOIN verdict_history ON verdict_history.contract_id = page_contract.id
LEFT JOIN indicator_feedback_payload ON indicator_feedback_payload.contract_id = page_contract.id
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
    COALESCE(hydrated.contract_verdict, sqlc.arg(in_review_verdict)::text)::text AS contract_verdict,
    COALESCE(hydrated.verdict_comment, '')::text AS verdict_comment,
    hydrated.verdict_updated_at,
    COALESCE(hydrated.verdict_updated_by, 0)::bigint AS verdict_updated_by,
    COALESCE(hydrated.verdict_updated_by_name, '')::text AS verdict_updated_by_name,
    COALESCE(hydrated.verdict_history, convert_to('[]', 'UTF8')) AS verdict_history,
    COALESCE(hydrated.verdict_history_overflow, FALSE)::boolean AS verdict_history_overflow,
    COALESCE(hydrated.indicator_feedback, convert_to('[]', 'UTF8')) AS indicator_feedback,
    COALESCE(hydrated.indicator_feedback_overflow, FALSE)::boolean AS indicator_feedback_overflow,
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
        AND (NOT sqlc.arg(use_allowed_regions)::bool OR c.region_id = ANY(sqlc.arg(allowed_region_ids)::bigint[]))
)::bool;

-- name: ListSuspiciousContractsExportBatch :many
WITH cursor AS (
    SELECT scs.score, COALESCE(c.last_update_date, c.crdate, NOW()) AS last_update_date, c.id
    FROM contracts c
    INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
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
INNER JOIN suspicious_contract_scores scs ON scs.contract_id = c.id
WHERE (sqlc.arg('after_id')::bigint = 0 OR
       scs.score < (SELECT score FROM cursor) OR
       (scs.score = (SELECT score FROM cursor) AND COALESCE(c.last_update_date, c.crdate, NOW()) < (SELECT last_update_date FROM cursor)) OR
       (scs.score = (SELECT score FROM cursor) AND COALESCE(c.last_update_date, c.crdate, NOW()) = (SELECT last_update_date FROM cursor) AND c.id > (SELECT id FROM cursor)))
    AND CASE WHEN sqlc.arg('use_preventive')::bool
        THEN c.ref_contract_status_id = ANY(sqlc.arg('preventive_status_ids')::bigint[])
        ELSE c.ref_contract_status_id <> ALL(sqlc.arg('final_status_ids')::bigint[])
    END
    AND (NOT sqlc.arg('use_allowed_regions')::bool OR c.region_id = ANY(sqlc.arg('allowed_region_ids')::bigint[]))
ORDER BY scs.score DESC, COALESCE(c.last_update_date, c.crdate, NOW()) DESC, c.id ASC
LIMIT sqlc.arg('limit_count');
