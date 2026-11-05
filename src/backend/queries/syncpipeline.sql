-- name: EnsureArchivalContractSyncYears :exec
INSERT INTO archival_contract_sync_progress (fin_year)
SELECT gen_year
FROM generate_series(sqlc.arg('start_year')::int, sqlc.arg('end_year')::int) AS gen_year
ON CONFLICT (fin_year) DO NOTHING;

-- name: ListIncompleteArchivalContractSyncYears :many
SELECT fin_year
FROM archival_contract_sync_progress
WHERE completed_at IS NULL
ORDER BY fin_year;

-- name: GetArchivalContractSyncProgress :one
SELECT cursor_after, completed_at
FROM archival_contract_sync_progress
WHERE fin_year = sqlc.arg('fin_year');

-- name: SaveArchivalContractSyncProgress :exec
UPDATE archival_contract_sync_progress
SET cursor_after = sqlc.arg('cursor_after'),
    contracts_synced = contracts_synced + sqlc.arg('contracts_synced')::bigint,
    updated_at = NOW()
WHERE fin_year = sqlc.arg('fin_year')
    AND completed_at IS NULL;

-- name: CompleteArchivalContractSyncYear :exec
UPDATE archival_contract_sync_progress
SET completed_at = NOW(), updated_at = NOW()
WHERE fin_year = sqlc.arg('fin_year')
    AND completed_at IS NULL;
