#!/usr/bin/env bash
set -euo pipefail

compose_file=${1:?compose file is required}
project_directory=${2:?compose project directory is required}
filesystem_host_path=${3:?host filesystem path is required}
recorded_peak_wal_delta_bytes=${4:?recorded 15-minute peak WAL delta bytes are required}
configured_reserve_bytes=${5:?configured reserve bytes are required}
migration_directory=${6:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)/src/backend/migrations}

for value_name in recorded_peak_wal_delta_bytes configured_reserve_bytes; do
  value=${!value_name}
  if [[ ! "$value" =~ ^[1-9][0-9]*$ ]] || [ "${#value}" -gt 18 ]; then
    echo "$value_name must be a positive bounded integer" >&2
    exit 64
  fi
done
if [ ! -d "$filesystem_host_path" ]; then
  echo "host filesystem path does not exist" >&2
  exit 1
fi
if [ ! -d "$migration_directory" ]; then
  echo "migration directory does not exist" >&2
  exit 1
fi

expected_versions=()
while IFS= read -r migration_file; do
  migration_name=$(basename "$migration_file")
  if [[ ! "$migration_name" =~ ^([0-9]{14})_[A-Za-z0-9_-]+\.sql$ ]]; then
    echo "migration filename is invalid: $migration_name" >&2
    exit 1
  fi
  expected_versions+=("${BASH_REMATCH[1]}")
done < <(find "$migration_directory" -maxdepth 1 -type f -name '*.sql' -print | LC_ALL=C sort)
if [ "${#expected_versions[@]}" -eq 0 ] || [ "${expected_versions[0]}" != 20260723120000 ]; then
  echo "migration history must begin with baseline 20260723120000" >&2
  exit 1
fi
for ((index = 1; index < ${#expected_versions[@]}; index++)); do
  if [ "${expected_versions[index]}" -le "${expected_versions[index - 1]}" ]; then
    echo "migration versions must be unique and strictly increasing" >&2
    exit 1
  fi
done
expected_versions_csv=$(IFS=,; echo "${expected_versions[*]}")

compose() {
  docker compose --project-directory "$project_directory" -f "$compose_file" "$@"
}

DB_CONTAINER=$(compose ps -q db)
if [ -z "$DB_CONTAINER" ] || [ "$(docker inspect --format '{{.State.Running}}' "$DB_CONTAINER")" != true ]; then
  echo "PostgreSQL container is not running" >&2
  exit 1
fi

psql_in_container() {
  docker exec -i "$DB_CONTAINER" sh -lc \
    'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"' \
    psql "$@"
}

psql_in_container \
  -v peak_wal_delta_bytes="$recorded_peak_wal_delta_bytes" \
  -v expected_versions="$expected_versions_csv" <<'SQL'
SELECT pg_catalog.set_config('adalqarau.peak_wal_delta_bytes', :'peak_wal_delta_bytes', false);
SELECT pg_catalog.set_config('adalqarau.expected_migration_versions', :'expected_versions', false);
DO $$
DECLARE
    config_errors BIGINT;
    unsafe_slots BIGINT;
    archive_backlog BIGINT;
    archive_failure_outstanding BOOLEAN;
    goose_version_exists BOOLEAN := to_regclass('public.goose_db_version') IS NOT NULL;
    application_schema_exists BOOLEAN := to_regnamespace('indicators') IS NOT NULL
        OR to_regnamespace('partnerships') IS NOT NULL;
    unexpected_public_relation TEXT;
    applied_versions BIGINT[];
    expected_versions BIGINT[] := string_to_array(
        current_setting('adalqarau.expected_migration_versions'), ','
    )::BIGINT[];
BEGIN
    SELECT relation.relname
    INTO unexpected_public_relation
    FROM pg_catalog.pg_class relation
    INNER JOIN pg_catalog.pg_namespace namespace ON namespace.oid = relation.relnamespace
    WHERE namespace.nspname = 'public'
      AND relation.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
      AND relation.relname NOT IN ('goose_db_version', 'goose_db_version_id_seq')
    ORDER BY relation.relname
    LIMIT 1;

    IF goose_version_exists OR application_schema_exists OR unexpected_public_relation IS NOT NULL THEN
        IF NOT goose_version_exists THEN
            RAISE EXCEPTION 'nonfresh database must have a contiguous applied migration prefix beginning at baseline 20260723120000';
        END IF;

        SELECT array_agg(version_id ORDER BY version_id)
        INTO applied_versions
        FROM public.goose_db_version
        WHERE version_id <> 0;

        IF applied_versions IS NULL
           OR cardinality(applied_versions) = 0
           OR cardinality(applied_versions) > cardinality(expected_versions)
           OR applied_versions IS DISTINCT FROM expected_versions[1:cardinality(applied_versions)]
           OR EXISTS (SELECT 1 FROM public.goose_db_version WHERE NOT is_applied)
           OR EXISTS (
               SELECT 1
               FROM public.goose_db_version
               WHERE version_id <> 0
               GROUP BY version_id
               HAVING count(*) > 1
           ) THEN
            RAISE EXCEPTION 'nonfresh database must have a contiguous applied migration prefix beginning at baseline 20260723120000';
        END IF;
    END IF;

    IF current_setting('server_version_num')::INTEGER < 180000
       OR current_setting('server_version_num')::INTEGER >= 190000 THEN
        RAISE EXCEPTION 'PostgreSQL major 18 is required';
    END IF;

    SELECT count(*) INTO config_errors
    FROM pg_catalog.pg_file_settings
    WHERE error IS NOT NULL;
    IF config_errors <> 0 THEN
        RAISE EXCEPTION 'pg_file_settings contains % rejected entries', config_errors;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM (
            VALUES
                ('shared_preload_libraries', NULL, '', 'postmaster'),
                ('compute_query_id', 'on', '', 'superuser'),
                ('track_io_timing', 'on', '', 'superuser'),
                ('pg_stat_statements.track', 'all', '', 'superuser'),
                ('pg_stat_statements.save', 'on', '', 'sighup'),
                ('pg_stat_statements.max', '10000', '', 'postmaster'),
                ('wal_compression', 'pglz', '', 'superuser'),
                ('checkpoint_timeout', '900', 's', 'sighup'),
                ('max_wal_size', '8192', 'MB', 'sighup'),
                ('min_wal_size', '2048', 'MB', 'sighup'),
                ('log_temp_files', '65536', 'kB', 'superuser'),
                ('autovacuum_max_workers', '3', '', 'sighup')
        ) AS expected(name, setting, unit, context)
        LEFT JOIN pg_catalog.pg_settings actual USING (name)
        WHERE actual.name IS NULL
           OR (expected.setting IS NOT NULL AND actual.setting <> expected.setting)
           OR COALESCE(actual.unit, '') <> expected.unit
           OR actual.context <> expected.context
           OR actual.pending_restart
           OR (
               expected.name = 'shared_preload_libraries'
               AND NOT ('pg_stat_statements' = ANY(string_to_array(replace(actual.setting, ' ', ''), ',')))
           )
    ) THEN
        RAISE EXCEPTION 'expected PostgreSQL settings, contexts, or pending_restart state do not match';
    END IF;

    SELECT count(*) INTO unsafe_slots
    FROM pg_catalog.pg_replication_slots
    WHERE NOT active
       OR wal_status IS NULL
       OR wal_status NOT IN ('reserved', 'extended')
       OR (safe_wal_size IS NOT NULL AND safe_wal_size < current_setting('adalqarau.peak_wal_delta_bytes')::BIGINT);
    IF unsafe_slots <> 0 THEN
        RAISE EXCEPTION '% replication slots have unsafe activity, retention, wal_status, or safe_wal_size', unsafe_slots;
    END IF;

    IF current_setting('archive_mode') <> 'off' THEN
        SELECT count(*) INTO archive_backlog
        FROM pg_catalog.pg_ls_dir('pg_wal/archive_status') AS entry
        WHERE entry LIKE '%.ready';
        SELECT failed_count > 0 AND (last_archived_time IS NULL OR last_failed_time > last_archived_time)
        INTO archive_failure_outstanding
        FROM pg_catalog.pg_stat_archiver;
        IF archive_backlog <> 0 OR archive_failure_outstanding THEN
            RAISE EXCEPTION 'WAL archiver has an outstanding failure or backlog';
        END IF;
    END IF;
END
$$;
SQL

read -r WAL_BYTES SLOT_COUNT SLOT_RETAINED_BYTES ARCHIVE_BACKLOG < <(
  psql_in_container -At -F ' ' <<'SQL'
SELECT
    COALESCE((SELECT sum(size) FROM pg_catalog.pg_ls_waldir()), 0),
    (SELECT count(*) FROM pg_catalog.pg_replication_slots),
    COALESCE((
        SELECT max(pg_catalog.pg_wal_lsn_diff(pg_catalog.pg_current_wal_lsn(), restart_lsn))::BIGINT
        FROM pg_catalog.pg_replication_slots
    ), 0),
    CASE WHEN current_setting('archive_mode') <> 'off' THEN (
        SELECT count(*) FROM pg_catalog.pg_ls_dir('pg_wal/archive_status') AS entry WHERE entry LIKE '%.ready'
    ) ELSE 0 END;
SQL
)

FILESYSTEM_FREE_BYTES=$(df -PB1 "$filesystem_host_path" | awk 'NR==2 {print $4}')
PGDATA_FREE_BYTES=$(docker exec "$DB_CONTAINER" sh -lc 'df -PB1 "$PGDATA"' | awk 'NR==2 {print $4}')
for value_name in WAL_BYTES SLOT_COUNT SLOT_RETAINED_BYTES ARCHIVE_BACKLOG FILESYSTEM_FREE_BYTES PGDATA_FREE_BYTES; do
  value=${!value_name}
  if [[ ! "$value" =~ ^[0-9]+$ ]]; then
    echo "Could not attest $value_name" >&2
    exit 1
  fi
done

if [ "${#WAL_BYTES}" -gt 18 ] || [ "$configured_reserve_bytes" -gt $((999999999999999999 - recorded_peak_wal_delta_bytes)) ] ||
   [ "$WAL_BYTES" -gt $((999999999999999999 - configured_reserve_bytes - recorded_peak_wal_delta_bytes)) ]; then
  echo "capacity inputs exceed the supported arithmetic range" >&2
  exit 1
fi
required_free_bytes=$((configured_reserve_bytes + recorded_peak_wal_delta_bytes + WAL_BYTES))
if [ "$FILESYSTEM_FREE_BYTES" -lt "$required_free_bytes" ] || [ "$PGDATA_FREE_BYTES" -lt "$required_free_bytes" ]; then
  echo "PostgreSQL storage preflight failed: free capacity is below reserve plus current and peak WAL" >&2
  exit 1
fi

printf 'postgres_preflight=passed pg_major=18 wal_bytes=%s peak_wal_delta_bytes=%s slots=%s slot_retained_bytes=%s archive_backlog=%s filesystem_free_bytes=%s pgdata_free_bytes=%s configured_reserve_bytes=%s required_free_bytes=%s\n' \
  "$WAL_BYTES" "$recorded_peak_wal_delta_bytes" "$SLOT_COUNT" "$SLOT_RETAINED_BYTES" "$ARCHIVE_BACKLOG" \
  "$FILESYSTEM_FREE_BYTES" "$PGDATA_FREE_BYTES" "$configured_reserve_bytes" "$required_free_bytes"
