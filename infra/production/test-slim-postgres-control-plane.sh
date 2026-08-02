#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
operator="$script_dir/slim-postgres-control-plane.sh"
restore="$script_dir/restore-slim-postgres-drill.sh"
bash -n "$operator"
bash -n "$restore"

test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT
stub_dir="$test_root/bin"
mkdir "$stub_dir"
cat >"$stub_dir/psql" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'psql %s\n' "$*" >>"$TEST_LOG"
case "$*" in
  *clickhouse_module_routes*) echo 'anomalous_prices:postgres:missing-generation' ;;
esac
EOF
for command in pg_dump pg_dumpall; do
  cat >"$stub_dir/$command" <<'EOF'
#!/usr/bin/env bash
printf '%s %s\n' "${0##*/}" "$*" >>"$TEST_LOG"
EOF
done
chmod +x "$stub_dir/psql" "$stub_dir/pg_dump" "$stub_dir/pg_dumpall"

export TEST_LOG="$test_root/commands.log"
if PATH="$stub_dir:$PATH" APPLICATION_DATABASE_URL=fixture \
  "$operator" archive "$test_root/archive" >"$test_root/output" 2>&1; then
  echo "operator accepted a blocked runtime" >&2
  exit 1
fi
grep -q 'slim PostgreSQL cutover gate: BLOCKED' "$test_root/output"
! grep -q '^pg_dump ' "$TEST_LOG"

archive="$test_root/restore-archive"
mkdir "$archive"
printf 'fixture' >"$archive/application.dump"
printf 'fixture' >"$archive/authula.dump"
: >"$archive/roles.sql"
: >"$archive/routines.sql"
printf 'dataset,row_count\npublic.users,1\n' >"$archive/row_counts.csv"
printf 'schemaname,sequencename,last_value\n' >"$archive/sequence_state.csv"
printf 'archive_format=1\nmigration_head=1\n' >"$archive/metadata.txt"
printf 'component\tbackend\tnote\n' >"$archive/readiness.tsv"
(cd "$archive" && sha256sum application.dump authula.dump roles.sql routines.sql row_counts.csv sequence_state.csv metadata.txt readiness.tsv >SHA256SUMS)

cat >"$stub_dir/docker" <<'EOF'
#!/usr/bin/env bash
set -euo pipefail
printf 'docker %s\n' "$*" >>"$TEST_LOG"
case "$1" in
  network|run|rm) exit 0 ;;
  exec)
    case "$*" in
      *'SHOW server_version_num'*) echo 180001 ;;
      *'SELECT dataset, row_count'*) printf 'dataset,row_count\npublic.users,1\n' ;;
      *'SELECT sn.nspname AS schemaname'*) printf 'schemaname,sequencename,last_value\n' ;;
      *'SELECT count(*) FROM pg_class'*) echo 0 ;;
    esac
    ;;
esac
EOF
chmod +x "$stub_dir/docker"
: >"$TEST_LOG"
PATH="$stub_dir:$PATH" CONTAINER_CLI=docker CONFIRM_ROLES_REVIEWED=YES "$restore" "$archive" >/dev/null
grep -q 'network create --internal' "$TEST_LOG"
grep -q 'postgres:18' "$TEST_LOG"
! grep -q -- '-p ' "$TEST_LOG"
[[ $(grep -c 'pg_restore .*application.dump' "$TEST_LOG") -eq 3 ]]
grep -q 'psql .*--file=/archive/routines.sql' "$TEST_LOG"
grep -q 'pg_restore .*authula.dump' "$TEST_LOG"
grep -q '^docker rm -f -v ' "$TEST_LOG"
grep -q '^docker network rm ' "$TEST_LOG"
echo "slim PostgreSQL operator tests passed"
