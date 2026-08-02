-- name: CreateClickHouseGeneration :one
INSERT INTO clickhouse_generations (id, module, source_manifest_sha256)
VALUES (
    sqlc.arg(generation_id)::uuid,
    sqlc.arg(module)::text,
    sqlc.arg(source_manifest_sha256)::text
)
ON CONFLICT (id) DO UPDATE
SET source_manifest_sha256 = EXCLUDED.source_manifest_sha256
WHERE clickhouse_generations.module = EXCLUDED.module
  AND clickhouse_generations.source_manifest_sha256 = EXCLUDED.source_manifest_sha256
RETURNING id::text;

-- name: MarkClickHouseGenerationReady :execrows
UPDATE clickhouse_generations
SET status = 'ready',
    manifest_sha256 = sqlc.arg(manifest_sha256)::text,
    manifest = sqlc.arg(manifest)::jsonb,
    total_rows = sqlc.arg(total_rows)::bigint,
    last_error = NULL,
    ready_at = NOW()
WHERE id = sqlc.arg(generation_id)::uuid
  AND status = 'loading';

-- name: MarkClickHouseGenerationFailed :execrows
UPDATE clickhouse_generations
SET status = 'failed',
    last_error = sqlc.arg(last_error)::text
WHERE id = sqlc.arg(generation_id)::uuid
  AND status = 'loading';

-- name: ActivateClickHouseGeneration :execrows
INSERT INTO clickhouse_module_routes (module, backend, generation_id)
SELECT generation.module, 'clickhouse', generation.id
FROM clickhouse_generations generation
WHERE generation.module = sqlc.arg(module)::text
  AND generation.id = sqlc.arg(generation_id)::uuid
  AND generation.status = 'ready'
ON CONFLICT (module) DO UPDATE
SET backend = EXCLUDED.backend,
    generation_id = EXCLUDED.generation_id,
    updated_at = NOW();

-- name: ShadowClickHouseGeneration :execrows
INSERT INTO clickhouse_module_routes (module, backend, generation_id)
SELECT generation.module, 'shadow', generation.id
FROM clickhouse_generations generation
WHERE generation.module = sqlc.arg(module)::text
  AND generation.id = sqlc.arg(generation_id)::uuid
  AND generation.status = 'ready'
ON CONFLICT (module) DO UPDATE
SET backend = EXCLUDED.backend,
    generation_id = EXCLUDED.generation_id,
    updated_at = NOW();

-- name: RollbackClickHouseModuleToPostgres :exec
INSERT INTO clickhouse_module_routes (module, backend, generation_id)
VALUES (sqlc.arg(module)::text, 'postgres', NULL)
ON CONFLICT (module) DO UPDATE
SET backend = EXCLUDED.backend,
    generation_id = NULL,
    updated_at = NOW();

-- name: GetClickHouseModuleRoute :one
SELECT backend, COALESCE(generation_id::text, '')::text AS generation_id
FROM clickhouse_module_routes
WHERE module = sqlc.arg(module)::text;
