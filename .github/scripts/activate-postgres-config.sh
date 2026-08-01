#!/usr/bin/env bash
set -euo pipefail

SOURCE_POSTGRES_DIR=${1:?source PostgreSQL directory is required}
INSTALLED_POSTGRES_DIR=${2:?installed PostgreSQL directory is required}
COMPOSE_FILE=${3:?compose file is required}
PROJECT_DIRECTORY=${4:?compose project directory is required}
VERIFICATION_MODE=${5:-managed}
POSTGRES_IMAGE=${6:-adalqarau-postgres:18-pg-cron-v1}
if [ "$VERIFICATION_MODE" != "managed" ] && [ "$VERIFICATION_MODE" != "restore" ]; then
  echo "verification mode must be managed or restore" >&2
  exit 1
fi

compose() {
  docker compose --project-directory "$PROJECT_DIRECTORY" -f "$COMPOSE_FILE" "$@"
}

if [ ! -f "$SOURCE_POSTGRES_DIR/postgresql.conf" ]; then
  echo "PostgreSQL configuration source is missing" >&2
  exit 1
fi

DB_CONTAINER=$(compose ps -a -q db)
if [ "$VERIFICATION_MODE" = "managed" ] \
  && { [ -z "$DB_CONTAINER" ] || [ "$(docker inspect --format '{{.State.Running}}' "$DB_CONTAINER")" != "true" ]; }; then
  echo "PostgreSQL container is not running" >&2
  exit 1
fi

mkdir -p "$INSTALLED_POSTGRES_DIR"
if [ -f "$INSTALLED_POSTGRES_DIR/postgresql.conf" ]; then
  cat "$SOURCE_POSTGRES_DIR/postgresql.conf" > "$INSTALLED_POSTGRES_DIR/postgresql.conf"
else
  cp "$SOURCE_POSTGRES_DIR/postgresql.conf" "$INSTALLED_POSTGRES_DIR/postgresql.conf"
fi
for entry in Dockerfile init; do
  rm -rf "$INSTALLED_POSTGRES_DIR/$entry"
  if [ -e "$SOURCE_POSTGRES_DIR/$entry" ]; then
    cp -a "$SOURCE_POSTGRES_DIR/$entry" "$INSTALLED_POSTGRES_DIR/$entry"
  fi
done

wait_for_database() {
  local health running
  for _ in $(seq 1 60); do
    DB_CONTAINER=$(compose ps -a -q db)
    if [ -n "$DB_CONTAINER" ]; then
      running=$(docker inspect --format '{{.State.Running}}' "$DB_CONTAINER" 2>/dev/null || true)
      health=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}none{{end}}' "$DB_CONTAINER" 2>/dev/null || true)
      if [ "$running" = "true" ] \
        && { [ "$health" = "healthy" ] || [ "$health" = "none" ]; } \
        && docker exec "$DB_CONTAINER" sh -lc 'pg_isready -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"'; then
        return 0
      fi
    fi
    sleep 2
  done
  echo "PostgreSQL did not become healthy" >&2
  [ -n "$DB_CONTAINER" ] && docker logs "$DB_CONTAINER" --tail 100 >&2 || true
  return 1
}

if [ "$VERIFICATION_MODE" = "restore" ]; then
  read -r COMPOSE_POSTGRES_IMAGE COMPOSE_PULL_POLICY < <(
    awk '
      $0 == "services:" { in_services=1; next }
      !in_services { next }
      $0 == "  db:" { in_db=1; next }
      in_db && /^  [^ ]/ { exit }
      in_db && $1 == "image:" { image=$2 }
      in_db && $1 == "pull_policy:" { pull_policy=$2 }
      END { print image, pull_policy }
    ' "$COMPOSE_FILE"
  )
  if [ "$COMPOSE_POSTGRES_IMAGE" != "$POSTGRES_IMAGE" ] || [ "$COMPOSE_PULL_POLICY" != "never" ]; then
    echo "rollback compose must pin the custom PostgreSQL image with pull_policy never" >&2
    exit 1
  fi
  "$(dirname "${BASH_SOURCE[0]}")/ensure-postgres-image.sh" "$POSTGRES_IMAGE" "$SOURCE_POSTGRES_DIR"
  echo "Restoring PostgreSQL configuration before starting the database"
  compose up -d --no-deps --no-build db
  compose restart db
  wait_for_database
fi

psql_in_container() {
  docker exec -i "$DB_CONTAINER" sh -lc \
    'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB" "$@"' \
    psql "$@"
}

psql_scalar() {
  psql_in_container -Atq "$@"
}

if [ "$VERIFICATION_MODE" = "managed" ]; then
  CONFIG_ERRORS=$(psql_scalar <<'SQL'
SELECT count(*)
FROM pg_catalog.pg_file_settings
WHERE sourcefile = current_setting('config_file')
  AND error IS NOT NULL
  AND NOT (
      error = 'setting could not be applied'
      AND name IN ('shared_preload_libraries', 'pg_stat_statements.max')
  );
SQL
)
else
  CONFIG_ERRORS=$(psql_scalar <<'SQL'
SELECT count(*)
FROM pg_catalog.pg_file_settings
WHERE error IS NOT NULL;
SQL
)
fi
if [ "$CONFIG_ERRORS" != "0" ]; then
  echo "PostgreSQL rejected entries in the installed configuration" >&2
  psql_in_container <<'SQL'
SELECT sourcefile, sourceline, name, error
FROM pg_catalog.pg_file_settings
WHERE error IS NOT NULL
ORDER BY sourcefile, sourceline;
SQL
  exit 1
fi

psql_scalar <<'SQL' >/dev/null
SELECT pg_catalog.pg_reload_conf();
SQL

RESTART_REQUIRED=false
if [ "$VERIFICATION_MODE" = "managed" ]; then
  RELOAD_OBSERVED=f
  for _ in $(seq 1 15); do
    RELOAD_OBSERVED=$(psql_scalar <<'SQL'
WITH managed(name, wanted) AS (
    VALUES
        ('compute_query_id', 'on'),
        ('track_io_timing', 'on'),
        ('pg_stat_statements.track', 'all'),
        ('pg_stat_statements.save', 'on'),
        ('pg_stat_statements.max', '10000'),
        ('wal_compression', 'pglz'),
        ('checkpoint_timeout', '900'),
        ('max_wal_size', '8192'),
        ('min_wal_size', '2048'),
        ('log_temp_files', '65536'),
        ('autovacuum_max_workers', '3')
)
SELECT
    bool_and(settings.setting = managed.wanted)
    AND 'pg_stat_statements' = ANY(
        string_to_array(replace(current_setting('shared_preload_libraries'), ' ', ''), ',')
    )
FROM managed
INNER JOIN pg_catalog.pg_settings settings USING (name);
SQL
)
    [ "$RELOAD_OBSERVED" = "t" ] && break
    sleep 1
  done
  if [ "$RELOAD_OBSERVED" != "t" ]; then
    echo "PostgreSQL did not fully apply the installed configuration by reload; performing a controlled database restart"
    RESTART_REQUIRED=true
  fi
else
  sleep 2
fi

PENDING_RESTART=$(psql_scalar <<'SQL'
SELECT pg_catalog.bool_or(pending_restart)
FROM pg_catalog.pg_settings
WHERE name IN (
    'shared_preload_libraries',
    'compute_query_id',
    'track_io_timing',
    'pg_stat_statements.track',
    'pg_stat_statements.save',
    'pg_stat_statements.max',
    'wal_compression',
    'checkpoint_timeout',
    'max_wal_size',
    'min_wal_size',
    'log_temp_files',
    'autovacuum_max_workers'
);
SQL
)

if [ "$PENDING_RESTART" = "t" ]; then
  if [ "$RESTART_REQUIRED" != "true" ]; then
    echo "PostgreSQL postmaster settings changed; performing a controlled database restart"
  fi
  RESTART_REQUIRED=true
fi
if [ "$RESTART_REQUIRED" = "true" ]; then
  compose restart db
  wait_for_database
elif [ "$VERIFICATION_MODE" = "managed" ]; then
  echo "PostgreSQL configuration was activated by reload; no database restart was required"
fi

if [ "$VERIFICATION_MODE" = "managed" ]; then
  psql_in_container <<'SQL'
DO $$
DECLARE
    preload_libraries TEXT[];
BEGIN
    IF current_setting('server_version_num')::INTEGER < 180000
       OR current_setting('server_version_num')::INTEGER >= 190000 THEN
        RAISE EXCEPTION 'PostgreSQL major 18 is required, found %', current_setting('server_version');
    END IF;

    preload_libraries := string_to_array(
        replace(current_setting('shared_preload_libraries'), ' ', ''),
        ','
    );
    IF NOT ('pg_stat_statements' = ANY(preload_libraries)) THEN
        RAISE EXCEPTION 'pg_stat_statements is not active in shared_preload_libraries';
    END IF;
    IF current_setting('compute_query_id') <> 'on' THEN
        RAISE EXCEPTION 'compute_query_id is not on';
    END IF;
    IF current_setting('track_io_timing') <> 'on' THEN
        RAISE EXCEPTION 'track_io_timing is not on';
    END IF;
    IF current_setting('pg_stat_statements.track') <> 'all' THEN
        RAISE EXCEPTION 'pg_stat_statements.track is not all';
    END IF;
    IF current_setting('pg_stat_statements.save') <> 'on' THEN
        RAISE EXCEPTION 'pg_stat_statements.save is not on';
    END IF;
    IF current_setting('pg_stat_statements.max')::INTEGER <> 10000 THEN
        RAISE EXCEPTION 'pg_stat_statements.max is not 10000';
    END IF;
    IF EXISTS (
        SELECT 1
        FROM (
            VALUES
                ('shared_preload_libraries', NULL, NULL, 'postmaster'),
                ('compute_query_id', 'on', NULL, 'superuser'),
                ('track_io_timing', 'on', NULL, 'superuser'),
                ('pg_stat_statements.track', 'all', NULL, 'superuser'),
                ('pg_stat_statements.save', 'on', NULL, 'sighup'),
                ('pg_stat_statements.max', '10000', NULL, 'postmaster'),
                ('wal_compression', 'pglz', NULL, 'superuser'),
                ('checkpoint_timeout', '900', 's', 'sighup'),
                ('max_wal_size', '8192', 'MB', 'sighup'),
                ('min_wal_size', '2048', 'MB', 'sighup'),
                ('log_temp_files', '65536', 'kB', 'superuser'),
                ('autovacuum_max_workers', '3', NULL, 'sighup')
        ) AS expected(name, setting, unit, context)
        LEFT JOIN pg_catalog.pg_settings actual USING (name)
        WHERE actual.name IS NULL
           OR (expected.setting IS NOT NULL AND actual.setting <> expected.setting)
           OR COALESCE(actual.unit, '') <> COALESCE(expected.unit, '')
           OR actual.context <> expected.context
           OR actual.pending_restart
           OR (expected.name = 'shared_preload_libraries' AND NOT ('pg_stat_statements' = ANY(preload_libraries)))
    ) THEN
        RAISE EXCEPTION 'managed PostgreSQL values, units, contexts, or pending_restart state are invalid';
    END IF;
    IF to_regclass('public.pg_stat_statements') IS NOT NULL THEN
        EXECUTE 'SELECT queryid FROM public.pg_stat_statements LIMIT 1';
        EXECUTE 'SELECT stats_reset FROM public.pg_stat_statements_info';
    END IF;
END
$$;
SQL
  echo "PostgreSQL 18 query statistics configuration is active and verified"
else
  REMAINING_RESTARTS=$(psql_scalar <<'SQL'
SELECT count(*)
FROM pg_catalog.pg_settings
WHERE pending_restart;
SQL
)
  if [ "$REMAINING_RESTARTS" != "0" ]; then
    echo "Restored PostgreSQL configuration still requires restart" >&2
    exit 1
  fi
  wait_for_database
  echo "Previous PostgreSQL configuration was restored, activated, and verified healthy"
fi
