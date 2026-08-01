#!/usr/bin/env bash
set -euo pipefail

REPOSITORY_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
ACTIVATE_SCRIPT="$REPOSITORY_ROOT/.github/scripts/activate-postgres-config.sh"
TEST_ROOT=$(mktemp -d)
COMPOSE_FILE="$TEST_ROOT/docker-compose.yml"

compose() {
  docker compose --project-directory "$TEST_ROOT" -f "$COMPOSE_FILE" "$@"
}

cleanup() {
  compose down -v --remove-orphans >/dev/null 2>&1 || true
  rm -rf "$TEST_ROOT"
}
trap cleanup EXIT

wait_for_health() {
  local container=$1
  local wanted=${2:-healthy}
  local status
  for _ in $(seq 1 90); do
    status=$(docker inspect --format '{{if .State.Health}}{{.State.Health.Status}}{{else}}{{.State.Status}}{{end}}' "$container" 2>/dev/null || true)
    [ "$status" = "$wanted" ] && return 0
    sleep 1
  done
  docker inspect "$container" >&2 || true
  return 1
}

wait_for_application_query() {
  local container=$1
  for _ in $(seq 1 90); do
    if docker exec "$container" sh -ec \
      "psql -X -h pgbouncer -U restore_test -d restore_test -Atqc 'SELECT 1' | grep -qx 1" 2>/dev/null; then
      return 0
    fi
    sleep 1
  done
  docker logs "$container" --tail 100 >&2 || true
  return 1
}

mkdir -p "$TEST_ROOT/source" "$TEST_ROOT/installed"
chmod 755 "$TEST_ROOT" "$TEST_ROOT/source" "$TEST_ROOT/installed"
cat > "$TEST_ROOT/source/Dockerfile" <<'DOCKERFILE'
FROM postgres:18
DOCKERFILE
cat > "$TEST_ROOT/source/postgresql.conf" <<'CONF'
listen_addresses = '*'
max_connections = 37
password_encryption = 'scram-sha-256'
shared_preload_libraries = 'pg_stat_statements'
compute_query_id = on
track_io_timing = on
pg_stat_statements.track = all
pg_stat_statements.save = on
pg_stat_statements.max = 10000
wal_compression = pglz
checkpoint_timeout = 15min
max_wal_size = 8GB
min_wal_size = 2GB
log_temp_files = 64MB
autovacuum_max_workers = 3
CONF
cat > "$TEST_ROOT/installed/postgresql.conf" <<'CONF'
listen_addresses = '*'
max_connections = 37
password_encryption = 'scram-sha-256'
shared_preload_libraries = 'pg_stat_statements'
compute_query_id = auto
track_io_timing = off
pg_stat_statements.track = all
pg_stat_statements.save = on
pg_stat_statements.max = 5000
wal_compression = off
checkpoint_timeout = 5min
max_wal_size = 2GB
min_wal_size = 1GB
log_temp_files = -1
autovacuum_max_workers = 2
CONF
chmod 644 "$TEST_ROOT/source/postgresql.conf" "$TEST_ROOT/installed/postgresql.conf"

cat > "$COMPOSE_FILE" <<'YAML'
x-app-depends: &app-depends
  db:
    condition: service_healthy
  pgbouncer:
    condition: service_healthy

services:
  db:
    image: adalqarau-postgres-activation-test:18
    pull_policy: never
    build:
      context: ./source
      dockerfile: Dockerfile
    environment:
      POSTGRES_USER: restore_test
      POSTGRES_PASSWORD: restore-test-password
      POSTGRES_DB: restore_test
      PGDATA: /var/lib/postgresql/18/docker
    volumes:
      - db_data:/var/lib/postgresql
      - ./installed/postgresql.conf:/etc/postgresql/postgresql.conf:ro,Z
    command: postgres -c config_file=/etc/postgresql/postgresql.conf
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -q -U restore_test -d restore_test"]
      interval: 1s
      timeout: 1s
      retries: 30
    restart: unless-stopped

  pgbouncer:
    image: edoburu/pgbouncer:latest
    environment:
      DATABASE_URL: postgres://restore_test:restore-test-password@db:5432/restore_test
      POOL_MODE: transaction
      AUTH_TYPE: scram-sha-256
    depends_on:
      db:
        condition: service_healthy
    healthcheck:
      test: ["CMD-SHELL", "pg_isready -q -h localhost -p 5432 -U restore_test -d restore_test"]
      interval: 1s
      timeout: 1s
      retries: 30
    restart: unless-stopped

  application:
    image: postgres:18
    environment:
      PGPASSWORD: restore-test-password
    entrypoint:
      - /bin/sh
      - -ec
      - |
        rm -f /tmp/database-healthy
        while true; do
          if timeout 3 psql -X -h pgbouncer -U restore_test -d restore_test -Atqc 'SELECT 1' | grep -qx 1; then
            touch /tmp/database-healthy
          else
            rm -f /tmp/database-healthy
          fi
          sleep 1
        done
    depends_on:
      <<: *app-depends
    healthcheck:
      test: ["CMD-SHELL", "test -f /tmp/database-healthy"]
      interval: 1s
      timeout: 1s
      retries: 2
    restart: unless-stopped

volumes:
  db_data:
YAML

compose build db
compose up -d --no-build
DB_CONTAINER=$(compose ps -q db)
PGBOUNCER_CONTAINER=$(compose ps -q pgbouncer)
APPLICATION_CONTAINER=$(compose ps -q application)
wait_for_health "$DB_CONTAINER"
wait_for_health "$PGBOUNCER_CONTAINER"
wait_for_health "$APPLICATION_CONTAINER"
docker exec "$APPLICATION_CONTAINER" sh -ec \
  "psql -X -h pgbouncer -U restore_test -d restore_test -Atqc 'SHOW max_connections' | grep -qx 37"
INITIAL_POSTMASTER_START=$(docker exec "$DB_CONTAINER" sh -ec \
  'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "SELECT pg_postmaster_start_time()"')

"$ACTIVATE_SCRIPT" \
  "$TEST_ROOT/source" \
  "$TEST_ROOT/installed" \
  "$COMPOSE_FILE" \
  "$TEST_ROOT"

[ "$(compose ps -q db)" = "$DB_CONTAINER" ]
[ "$(compose ps -q pgbouncer)" = "$PGBOUNCER_CONTAINER" ]
[ "$(compose ps -q application)" = "$APPLICATION_CONTAINER" ]
wait_for_health "$DB_CONTAINER"
wait_for_health "$PGBOUNCER_CONTAINER"
wait_for_health "$APPLICATION_CONTAINER"
CURRENT_POSTMASTER_START=$(docker exec "$DB_CONTAINER" sh -ec \
  'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "SELECT pg_postmaster_start_time()"')
if [ "$CURRENT_POSTMASTER_START" = "$INITIAL_POSTMASTER_START" ]; then
  echo "PostgreSQL did not perform the required controlled restart" >&2
  exit 1
fi
wait_for_application_query "$APPLICATION_CONTAINER"

docker exec -i "$DB_CONTAINER" sh -lc \
  'exec psql -X -v ON_ERROR_STOP=1 -U "$POSTGRES_USER" -d "$POSTGRES_DB"' <<'SQL'
DO $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM (
            VALUES
                ('shared_preload_libraries', 'pg_stat_statements', '', 'postmaster'),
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
           OR actual.setting <> expected.setting
           OR COALESCE(actual.unit, '') <> expected.unit
           OR actual.context <> expected.context
           OR actual.pending_restart
    ) THEN
        RAISE EXCEPTION 'managed setting verification failed';
    END IF;
END
$$;
SQL

cat > "$TEST_ROOT/installed/postgresql.conf" <<'CONF'
listen_addresses = '*'
setting_that_prevents_postgresql_startup = on
CONF
compose restart db

FAULT_OBSERVED=false
for _ in $(seq 1 30); do
  DB_LOGS=$(docker logs "$DB_CONTAINER" 2>&1 || true)
  if grep -q 'unrecognized configuration parameter.*setting_that_prevents_postgresql_startup' <<<"$DB_LOGS"; then
    FAULT_OBSERVED=true
    break
  fi
  sleep 1
done
if [ "$FAULT_OBSERVED" != "true" ]; then
  echo "PostgreSQL startup fault was not observed" >&2
  docker logs "$DB_CONTAINER" --tail 100 >&2 || true
  exit 1
fi
if docker exec "$DB_CONTAINER" sh -lc 'pg_isready -q -U "$POSTGRES_USER" -d "$POSTGRES_DB"' 2>/dev/null; then
  echo "PostgreSQL unexpectedly remained ready with the invalid configuration" >&2
  exit 1
fi
wait_for_health "$APPLICATION_CONTAINER" unhealthy

"$ACTIVATE_SCRIPT" \
  "$TEST_ROOT/source" \
  "$TEST_ROOT/installed" \
  "$COMPOSE_FILE" \
  "$TEST_ROOT" \
  restore \
  adalqarau-postgres-activation-test:18

RESTORED_DB_CONTAINER=$(compose ps -q db)
RESTORED_PGBOUNCER_CONTAINER=$(compose ps -q pgbouncer)
RESTORED_APPLICATION_CONTAINER=$(compose ps -q application)
[ "$RESTORED_DB_CONTAINER" = "$DB_CONTAINER" ]
[ "$RESTORED_PGBOUNCER_CONTAINER" = "$PGBOUNCER_CONTAINER" ]
[ "$RESTORED_APPLICATION_CONTAINER" = "$APPLICATION_CONTAINER" ]
wait_for_health "$RESTORED_DB_CONTAINER"
wait_for_health "$RESTORED_PGBOUNCER_CONTAINER"
wait_for_health "$RESTORED_APPLICATION_CONTAINER"
docker exec "$RESTORED_DB_CONTAINER" sh -ec \
  'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "SHOW max_connections" | grep -qx 37'
wait_for_application_query "$RESTORED_APPLICATION_CONTAINER"
docker exec "$RESTORED_DB_CONTAINER" sh -ec \
  'psql -X -U "$POSTGRES_USER" -d "$POSTGRES_DB" -Atqc "SELECT count(*) FROM pg_settings WHERE pending_restart" | grep -qx 0'

echo "Fault injection passed: all query-statistics and storage/WAL settings, database health, PgBouncer, and application connectivity recovered"
