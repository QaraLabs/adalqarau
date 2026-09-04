-- name: CompareOWSJournalContracts :one
WITH journal_events AS (
    SELECT ids.contract_id, times.action_time, deletions.deleted
    FROM unnest(sqlc.arg('contract_ids')::bigint[]) WITH ORDINALITY AS ids(contract_id, ordinal)
    JOIN unnest(sqlc.arg('action_times')::timestamptz[]) WITH ORDINALITY AS times(action_time, ordinal)
        USING (ordinal)
    JOIN unnest(sqlc.arg('deleted')::boolean[]) WITH ORDINALITY AS deletions(deleted, ordinal)
        USING (ordinal)
)
SELECT
    COUNT(*) FILTER (WHERE NOT event.deleted)::bigint AS updated_contracts,
    COUNT(*) FILTER (WHERE event.deleted)::bigint AS deleted_contracts,
    COUNT(*) FILTER (
        WHERE NOT event.deleted
          AND contract.id IS NOT NULL
          AND contract.deleted = 0
          AND contract.last_update_date >= event.action_time
    )::bigint AS current_contracts,
    COUNT(*) FILTER (
        WHERE NOT event.deleted
          AND contract.id IS NOT NULL
          AND (
              contract.deleted <> 0
              OR contract.last_update_date IS NULL
              OR contract.last_update_date < event.action_time
          )
    )::bigint AS stale_contracts,
    COUNT(*) FILTER (WHERE NOT event.deleted AND contract.id IS NULL)::bigint AS missing_contracts,
    COUNT(*) FILTER (WHERE event.deleted AND contract.id IS NOT NULL AND contract.deleted = 0)::bigint AS unreconciled_deletions
FROM journal_events event
LEFT JOIN contracts contract ON contract.id = event.contract_id;

-- name: UpsertOWSJournalShadowDaily :exec
INSERT INTO ows_journal_shadow_daily (
    observed_date, fetched_at, pages, events, contract_events, invalid_contract_events,
    updated_contracts, deleted_contracts, current_contracts, stale_contracts,
    missing_contracts, unreconciled_deletions, network_retries, timeout_retries,
    rate_limit_retries, server_retries, decode_retries
) VALUES (
    sqlc.arg('observed_date'), NOW(), sqlc.arg('pages'), sqlc.arg('events'),
    sqlc.arg('contract_events'), sqlc.arg('invalid_contract_events'),
    sqlc.arg('updated_contracts'), sqlc.arg('deleted_contracts'),
    sqlc.arg('current_contracts'), sqlc.arg('stale_contracts'),
    sqlc.arg('missing_contracts'), sqlc.arg('unreconciled_deletions'),
    sqlc.arg('network_retries'), sqlc.arg('timeout_retries'),
    sqlc.arg('rate_limit_retries'), sqlc.arg('server_retries'),
    sqlc.arg('decode_retries')
)
ON CONFLICT (observed_date) DO UPDATE SET
    fetched_at = EXCLUDED.fetched_at,
    pages = EXCLUDED.pages,
    events = EXCLUDED.events,
    contract_events = EXCLUDED.contract_events,
    invalid_contract_events = EXCLUDED.invalid_contract_events,
    updated_contracts = EXCLUDED.updated_contracts,
    deleted_contracts = EXCLUDED.deleted_contracts,
    current_contracts = EXCLUDED.current_contracts,
    stale_contracts = EXCLUDED.stale_contracts,
    missing_contracts = EXCLUDED.missing_contracts,
    unreconciled_deletions = EXCLUDED.unreconciled_deletions,
    network_retries = EXCLUDED.network_retries,
    timeout_retries = EXCLUDED.timeout_retries,
    rate_limit_retries = EXCLUDED.rate_limit_retries,
    server_retries = EXCLUDED.server_retries,
    decode_retries = EXCLUDED.decode_retries;

-- name: DeleteExpiredOWSJournalShadowDaily :execrows
DELETE FROM ows_journal_shadow_daily
WHERE observed_date < CURRENT_DATE - sqlc.arg('retention_days')::integer;
