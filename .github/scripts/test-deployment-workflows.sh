#!/usr/bin/env bash
set -euo pipefail

ROOT=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
PROD="$ROOT/.github/workflows/backend-docker.yml"
PREVIEW="$ROOT/.github/workflows/backend-docker-preview.yml"
CI="$ROOT/.github/workflows/ci.yml"

for required in \
  'postgres-migration-preflight.sh' \
  '.adalqarau-15m-peak-wal-delta-bytes' \
  'POSTGRES_MIGRATION_RESERVE_BYTES_V1: "68719476736"' \
  'CONFIGURED_RESERVE_BYTES="${{ env.POSTGRES_MIGRATION_RESERVE_BYTES_V1 }}"' \
  'forward-recover-backend.sh' \
  'migration-started' \
  'MIGRATION_OVERALL_TIMEOUT=10m' \
  'MIGRATION_STATEMENT_TIMEOUT=5m'; do
  grep -Fq "$required" "$PROD"
done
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
reserve_line=$(line_of 'CONFIGURED_RESERVE_BYTES="${{ env.POSTGRES_MIGRATION_RESERVE_BYTES_V1 }}"')
preflight_line=$(line_of '"${{ env.REPO_DIR }}/.github/scripts/postgres-migration-preflight.sh"')
migration_line=$(line_of 'touch "$BACKUP_DIR/migration-started"')
completed_line=$(line_of 'touch "$BACKUP_DIR/migrations-completed"')
request_line=$(line_of 'SELECT min_free_space_bytes,packet_fixed_overhead_bytes,packet_wal_bytes_per_output_row FROM partnerships.joint_bidders_recalculation_request WHERE singleton')
attestation_line=$(line_of 'SELECT partnerships.attest_joint_bidders_capacity()')
if ! ((reserve_line < preflight_line && preflight_line < migration_line && migration_line < completed_line && completed_line < request_line && request_line < attestation_line)); then
  echo "deployment workflow preflight, migrator, and post-migration attestation ordering is unsafe" >&2
  exit 1
fi
if sed -n "1,${migration_line}p" "$PROD" | grep -Fq 'partnerships.joint_bidders_recalculation_request'; then
  echo "pre-migration workflow queries candidate-only joint-bidder state" >&2
  exit 1
fi

echo "Deployment workflow fixtures passed"
