#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "slim PostgreSQL restore drill: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || fail "usage: CONFIRM_ROLES_REVIEWED=YES $0 /absolute/archive-dir"
[[ "${CONFIRM_ROLES_REVIEWED:-}" == "YES" ]] || fail "review roles.sql and set CONFIRM_ROLES_REVIEWED=YES"
archive_dir=$1
[[ "$archive_dir" == /* && -d "$archive_dir" ]] || fail "archive directory must be absolute and exist"
for file in application.dump authula.dump roles.sql routines.sql row_counts.csv sequence_state.csv metadata.txt readiness.tsv SHA256SUMS; do
  [[ -f "$archive_dir/$file" ]] || fail "missing $file"
done
(cd "$archive_dir" && sha256sum --check --strict SHA256SUMS >/dev/null) || fail "archive checksum verification failed"

container_cli=${CONTAINER_CLI:-docker}
for command in "$container_cli" cmp mktemp; do
  command -v "$command" >/dev/null || fail "$command is required"
done
work_dir=$(mktemp -d)
container="adalqarau-slim-pg18-$$_$RANDOM"
network="$container-network"
password="restore-$RANDOM-$RANDOM"
started=false
network_created=false
cleanup() {
  [[ "$started" == false ]] || "$container_cli" rm -f -v "$container" >/dev/null 2>&1 || true
  [[ "$network_created" == false ]] || "$container_cli" network rm "$network" >/dev/null 2>&1 || true
  rm -rf -- "$work_dir"
}
trap cleanup EXIT

"$container_cli" network create --internal "$network" >/dev/null
network_created=true
"$container_cli" run -d --name "$container" --network "$network" \
  -e POSTGRES_USER=restore_admin -e POSTGRES_PASSWORD="$password" -e POSTGRES_DB=postgres \
  --volume "$archive_dir:/archive:ro" postgres:18 >/dev/null
started=true
for _ in $(seq 1 60); do
  "$container_cli" exec "$container" pg_isready -U restore_admin -d postgres >/dev/null 2>&1 && break
  sleep 1
done
"$container_cli" exec "$container" pg_isready -U restore_admin -d postgres >/dev/null || fail "PostgreSQL did not become ready"
grep -Fq restore_admin "$archive_dir/roles.sql" && fail "roles.sql conflicts with restore_admin"
"$container_cli" exec "$container" psql --no-psqlrc --set=ON_ERROR_STOP=1 -U restore_admin -d postgres \
  --file=/archive/roles.sql >/dev/null
"$container_cli" exec "$container" createdb -U restore_admin adalqarau_slim
"$container_cli" exec "$container" pg_restore -U restore_admin --exit-on-error --no-owner --no-privileges \
  --section=pre-data -d adalqarau_slim /archive/application.dump >/dev/null
"$container_cli" exec "$container" psql --no-psqlrc --set=ON_ERROR_STOP=1 -U restore_admin \
  -d adalqarau_slim --file=/archive/routines.sql >/dev/null
for section in data post-data; do
  "$container_cli" exec "$container" pg_restore -U restore_admin --exit-on-error --no-owner --no-privileges \
    --section="$section" -d adalqarau_slim /archive/application.dump >/dev/null
done
"$container_cli" exec "$container" pg_restore -U restore_admin --exit-on-error --no-owner --no-privileges \
  --create -d postgres /archive/authula.dump >/dev/null

version=$("$container_cli" exec "$container" psql --no-psqlrc -At -U restore_admin -d postgres -c 'SHOW server_version_num')
[[ "$version" =~ ^18[0-9]{4}$ ]] || fail "restore target is not PostgreSQL 18"
count_sql=""
while IFS=, read -r dataset _; do
  [[ "$dataset" == "dataset" ]] && continue
  [[ "$dataset" =~ ^[a-z_][a-z0-9_]*\.[a-z_][a-z0-9_]*$ ]] || fail "unsafe dataset in row_counts.csv: $dataset"
  schema=${dataset%%.*}
  table=${dataset#*.}
  [[ -z "$count_sql" ]] || count_sql+=" UNION ALL "
  count_sql+="SELECT '$dataset'::text AS dataset, count(*)::bigint AS row_count FROM $schema.$table"
done <"$archive_dir/row_counts.csv"
[[ -n "$count_sql" ]] || fail "row_counts.csv has no datasets"
"$container_cli" exec "$container" psql --no-psqlrc --csv -U restore_admin -d adalqarau_slim \
  -c "SELECT dataset, row_count FROM ($count_sql) counts ORDER BY dataset" >"$work_dir/row_counts.csv"
cmp "$archive_dir/row_counts.csv" "$work_dir/row_counts.csv" >/dev/null || fail "restored row counts differ from archive"

"$container_cli" exec "$container" psql --no-psqlrc --csv -U restore_admin -d adalqarau_slim -c \
  "SELECT sn.nspname AS schemaname, seq.relname AS sequencename, ps.last_value
   FROM pg_class seq
   JOIN pg_namespace sn ON sn.oid = seq.relnamespace
   JOIN pg_sequences ps ON ps.schemaname=sn.nspname AND ps.sequencename=seq.relname
   JOIN pg_depend d ON d.classid='pg_class'::regclass AND d.objid=seq.oid AND d.deptype IN ('a','i')
   JOIN pg_class tbl ON tbl.oid=d.refobjid
   JOIN pg_namespace tn ON tn.oid=tbl.relnamespace
   WHERE seq.relkind='S' AND tn.nspname='public' ORDER BY 1,2" >"$work_dir/sequence_state.csv"
cmp "$archive_dir/sequence_state.csv" "$work_dir/sequence_state.csv" >/dev/null || fail "restored sequence state differs from archive"

bulk_count=$("$container_cli" exec "$container" psql --no-psqlrc -At -U restore_admin -d adalqarau_slim -c \
  "SELECT count(*) FROM pg_class c JOIN pg_namespace n ON n.oid=c.relnamespace WHERE c.relkind IN ('r','p') AND (n.nspname IN ('indicators','partnerships') OR (n.nspname='public' AND c.relname IN ('contracts','contract_plans','contract_payments','acts','tender_participants','company')))")
[[ "$bulk_count" == 0 ]] || fail "bulk data tables were restored into the slim database"
echo "slim PostgreSQL restore drill passed (PostgreSQL $version, isolated network, no published ports)"
