-- name: GetIndicatorResponseCache :one
SELECT
    cache_key,
    indicator,
    endpoint,
    request_hash,
    request,
    response,
    expires_at,
    created_at,
    updated_at
FROM indicator_response_cache
WHERE cache_key = sqlc.arg('cache_key')
    AND expires_at > NOW();

-- name: UpsertIndicatorResponseCache :exec
INSERT INTO indicator_response_cache (
    cache_key,
    indicator,
    endpoint,
    request_hash,
    request,
    response,
    expires_at
)
VALUES (
    sqlc.arg('cache_key'),
    sqlc.arg('indicator'),
    sqlc.arg('endpoint'),
    sqlc.arg('request_hash'),
    convert_from(sqlc.arg('request')::bytea, 'UTF8')::jsonb,
    convert_from(sqlc.arg('response')::bytea, 'UTF8')::jsonb,
    sqlc.arg('expires_at')
)
ON CONFLICT (indicator, endpoint, request_hash) DO UPDATE
SET
    cache_key = EXCLUDED.cache_key,
    request = EXCLUDED.request,
    response = EXCLUDED.response,
    expires_at = EXCLUDED.expires_at,
    updated_at = NOW();

-- name: DeleteIndicatorResponseCacheByIndicator :exec
DELETE FROM indicator_response_cache
WHERE indicator = sqlc.arg('indicator');

-- name: DeleteIndicatorResponseCacheByIndicators :exec
DELETE FROM indicator_response_cache
WHERE indicator = ANY(sqlc.arg('indicators')::text[]);

-- name: CleanupExpiredIndicatorResponseCache :exec
DELETE FROM indicator_response_cache
WHERE expires_at < NOW();
