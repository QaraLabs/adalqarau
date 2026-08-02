#!/usr/bin/env bash
set -euo pipefail

ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT
SCRIPT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/forward-recover-backend.sh
mkdir -p "$ROOT/backup" "$ROOT/project"
touch "$ROOT/compose.yml"

if "$SCRIPT" "$ROOT/backup" "$ROOT/compose.yml" "$ROOT/project" >/dev/null 2>&1; then
  echo "forward recovery accepted missing migration-started marker" >&2
  exit 1
fi

for required in \
  'previous-image-id' \
  'candidate-image-ref' \
  'MIGRATION_OVERALL_TIMEOUT=10m' \
  'MIGRATION_STATEMENT_TIMEOUT=5m' \
  'assert-no-backend-writers.sh' \
  'candidate-verified' \
  'pre-migration image' \
  'pull clickhouse' \
  'up -d --no-deps --no-build clickhouse' \
  'candidate ClickHouse did not reach stable readiness'; do
  grep -Fq "$required" "$SCRIPT"
done

if grep -Eq 'down -v|volume rm|goose[[:space:]]+down|MIGRATION_(OVERALL|STATEMENT)_TIMEOUT=(0|[0-4][ms])' "$SCRIPT"; then
  echo "forward recovery contains destructive rollback or weakened timeout semantics" >&2
  exit 1
fi

echo "Forward-recovery fail-closed fixture tests passed"
