-- name: CreateRefEnstruRegistry :exec
INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
VALUES (sqlc.arg('ref_enstru_code'), NOW(), NOW());

-- ListRefEnstruCodes returns the registered codes, the one whose prices were
-- collected or attempted longest ago first. A code that keeps failing takes
-- its turn like any other instead of staying first; collected_at tells only of
-- collections.
-- name: ListRefEnstruCodes :many
SELECT ref_enstru_code, updated_at AS collected_at
FROM ref_enstru_registry
ORDER BY GREATEST(updated_at, attempted_at), ref_enstru_code;

-- name: MarkRefEnstruAttempted :exec
UPDATE ref_enstru_registry
SET attempted_at = NOW()
WHERE ref_enstru_code = sqlc.arg('ref_enstru_code');

-- name: MarkRefEnstruCollected :exec
UPDATE ref_enstru_registry
SET updated_at = NOW()
WHERE ref_enstru_code = sqlc.arg('ref_enstru_code');
