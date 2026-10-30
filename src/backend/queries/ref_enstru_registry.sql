-- name: CreateRefEnstruRegistry :one
INSERT INTO ref_enstru_registry (ref_enstru_code, created_at, updated_at)
VALUES (sqlc.arg('ref_enstru_code'), NOW(), NOW())
RETURNING id, ref_enstru_code, created_at, updated_at;

-- name: ListRefEnstruCodes :many
SELECT ref_enstru_code FROM ref_enstru_registry;
