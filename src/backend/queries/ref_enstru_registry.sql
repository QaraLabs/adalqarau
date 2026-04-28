-- name: CreateRefEnstruRegistry :one
INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
VALUES ($1, NOW(), NOW())
RETURNING id, ref_enstru_code, created_at, updated_at;

-- name: RefEnstruRegistryExists :one
SELECT EXISTS (
    SELECT 1
    FROM ref_enstru_registry
    WHERE ref_enstru_code = $1
);

-- name: ListRefEnstruRegistryBatch :many
SELECT id, ref_enstru_code, created_at, updated_at
FROM ref_enstru_registry
WHERE id > $1
ORDER BY id ASC
LIMIT $2;
