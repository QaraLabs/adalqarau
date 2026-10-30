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
