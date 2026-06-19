-- name: ListServiceConfig :many
SELECT key, value, value_type, description, updated_at
FROM service_config;

-- name: GetServiceConfigByKey :one
SELECT key, value, value_type, description, updated_at
FROM service_config
WHERE key = sqlc.arg('key');

-- name: UpsertServiceConfig :exec
INSERT INTO service_config (key, value, value_type, description, updated_at)
VALUES (sqlc.arg('key'), sqlc.arg('value'), sqlc.arg('value_type'), sqlc.arg('description'), CURRENT_TIMESTAMP)
ON CONFLICT (key) DO UPDATE SET
    value = EXCLUDED.value,
    value_type = EXCLUDED.value_type,
    description = EXCLUDED.description,
    updated_at = CURRENT_TIMESTAMP;
