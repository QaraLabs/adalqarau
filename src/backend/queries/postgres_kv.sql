-- name: SetKV :exec
INSERT INTO app_kv_store (kv_key, kv_value, expires_at, updated_at)
VALUES ($1, $2, $3, NOW())
ON CONFLICT (kv_key) DO UPDATE SET
    kv_value = EXCLUDED.kv_value,
    expires_at = EXCLUDED.expires_at,
    updated_at = NOW();

-- name: GetKV :one
SELECT kv_value
FROM app_kv_store
WHERE kv_key = $1 AND expires_at > NOW()
LIMIT 1;

-- name: DeleteKV :exec
DELETE FROM app_kv_store WHERE kv_key = $1;

-- name: DeleteKVPattern :exec
DELETE FROM app_kv_store WHERE kv_key LIKE $1;

-- name: CheckKVHealth :one
SELECT 1::int AS marker;
