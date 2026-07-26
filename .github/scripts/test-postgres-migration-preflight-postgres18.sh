#!/usr/bin/env bash
set -euo pipefail

ROOT=$(mktemp -d)
CONTAINER_CLI=${CONTAINER_CLI:-docker}
CONTAINER_CLI_BIN=$(command -v "$CONTAINER_CLI")
CONTAINER="adalqarau-postgres-preflight-pg18-$$"
SCRIPT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/postgres-migration-preflight.sh
REPOSITORY_ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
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
  postgres:18.4-alpine -c config_file=/etc/postgresql/postgresql.conf >/dev/null
for _ in $(seq 1 60); do
  "$CONTAINER_CLI" exec "$CONTAINER" pg_isready -U postgres -d postgres >/dev/null 2>&1 && break
  sleep 1
done
"$CONTAINER_CLI" exec "$CONTAINER" pg_isready -U postgres -d postgres >/dev/null
POSTGRES_PORT=$("$CONTAINER_CLI" port "$CONTAINER" 5432/tcp | tail -1 | sed 's/.*://')
if [[ ! "$POSTGRES_PORT" =~ ^[0-9]+$ ]]; then
  echo "could not determine PostgreSQL 18 fixture port" >&2
  exit 1
fi
MIGRATION_TEST_OUTPUT="$ROOT/migration-tests.json"
if ! ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
  ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER="$CONTAINER" \
  ADALQARAU_CONTAINER_CLI="$CONTAINER_CLI" \
  go test -C "$REPOSITORY_ROOT/src/backend" -json -count=1 -timeout=6m \
    ./internal/infrastructure/migrations \
    -run '^TestBaseline(MigrationOnPostgres18|CatalogFingerprintOnPostgres18|RejectsStaleAndNonemptyDatabases|FailureRollsBackAtomically)$' \
    >"$MIGRATION_TEST_OUTPUT"; then
  cat "$MIGRATION_TEST_OUTPUT"
  exit 1
fi
cat "$MIGRATION_TEST_OUTPUT"
for test in \
  TestBaselineMigrationOnPostgres18 \
  TestBaselineCatalogFingerprintOnPostgres18 \
  TestBaselineRejectsStaleAndNonemptyDatabases \
  TestBaselineFailureRollsBackAtomically; do
  if ! grep -Eq '"Action":"pass".*"Test":"'"$test"'"' "$MIGRATION_TEST_OUTPUT"; then
    echo "required PostgreSQL 18 migration test did not pass: $test" >&2
    exit 1
  fi
done

FINAL_BASELINE_OUTPUT="$ROOT/final-baseline.json"
if ! ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
  ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER="$CONTAINER" \
  ADALQARAU_CONTAINER_CLI="$CONTAINER_CLI" \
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

seed_legacy_history() {
  "$CONTAINER_CLI" exec -i "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres <<'SQL'
DELETE FROM public.goose_db_version;
INSERT INTO public.goose_db_version(version_id, is_applied) VALUES
  (0, TRUE),
  (20260625000000, TRUE), (20260626000000, TRUE),
  (20260627000000, TRUE), (20260627001000, TRUE), (20260627002000, TRUE),
  (20260627003000, TRUE), (20260627004000, TRUE), (20260627005000, TRUE),
  (20260627006000, TRUE), (20260627007000, TRUE), (20260627008000, TRUE),
  (20260627009000, TRUE), (20260629090000, TRUE), (20260630160000, TRUE),
  (20260708090000, TRUE), (20260713170000, TRUE),
  (20260715120000, TRUE), (20260715120001, TRUE), (20260715130000, TRUE),
  (20260715140000, TRUE), (20260715140001, TRUE),
  (20260716130000, TRUE), (20260716130001, TRUE), (20260716130002, TRUE),
  (20260716130400, TRUE), (20260716130500, TRUE), (20260716131000, TRUE),
  (20260716150000, TRUE), (20260716151000, TRUE), (20260716152000, TRUE),
  (20260722100000, TRUE), (20260722110000, TRUE), (20260722120000, TRUE),
  (20260722130000, TRUE), (20260722131000, TRUE), (20260722140000, TRUE),
  (20260722141000, TRUE), (20260722230000, TRUE), (20260723010000, TRUE),
  (20260723120000, TRUE);
SQL
}

seed_legacy_history
LEGACY_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$LEGACY_OUTPUT"

"$CONTAINER_CLI" exec -i "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'DELETE FROM public.goose_db_version WHERE version_id <> 20260723120000' >/dev/null
COMPACTED_OUTPUT=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
  "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576)
grep -q 'postgres_preflight=passed pg_major=18' <<<"$COMPACTED_OUTPUT"

assert_history_rejected() {
  local description=$1
  local output
  if output=$(PATH="$ROOT/bin:$PATH" "$SCRIPT" \
    "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 1048576 1048576 2>&1); then
    echo "released-schema preflight accepted $description" >&2
    exit 1
  fi
  grep -q 'nonfresh database Goose history must equal the reviewed legacy set or the single applied baseline head 20260723120000' <<<"$output"
}

seed_legacy_history
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'DELETE FROM public.goose_db_version WHERE version_id = 20260716131000' >/dev/null
assert_history_rejected 'a partial legacy Goose history'

seed_legacy_history
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260723120001,TRUE)' >/dev/null
assert_history_rejected 'a drifted legacy Goose history with an extra version'

seed_legacy_history
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260716131000,FALSE)' >/dev/null
assert_history_rejected 'a legacy Goose history with a rollback row'

seed_legacy_history
"$CONTAINER_CLI" exec "$CONTAINER" psql -X -v ON_ERROR_STOP=1 -U postgres -d postgres \
  -c 'INSERT INTO public.goose_db_version(version_id,is_applied) VALUES (20260723120000,TRUE)' >/dev/null
assert_history_rejected 'a legacy Goose history with a duplicate head'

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
grep -q 'nonfresh database Goose history must equal the reviewed legacy set or the single applied baseline head 20260723120000' <<<"$UNVERSIONED_OUTPUT"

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
