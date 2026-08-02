#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
PROD="$ROOT/.github/workflows/backend-docker.yml"
PREVIEW="$ROOT/.github/workflows/backend-docker-preview.yml"
CI="$ROOT/.github/workflows/ci.yml"
COMPOSE="$ROOT/infra/stage/docker-compose.yml"
LOCAL_COMPOSE="$ROOT/src/backend/docker-compose.yaml"
POSTGRES_IMAGE='adalqarau-postgres:18-pg-cron-v1'
POSTGRES_DOCKERFILE="$ROOT/infra/stage/postgres/Dockerfile"
POSTGRES_INIT="$ROOT/infra/stage/postgres/init/01-create-authula-db.sql"
CLICKHOUSE_IMAGE='clickhouse/clickhouse-server:25.8-alpine@sha256:f40cd6034fb8c54dce6a85338750fbad79f387e2705e1991a85f2e7086b5b9ea'

grep -Eq '^FROM postgres:18\.4@sha256:[0-9a-f]{64}$' "$POSTGRES_DOCKERFILE"
grep -Fq 'postgresql-18-cron' "$POSTGRES_DOCKERFILE"
cmp "$POSTGRES_INIT" "$ROOT/src/backend/postgres/init/01-create-authula-db.sql"
grep -Fq './postgres/init:/docker-entrypoint-initdb.d:ro' "$COMPOSE"

for required in \
  'postgres-migration-preflight.sh' \
  'POSTGRES_IMAGE: adalqarau-postgres:18-pg-cron-v1' \
  'ensure-postgres-image.sh' \
  'docker-compose.rollback.yml' \
  '.adalqarau-15m-peak-wal-delta-bytes' \
  'POSTGRES_MIGRATION_RESERVE_BYTES_V1: "68719476736"' \
  'CONFIGURED_RESERVE_BYTES="${{ env.POSTGRES_MIGRATION_RESERVE_BYTES_V1 }}"' \
  'forward-recover-backend.sh' \
  'migration-started' \
  'MIGRATION_OVERALL_TIMEOUT=10m' \
  'MIGRATION_STATEMENT_TIMEOUT=5m'; do
  grep -Fq "$required" "$PROD"
done

service_block() {
  local compose_file=$1 service=$2
  awk -v heading="  ${service}:" '
    $0 == heading { inside=1 }
    inside && $0 != heading && $0 ~ /^  [[:alnum:]_-]+:$/ { exit }
    inside { print }
  ' "$compose_file"
}

for compose_file in "$COMPOSE" "$LOCAL_COMPOSE"; do
  block=$(service_block "$compose_file" clickhouse)
  grep -Fq "image: $CLICKHOUSE_IMAGE" <<<"$block"
  grep -Fq 'profiles: ["analytics"]' <<<"$block"
  grep -Fq 'CLICKHOUSE_PASSWORD: ${CLICKHOUSE_PASSWORD:-}' <<<"$block"
  grep -Fq "clickhouse-client" <<<"$block"
  grep -Fq 'clickhouse_data:/var/lib/clickhouse' <<<"$block"
  grep -Fq 'cpus: "1.0"' <<<"$block"
  grep -Fq 'memory: 1536M' <<<"$block"
  if grep -Eq '^[[:space:]]+ports:' <<<"$block"; then
    echo "ClickHouse publishes a host port in $compose_file" >&2
    exit 1
  fi
  grep -Fq 'clickhouse_data:' "$compose_file"
  grep -Fq 'CLICKHOUSE_PILOT_ENABLED: ${CLICKHOUSE_PILOT_ENABLED:-false}' "$compose_file"
  grep -Fq 'CLICKHOUSE_ENDPOINT: ${CLICKHOUSE_ENDPOINT:-http://clickhouse:8123}' "$compose_file"
done
diff -u <(service_block "$COMPOSE" clickhouse) <(service_block "$LOCAL_COMPOSE" clickhouse)

for required in \
  'Provision and verify ClickHouse' \
  'CLICKHOUSE_PASSWORD must be set in the protected production .env' \
  'pull clickhouse' \
  'up -d --no-deps --no-build clickhouse' \
  'clickhouse-started' \
  'clickhouse-verified' \
  'previous-clickhouse-id' \
  'restore_clickhouse' \
  'rm -f clickhouse' \
  'Candidate API and ClickHouse are stably healthy'; do
  grep -Fq "$required" "$PROD"
done
if grep -Eq 'clickhouse.*(down -v|volume rm)|(down -v|volume rm).*clickhouse' "$PROD"; then
  echo "deployment workflow can remove ClickHouse data" >&2
  exit 1
fi

[[ $(grep -Fc '"infra/stage/**"' "$CI") -eq 2 ]] || {
  echo "infra/stage changes do not trigger backend and generation checks" >&2
  exit 1
}
for compose_file in "$COMPOSE" "$LOCAL_COMPOSE"; do
  grep -Fq "image: $POSTGRES_IMAGE" "$compose_file"
  grep -Fq 'pull_policy: never' "$compose_file"
  if grep -Eq '^[[:space:]]+image:[[:space:]]+(docker\.io/library/)?postgres:' "$compose_file"; then
    echo "compose file can replace the custom pg_cron image with official PostgreSQL: $compose_file" >&2
    exit 1
  fi
done
if grep -Eq 'docker (compose .* )?pull .*postgres|docker compose .*pull db' "$PROD" "$PREVIEW"; then
  echo "deployment workflow pulls PostgreSQL" >&2
  exit 1
fi
for required in \
  'Disable preview deployment for migration-bearing changes' \
  'PREVIEW_DEPLOY_ALLOWED=false' \
  'src/backend/migrations' \
  "if: env.PREVIEW_DEPLOY_ALLOWED == 'true'"; do
  grep -Fq "$required" "$PREVIEW"
done

grep -Fq 'PR_TITLE: ${{ github.event.pull_request.title }}' "$CI"
grep -Fq "printf '%s\\n' \"\$PR_TITLE\"" "$CI"
if grep -Fq 'echo "${{ github.event.pull_request.title }}"' "$CI"; then
  echo "CI workflow directly interpolates an untrusted PR title into shell" >&2
  exit 1
fi

if grep -Eq 'MIGRATION_(OVERALL|STATEMENT)_TIMEOUT=(0|[0-4][ms])' "$PROD" "$PREVIEW"; then
  echo "deployment workflow weakens migration timeouts" >&2
  exit 1
fi

line_of() {
  grep -nF "$1" "$PROD" | head -1 | cut -d: -f1
}
clickhouse_marker_line=$(line_of 'touch "$BACKUP_DIR/clickhouse-started"')
clickhouse_start_line=$(line_of 'up -d --no-deps --no-build clickhouse')
reserve_line=$(line_of 'CONFIGURED_RESERVE_BYTES="${{ env.POSTGRES_MIGRATION_RESERVE_BYTES_V1 }}"')
preflight_line=$(line_of '"${{ env.REPO_DIR }}/.github/scripts/postgres-migration-preflight.sh"')
migration_line=$(line_of 'touch "$BACKUP_DIR/migration-started"')
completed_line=$(line_of 'touch "$BACKUP_DIR/migrations-completed"')
request_line=$(line_of 'SELECT min_free_space_bytes,packet_fixed_overhead_bytes,packet_wal_bytes_per_output_row FROM partnerships.joint_bidders_recalculation_request WHERE singleton')
attestation_line=$(line_of 'SELECT partnerships.attest_joint_bidders_capacity()')
if ! ((clickhouse_marker_line < clickhouse_start_line && clickhouse_start_line < reserve_line && reserve_line < preflight_line && preflight_line < migration_line && migration_line < completed_line && completed_line < request_line && request_line < attestation_line)); then
  echo "deployment workflow preflight, migrator, and post-migration attestation ordering is unsafe" >&2
  exit 1
fi
if sed -n "1,${migration_line}p" "$PROD" | grep -Fq 'partnerships.joint_bidders_recalculation_request'; then
  echo "pre-migration workflow queries candidate-only joint-bidder state" >&2
  exit 1
fi
migration_recovery_line=$(line_of 'if [ -f "$BACKUP_DIR/migration-started" ]; then')
pre_migration_restore_line=$(line_of 'restore_clickhouse || RESTORE_FAILED=1')
if ! ((migration_recovery_line < pre_migration_restore_line)); then
  echo "post-migration recovery can fall through to ClickHouse rollback" >&2
  exit 1
fi
sed -n "${migration_recovery_line},${pre_migration_restore_line}p" "$PROD" | grep -Fq 'exit 0'

"$ROOT/.github/scripts/test-ensure-postgres-image.sh"
"$ROOT/infra/production/test-clickhouse-anomalous-generation.sh"

echo "Deployment workflow fixtures passed"
