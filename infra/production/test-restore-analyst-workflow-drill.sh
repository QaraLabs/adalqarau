#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
restore_script="$script_dir/restore-analyst-workflow-drill.sh"
bash -n "$restore_script"

test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT
archive="$test_root/archive"
stub_dir="$test_root/bin"
mkdir -m 0700 "$archive"
mkdir "$stub_dir"

files=(metadata.txt row_counts.csv authula_row_counts.csv application.dump authula.dump roles.sql workflow_state.csv
  indicator_events.csv indicator_feedback.csv suspicious_contract_verdicts.csv
  suspicious_contract_verdict_history.csv indicator_weight_history.csv indicator_weights.csv
  sequence_state.csv export_objects.csv)
for file in "${files[@]}"; do
  : >"$archive/$file"
done
cat >"$archive/metadata.txt" <<'EOF'
archive_format=1
application_database=adalqarau
authula_database=authula
migration_head=20260801090000
EOF
printf 'dataset,row_count\nindicator_weights,3\n' >"$archive/row_counts.csv"
printf 'dataset,row_count\npublic.users,1\n' >"$archive/authula_row_counts.csv"
printf 'schemaname,sequencename,data_type,start_value,min_value,max_value,increment_by,cycle,cache_size,last_value\n' >"$archive/sequence_state.csv"
(cd "$archive" && sha256sum "${files[@]}" >SHA256SUMS)

cat >"$stub_dir/docker" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'docker %s\n' "$*" >>"$TEST_LOG"
case "$1" in
  network) exit 0 ;;
  run) echo fixture-container ;;
  port) echo '127.0.0.1:55432' ;;
  exec)
    input=$(cat)
    if [[ "$*" == *pg_isready* || "$*" == *'--file=/archive/roles.sql'* || "$*" == *pg_restore* ]]; then
      exit 0
    elif [[ "$*" == *'SHOW server_version_num'* ]]; then
      echo 180004
    elif [[ "$*" == *goose_db_version* ]]; then
      echo 20260801090000
    elif [[ "$input" == *pg_sequences* ]]; then
      cat "$TEST_ARCHIVE/sequence_state.csv"
    elif [[ "$input" == *accelerated_payments* ]]; then
      cat "$TEST_ARCHIVE/row_counts.csv"
    elif [[ "$input" == *string_agg\(* ]]; then
      cat "$TEST_ARCHIVE/authula_row_counts.csv"
    fi
    ;;
  rm) exit 0 ;;
esac
EOF
cat >"$stub_dir/pg_restore" <<'EOF'
#!/usr/bin/env bash
exit 0
EOF
chmod +x "$stub_dir/docker" "$stub_dir/pg_restore"

export TEST_LOG="$test_root/commands.log" TEST_ARCHIVE="$archive"
if PATH="$stub_dir:$PATH" CONTAINER_CLI=docker "$restore_script" "$archive" >/dev/null 2>&1; then
  echo "restore drill accepted missing role review confirmation" >&2
  exit 1
fi
[[ ! -e "$TEST_LOG" ]] || { echo "restore drill started commands before role review" >&2; exit 1; }

PATH="$stub_dir:$PATH" CONTAINER_CLI=docker CONFIRM_ROLES_REVIEWED=YES \
  "$restore_script" "$archive" >/dev/null
grep -q 'docker run -d --name adalqarau-restore-drill-' "$TEST_LOG"
grep -q 'docker network create --internal adalqarau-restore-drill-' "$TEST_LOG"
grep -q -- '--network adalqarau-restore-drill-' "$TEST_LOG"
! grep -q -- '-p ' "$TEST_LOG"
grep -q -- '-e POSTGRES_USER=restore_admin' "$TEST_LOG"
grep -q -- '--volume .*/archive:/archive:ro' "$TEST_LOG"
grep -q 'postgres:18.4@sha256:3a82e1f56c8f0f5616a11103ac3d47e632c3938698946a7ad26da0df1334744a' "$TEST_LOG"
grep -q -- '-c shared_preload_libraries=pg_stat_statements' "$TEST_LOG"
grep -q -- '-c max_wal_size=8GB -c maintenance_work_mem=512MB' "$TEST_LOG"
grep -q -- '--jobs=4' "$TEST_LOG"
[[ $(grep -c '^docker exec .* pg_restore --username=restore_admin ' "$TEST_LOG") -eq 2 ]]
grep -q '^docker rm -f -v adalqarau-restore-drill-' "$TEST_LOG"
grep -q '^docker network rm adalqarau-restore-drill-' "$TEST_LOG"

: >"$TEST_LOG"
keep_output=$(PATH="$stub_dir:$PATH" CONTAINER_CLI=docker CONFIRM_ROLES_REVIEWED=YES \
  KEEP_RESTORE_CONTAINER=YES "$restore_script" "$archive")
if grep -q -- '-p ' "$TEST_LOG"; then
  echo "preserved restore published a port" >&2
  exit 1
fi
! grep -q '^docker rm ' "$TEST_LOG"
! grep -q '^docker network rm ' "$TEST_LOG"
grep -q '^restore drill preserved: container=adalqarau-restore-drill-' <<<"$keep_output"
grep -q '^cleanup: docker rm -f -v adalqarau-restore-drill-' <<<"$keep_output"

cp "$archive/metadata.txt" "$test_root/metadata.valid"
sed -i 's/application_database=adalqarau/application_database=postgres/' "$archive/metadata.txt"
(cd "$archive" && sha256sum "${files[@]}" >SHA256SUMS)
if PATH="$stub_dir:$PATH" CONTAINER_CLI=docker CONFIRM_ROLES_REVIEWED=YES \
  "$restore_script" "$archive" >/dev/null 2>&1; then
  echo "restore drill accepted a reserved database name" >&2
  exit 1
fi

cp "$test_root/metadata.valid" "$archive/metadata.txt"
(cd "$archive" && sha256sum "${files[@]}" >SHA256SUMS)
echo "analyst workflow restore drill tests passed"
