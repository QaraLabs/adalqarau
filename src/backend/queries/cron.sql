-- name: TryAdvisoryLock :one
SELECT pg_try_advisory_lock(sqlc.arg('lock_id'));

-- name: ReleaseAdvisoryLock :one
SELECT pg_advisory_unlock(sqlc.arg('lock_id'));

-- name: TryAdvisoryXactLock :one
SELECT pg_try_advisory_xact_lock(sqlc.arg('lock_id'));

-- name: IsAdvisoryLockHeld :one
SELECT COUNT(*) > 0
FROM pg_catalog.pg_locks
WHERE locktype = 'advisory'
  AND classid = (sqlc.arg('lock_id') >> 32)::int
  AND objid = (sqlc.arg('lock_id') & 4294967295)::int;

-- name: CleanupExpiredCache :exec
DELETE FROM cache WHERE expires_at < now();
