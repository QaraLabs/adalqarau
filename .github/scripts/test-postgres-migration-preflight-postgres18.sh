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
ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:fixture-password@127.0.0.1:${POSTGRES_PORT}/postgres?sslmode=disable" \
ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER="$CONTAINER" \
ADALQARAU_CONTAINER_CLI="$CONTAINER_CLI" \
  go test -C "$REPOSITORY_ROOT/src/backend" -count=1 -timeout=6m \
    ./internal/infrastructure/migrations -run '^TestJointBidderArityPreflightOnPreviousReleasePostgres18$'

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
