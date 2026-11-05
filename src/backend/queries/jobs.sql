-- name: UpsertOperationalProcessHeartbeat :exec
INSERT INTO operational_process_heartbeats (process_name, instance_id, heartbeat_at)
VALUES (sqlc.arg('process_name'), sqlc.arg('instance_id'), NOW())
ON CONFLICT (process_name) DO UPDATE
SET instance_id = EXCLUDED.instance_id, heartbeat_at = EXCLUDED.heartbeat_at;

-- name: CountFreshOperationalProcessHeartbeats :one
SELECT COUNT(*)::int AS total,
    COUNT(*) FILTER (
        WHERE heartbeat_at >= NOW() - make_interval(secs => sqlc.arg('max_age_seconds')::int)
    )::int AS fresh
FROM operational_process_heartbeats
WHERE process_name = ANY(sqlc.arg('process_names')::text[]);

-- name: BumpIngestionGeneration :exec
UPDATE ingestion_generation
SET generation = generation + 1, updated_at = NOW()
WHERE singleton;

-- name: GetAnalysisInputState :one
SELECT
    (SELECT generation FROM ingestion_generation WHERE singleton)::bigint AS generation,
    COALESCE((
        SELECT md5(string_agg(key || '=' || value, ';' ORDER BY key))
        FROM service_config
    ), '')::text AS config_hash;
