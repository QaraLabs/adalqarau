-- name: DeleteExpiredCacheBatch :execrows
DELETE FROM cache
WHERE ctid IN (
    SELECT ctid
    FROM cache
    WHERE expires_at < NOW()
    ORDER BY expires_at
    LIMIT sqlc.arg('batch_size')
);

-- name: SetTransactionReadCommitted :exec
SET TRANSACTION ISOLATION LEVEL READ COMMITTED;
