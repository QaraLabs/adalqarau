-- name: CreateRefEnstruRegistry :one
INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
VALUES (sqlc.arg('ref_enstru_code'), NOW(), NOW())
RETURNING id, ref_enstru_code, created_at, updated_at;

-- name: RefEnstruRegistryExists :one
SELECT EXISTS (
    SELECT 1
    FROM ref_enstru_registry
    WHERE ref_enstru_code = sqlc.arg('ref_enstru_code')
);

-- name: ListRefEnstruRegistryBatch :many
SELECT id, ref_enstru_code, created_at, updated_at
FROM ref_enstru_registry
WHERE id > sqlc.arg('last_id')
ORDER BY id ASC
LIMIT sqlc.arg('limit_count');
