-- +goose Up
CREATE TABLE clickhouse_generations (
    id UUID PRIMARY KEY,
    module TEXT NOT NULL,
    status TEXT NOT NULL DEFAULT 'loading',
    source_manifest_sha256 TEXT NOT NULL,
    manifest_sha256 TEXT,
    manifest JSONB,
    total_rows BIGINT,
    last_error TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    ready_at TIMESTAMPTZ,
    CONSTRAINT clickhouse_generations_module_id_key UNIQUE (module, id),
    CONSTRAINT clickhouse_generations_status_check
        CHECK (status IN ('loading', 'ready', 'failed')),
    CONSTRAINT clickhouse_generations_source_hash_check
        CHECK (source_manifest_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT clickhouse_generations_manifest_hash_check
        CHECK (manifest_sha256 IS NULL OR manifest_sha256 ~ '^[0-9a-f]{64}$'),
    CONSTRAINT clickhouse_generations_total_rows_check
        CHECK (total_rows IS NULL OR total_rows >= 0),
    CONSTRAINT clickhouse_generations_ready_fields_check CHECK (
        status <> 'ready'
        OR (
            manifest_sha256 IS NOT NULL
            AND manifest IS NOT NULL
            AND total_rows IS NOT NULL
            AND ready_at IS NOT NULL
            AND last_error IS NULL
        )
    )
);

CREATE TABLE clickhouse_module_routes (
    module TEXT PRIMARY KEY,
    backend TEXT NOT NULL DEFAULT 'postgres',
    generation_id UUID,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT clickhouse_module_routes_backend_check
        CHECK (backend IN ('postgres', 'shadow', 'clickhouse')),
    CONSTRAINT clickhouse_module_routes_generation_check CHECK (
        (backend = 'postgres' AND generation_id IS NULL)
        OR (backend IN ('shadow', 'clickhouse') AND generation_id IS NOT NULL)
    ),
    CONSTRAINT clickhouse_module_routes_generation_fkey
        FOREIGN KEY (module, generation_id)
        REFERENCES clickhouse_generations(module, id)
        ON DELETE RESTRICT
);

-- +goose Down
-- Intentionally irreversible: generation manifests are publication audit data.
SELECT 1;
