-- name: ListRegions :many
SELECT region_id, values
FROM regions;

-- name: GetLastSyncTime :one
SELECT last_sync_time
FROM cron_info
WHERE entity_type = sqlc.arg('entity_type');

-- name: UpsertLastSyncTime :exec
INSERT INTO cron_info (entity_type, last_sync_time)
VALUES (sqlc.arg('entity_type'), sqlc.arg('last_sync_time'))
ON CONFLICT (entity_type) DO UPDATE
SET last_sync_time = sqlc.arg('last_sync_time');

