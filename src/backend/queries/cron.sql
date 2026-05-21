-- name: TryAdvisoryLock :one
SELECT pg_try_advisory_lock($1);

-- name: ReleaseAdvisoryLock :one
SELECT pg_advisory_unlock($1);

-- name: TryAdvisoryXactLock :one
SELECT pg_try_advisory_xact_lock($1);
