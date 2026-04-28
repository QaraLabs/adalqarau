-- name: ListServiceConfig :many
SELECT key, value, value_type, description, updated_at
FROM service_config;

-- name: GetServiceConfigByKey :one
SELECT key, value, value_type, description, updated_at
FROM service_config
WHERE key = $1;

-- name: UpsertServiceConfig :exec
INSERT INTO service_config (key, value, value_type, description, updated_at)
VALUES ($1, $2, $3, $4, CURRENT_TIMESTAMP)
ON CONFLICT (key) DO UPDATE SET
    value = EXCLUDED.value,
    value_type = EXCLUDED.value_type,
    description = EXCLUDED.description,
    updated_at = CURRENT_TIMESTAMP;
