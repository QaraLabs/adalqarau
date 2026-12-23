-- name: CreateRefEnstruRegistry :one
INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
VALUES (sqlc.arg('ref_enstru_code'), NOW(), NOW())
RETURNING id, ref_enstru_code, created_at, updated_at;

-- ListRefEnstruCodes returns the registered codes, the one whose prices were
-- collected longest ago first.
-- name: ListRefEnstruCodes :many
SELECT ref_enstru_code, updated_at AS collected_at
FROM ref_enstru_registry
ORDER BY updated_at, ref_enstru_code;

-- name: MarkRefEnstruCollected :exec
UPDATE ref_enstru_registry
SET updated_at = NOW()
WHERE ref_enstru_code = sqlc.arg('ref_enstru_code');
