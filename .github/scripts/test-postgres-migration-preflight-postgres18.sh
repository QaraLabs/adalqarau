#!/usr/bin/env bash
set -euo pipefail

ROOT=$(mktemp -d)
CONTAINER_CLI=${CONTAINER_CLI:-docker}
CONTAINER_CLI_BIN=$(command -v "$CONTAINER_CLI")
CONTAINER="adalqarau-postgres-preflight-pg18-$$"
SCRIPT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/postgres-migration-preflight.sh
REPOSITORY_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
mapfile -t MIGRATION_VERSIONS < <(
  find "$REPOSITORY_ROOT/src/backend/migrations" -maxdepth 1 -type f -printf '%f\n' |
    sed -nE 's/^([0-9]+)_.+[.]sql$/\1/p' |
    sort -n
)
BASELINE_VERSION=${MIGRATION_VERSIONS[0]}
HEAD_VERSION=${MIGRATION_VERSIONS[${#MIGRATION_VERSIONS[@]}-1]}
EXTRA_VERSION=$((HEAD_VERSION + 1))
cleanup() {
  "$CONTAINER_CLI" rm -f "$CONTAINER" >/dev/null 2>&1 || true
  rm -rf "$ROOT"
}
trap cleanup EXIT
mkdir -p "$ROOT/bin" "$ROOT/project/pgdata"
touch "$ROOT/project/compose.yml"

"$CONTAINER_CLI" run -d --name "$CONTAINER" \
  -p 127.0.0.1::5432 \
  -e POSTGRES_PASSWORD=fixture-password \
  -e POSTGRES_USER=postgres \
  -e POSTGRES_DB=postgres \
  -v "$REPOSITORY_ROOT/src/backend/postgres/postgresql.conf:/etc/postgresql/postgresql.conf:ro,Z" \
  -v "$REPOSITORY_ROOT/infra/stage/postgres/init:/docker-entrypoint-initdb.d:ro,Z" \
  postgres:18.4-alpine -c config_file=/etc/postgresql/postgresql.conf >/dev/null
for _ in $(seq 1 60); do
  "$CONTAINER_CLI" exec "$CONTAINER" pg_isready -U postgres -d postgres >/dev/null 2>&1 && break
  sleep 1
done
"$CONTAINER_CLI" exec "$CONTAINER" pg_isready -U postgres -d postgres >/dev/null
for _ in $(seq 1 60); do
  "$CONTAINER_CLI" exec "$CONTAINER" psql -X -U postgres -d postgres \
    -Atc "SELECT datname FROM pg_database WHERE datname = 'authula'" 2>/dev/null |
    grep -qx authula && break
  sleep 1
done
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -Atc "SELECT datname FROM pg_database WHERE datname = 'authula'" | grep -qx authula
POSTGRES_PORT=$("$CONTAINER_CLI" port "$CONTAINER" 5432/tcp | tail -1 | sed 's/.*://')
if [[ ! "$POSTGRES_PORT" =~ ^[0-9]+$ ]]; then
  echo "could not determine PostgreSQL 18 fixture port" >&2
  exit 1
fi
MIGRATION_TEST_OUTPUT="$ROOT/migration-tests.json"
if ! ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
  go test -C "$REPOSITORY_ROOT/src/backend" -json -count=1 -timeout=6m \
    ./internal/infrastructure/migrations \
    -run '^(TestBaseline(MigrationOnPostgres18|RejectsStaleAndNonemptyDatabases|FailureRollsBackAtomically)|TestFutureMigrationAfterBaseline)$' \
    >"$MIGRATION_TEST_OUTPUT"; then
  cat "$MIGRATION_TEST_OUTPUT"
  exit 1
fi
cat "$MIGRATION_TEST_OUTPUT"
for test in \
  TestBaselineMigrationOnPostgres18 \
  TestBaselineRejectsStaleAndNonemptyDatabases \
  TestBaselineFailureRollsBackAtomically \
  TestFutureMigrationAfterBaseline; do
  if ! grep -Eq '"Action":"pass".*"Test":"'"$test"'"' "$MIGRATION_TEST_OUTPUT"; then
    echo "required PostgreSQL 18 migration test did not pass: $test" >&2
    exit 1
  fi
done

FINAL_BASELINE_OUTPUT="$ROOT/final-baseline.json"
if ! ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
  go test -C "$REPOSITORY_ROOT/src/backend" -json -count=1 -timeout=6m \
    ./internal/infrastructure/migrations -run '^TestBaselineMigrationOnPostgres18$' \
    >"$FINAL_BASELINE_OUTPUT"; then
  cat "$FINAL_BASELINE_OUTPUT"
  exit 1
fi
if ! grep -Eq '"Action":"pass".*"Test":"TestBaselineMigrationOnPostgres18"' "$FINAL_BASELINE_OUTPUT"; then
  cat "$FINAL_BASELINE_OUTPUT"
  echo "could not restore the released baseline fixture" >&2
  exit 1
fi
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'DELETE FROM public.goose_db_version WHERE version_id = 0' >/dev/null

SECURITY_TEST_OUTPUT="$ROOT/e2e-security-tests.json"
if ! E2E_SECURITY_TEST_DATABASE_URL="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
  go test -C "$REPOSITORY_ROOT/src/backend" -json -count=1 -timeout=2m \
    ./internal/infrastructure/migrations -run '^TestE2ESecurityMigrationRecoveryAndOwnership$' \
    >"$SECURITY_TEST_OUTPUT"; then
  cat "$SECURITY_TEST_OUTPUT"
  exit 1
fi
if ! grep -Eq '"Action":"pass".*"Test":"TestE2ESecurityMigrationRecoveryAndOwnership"' "$SECURITY_TEST_OUTPUT"; then
  cat "$SECURITY_TEST_OUTPUT"
  echo "required E2E lifecycle security test did not pass" >&2
  exit 1
fi

cat > "$ROOT/bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [ "$1" = compose ]; then
  echo "$TEST_CONTAINER"
  exit 0
fi
exec "$REAL_CONTAINER_CLI" "$@"
SH
chmod +x "$ROOT/bin/docker"
export TEST_CONTAINER="$CONTAINER" REAL_CONTAINER_CLI="$CONTAINER_CLI_BIN"

OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$OUTPUT"
grep -q 'peak_wal_delta_bytes=1048576' <<<"$OUTPUT"

reset_fixture_database() {
  "$CONTAINER_CLI" exec -i "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres <<'SQL'
DROP SCHEMA IF EXISTS indicators CASCADE;
DROP SCHEMA IF EXISTS partnerships CASCADE;
DROP SCHEMA IF EXISTS public CASCADE;
CREATE SCHEMA public;
ALTER SCHEMA public OWNER TO pg_database_owner;
GRANT ALL ON SCHEMA public TO pg_database_owner;
GRANT USAGE ON SCHEMA public TO PUBLIC;
SQL
}

assert_history_rejected() {
  local description=$1
  local output
  if output=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
    "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576 2>&1); then
    echo "released-schema preflight accepted $description" >&2
    exit 1
  fi
  grep -q 'nonfresh database must have a contiguous applied migration prefix beginning at baseline 20260723120000' <<<"$output"
}

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "DELETE FROM public.goose_db_version WHERE version_id = $HEAD_VERSION" >/dev/null
PREFIX_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$PREFIX_OUTPUT"
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "INSERT INTO public.goose_db_version(version_id,is_applied) VALUES ($HEAD_VERSION,TRUE)" >/dev/null

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "DELETE FROM public.goose_db_version WHERE version_id = $BASELINE_VERSION" >/dev/null
assert_history_rejected 'a migration history with a missing version'
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "INSERT INTO public.goose_db_version(version_id,is_applied) VALUES ($BASELINE_VERSION,TRUE)" >/dev/null

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "INSERT INTO public.goose_db_version(version_id,is_applied) VALUES ($EXTRA_VERSION,TRUE)" >/dev/null
assert_history_rejected 'an extra migration version'
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c "DELETE FROM public.goose_db_version WHERE version_id = $EXTRA_VERSION" >/dev/null

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260723120000,FALSE)' >/dev/null
assert_history_rejected 'an unapplied row'
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'DELETE FROM public.goose_db_version WHERE NOT is_applied' >/dev/null

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260723120000,TRUE)' >/dev/null
assert_history_rejected 'a duplicate baseline head'

"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'DELETE FROM public.goose_db_version WHERE id = (SELECT max(id) FROM public.goose_db_version)' >/dev/null
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260731113000,TRUE)' >/dev/null
MIGRATED_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$MIGRATED_OUTPUT"

reset_fixture_database
"$CONTAINER_CLI" exec -i "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres <<'SQL'
CREATE TABLE public.goose_db_version(
  id INTEGER GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,
  version_id BIGINT NOT NULL,
  is_applied BOOLEAN NOT NULL,
  tstamp TIMESTAMP NOT NULL DEFAULT NOW()
);
INSERT INTO public.goose_db_version(version_id, is_applied)
VALUES (0, TRUE), (20260716131000, TRUE);
SQL
assert_history_rejected 'a stale public-only Goose history'

reset_fixture_database
"$CONTAINER_CLI" exec -i "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'CREATE TABLE public.unversioned_public_fixture(id BIGINT)' >/dev/null
if UNVERSIONED_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576 2>&1); then
  echo "released-schema preflight accepted an unversioned public table" >&2
  exit 1
fi
grep -q 'nonfresh database must have a contiguous applied migration prefix beginning at baseline 20260723120000' <<<"$UNVERSIONED_OUTPUT"

reset_fixture_database
FRESH_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$FRESH_OUTPUT"

if PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 not-numeric >/dev/null 2>&1; then
  echo "released-schema preflight accepted a non-numeric reserve" >&2
  exit 1
fi
if PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 999999999999999999 >/dev/null 2>&1; then
  echo "released-schema preflight accepted an unsupported capacity requirement" >&2
  exit 1
fi

echo "PostgreSQL 18 released-schema migration preflight integration passed"
