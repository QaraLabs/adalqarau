#!/usr/bin/env bash
set -euo pipefail

repo_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
container_cli=${CONTAINER_CLI:-docker}
container="adalqarau-joint-bidder-preflight-pg18-$$"

cleanup() {
  "$container_cli" rm -f "$container" >/dev/null 2>&1 || true
}
trap cleanup EXIT

"$container_cli" run -d --name "$container" \
  -e POSTGRES_PASSWORD=postgres \
  -p 127.0.0.1::5432 \
  postgres:18 >/dev/null

for _ in $(seq 1 60); do
  if "$container_cli" exec "$container" pg_isready -U postgres -d postgres >/dev/null 2>&1; then
    break
  fi
  sleep 1
done
if ! "$container_cli" exec "$container" pg_isready -U postgres -d postgres >/dev/null 2>&1; then
  echo "PostgreSQL 18 test container did not become ready" >&2
  exit 1
fi

published_port=$($container_cli port "$container" 5432/tcp | awk -F: 'END {print $NF}')
if [[ ! "$published_port" =~ ^[0-9]+$ ]]; then
  echo "Could not determine PostgreSQL 18 test port" >&2
  exit 1
fi

cd "$repo_dir/src/backend"
ADALQARAU_MIGRATION_INTEGRATION_DSN="postgres://postgres:postgres@127.0.0.1:${published_port}/postgres?sslmode=disable" \
ADALQARAU_MIGRATION_INTEGRATION_PSQL_CONTAINER="$container" \
ADALQARAU_CONTAINER_CLI="$container_cli" \
  go test -count=1 -run '^TestJointBidderArityPreflightOnPreviousReleasePostgres18$' \
  ./internal/infrastructure/migrations

go test -count=1 -run '^TestJointBiddersDeploymentFencesOlderBinariesBeforeMigration$' ./internal/db
