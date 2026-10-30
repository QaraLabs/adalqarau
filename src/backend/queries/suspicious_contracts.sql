-- name: ListSuspiciousIndicatorWeights :many
SELECT
    indicator_id,
    base_weight,
    learned_weight,
    updated_at
FROM indicator_weights;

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
