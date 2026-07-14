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

-- name: DeleteExpiredCacheBatch :execrows
DELETE FROM cache
WHERE ctid IN (
    SELECT ctid
    FROM cache
    WHERE expires_at < NOW()
    ORDER BY expires_at
    LIMIT sqlc.arg('batch_size')
);

-- name: DeleteExpiredIndicatorResponseCacheBatch :execrows
DELETE FROM indicator_response_cache
WHERE ctid IN (
    SELECT ctid
    FROM indicator_response_cache
    WHERE expires_at < NOW()
    ORDER BY expires_at
    LIMIT sqlc.arg('batch_size')
);

-- name: SetTransactionReadCommitted :exec
SET TRANSACTION ISOLATION LEVEL READ COMMITTED;
