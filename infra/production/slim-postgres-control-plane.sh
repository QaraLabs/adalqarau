#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "slim PostgreSQL: $*" >&2
  exit 1
}

[[ $# -ge 1 && $# -le 2 ]] || fail "usage: $0 inventory | archive /absolute/output-dir"
action=$1
[[ "$action" == "inventory" || "$action" == "archive" ]] || fail "action must be inventory or archive"
[[ -n "${APPLICATION_DATABASE_URL:-}" ]] || fail "APPLICATION_DATABASE_URL is required"

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
readiness_file=${SLIM_READINESS_FILE:-$script_dir/slim-postgres-readiness.tsv}
[[ -f "$readiness_file" ]] || fail "readiness inventory not found: $readiness_file"
for command in psql pg_dump pg_dumpall sha256sum awk sort; do
  command -v "$command" >/dev/null || fail "$command is required"
done

allowed_tables=(
  public.goose_db_version
  public.users
  public.user_roles
  public.regions
  public.ref_trade_methods
  public.service_config
  public.indicator_access_flags
  public.e2e_test_credentials
  public.e2e_test_suite_owner
  public.e2e_test_runs
  public.e2e_test_sessions
  public.e2e_test_run_leases
  public.e2e_login_rate_limits
  public.e2e_test_objects
  public.e2e_company_reports
  public.unload_requests
  public.company_reports
  public.scheduled_runs
  public.operational_process_heartbeats
  public.contract_sync_runs
  public.contract_sync_chunks
  public.archival_contract_sync_tasks
  public.tender_participant_sync_queue
  public.cron_info
  public.suspicious_recalculation_state
  public.clickhouse_generations
  public.clickhouse_module_routes
)

table_values=
count_sql=
for table in "${allowed_tables[@]}"; do
  schema=${table%%.*}
  name=${table#*.}
  [[ -z "$table_values" ]] || table_values+=","
  table_values+="('$schema','$name')"
  [[ -z "$count_sql" ]] || count_sql+=" UNION ALL "
  count_sql+="SELECT '$table'::text AS dataset, count(*)::bigint AS row_count FROM $schema.$name"
done

query() {
  psql "$APPLICATION_DATABASE_URL" --no-psqlrc --set=ON_ERROR_STOP=1 --tuples-only --no-align "$@"
}

query_csv() {
  psql "$APPLICATION_DATABASE_URL" --no-psqlrc --set=ON_ERROR_STOP=1 --csv "$@"
}

auth_query() {
  psql "$AUTHULA_DATABASE_URL" --no-psqlrc --set=ON_ERROR_STOP=1 --tuples-only --no-align "$@"
}

missing=$(query --command="WITH required(schema_name, table_name) AS (VALUES $table_values)
SELECT schema_name || '.' || table_name FROM required
WHERE to_regclass(format('%I.%I', schema_name, table_name)) IS NULL ORDER BY 1;")

external_fks=$(query --command="WITH allowed(schema_name, table_name) AS (VALUES $table_values)
SELECT ns.nspname || '.' || src.relname || ' -> ' || nt.nspname || '.' || dst.relname
FROM pg_constraint con
JOIN pg_class src ON src.oid = con.conrelid
JOIN pg_namespace ns ON ns.oid = src.relnamespace
JOIN pg_class dst ON dst.oid = con.confrelid
JOIN pg_namespace nt ON nt.oid = dst.relnamespace
JOIN allowed a ON a.schema_name = ns.nspname AND a.table_name = src.relname
LEFT JOIN allowed b ON b.schema_name = nt.nspname AND b.table_name = dst.relname
WHERE con.contype = 'f' AND b.table_name IS NULL ORDER BY 1;")

bad_routes=$(query --command="SELECT r.module || ':' || r.backend || ':' || COALESCE(g.status, 'missing-generation')
FROM clickhouse_module_routes r
LEFT JOIN clickhouse_generations g ON g.module = r.module AND g.id = r.generation_id
WHERE r.backend <> 'clickhouse' OR g.status IS DISTINCT FROM 'ready' ORDER BY r.module;")

declared_blockers=$(awk -F '\t' '!/^#/ && NF >= 2 && $2 != "clickhouse" { print $1 ":" $2 ":" $3 }' "$readiness_file" | sort)

blocked=false
report_group() {
  local title=$1 content=$2
  if [[ -n "$content" ]]; then
    blocked=true
    echo "$title"
    while IFS= read -r line; do echo "  - $line"; done <<<"$content"
  fi
}

report_group "missing allowlisted tables:" "$missing"
report_group "allowlisted tables with foreign keys to excluded tables:" "$external_fks"
report_group "configured ClickHouse routes that are not ready:" "$bad_routes"
report_group "declared runtime blockers:" "$declared_blockers"

if [[ "$blocked" == true ]]; then
  echo "slim PostgreSQL cutover gate: BLOCKED"
  [[ "$action" == "inventory" ]] && exit 2
  fail "archive refused while the cutover gate is blocked"
fi
echo "slim PostgreSQL cutover gate: READY"

[[ "$action" == "archive" ]] || exit 0
[[ $# -eq 2 ]] || fail "archive requires an absolute output directory"
[[ -n "${AUTHULA_DATABASE_URL:-}" ]] || fail "AUTHULA_DATABASE_URL is required for archive"
output_dir=$2
[[ "$output_dir" == /* ]] || fail "output directory must be absolute"
[[ ! -e "$output_dir" ]] || fail "output directory already exists: $output_dir"
mkdir -m 0700 "$output_dir"

dump_args=(--format=custom --no-owner --no-privileges --file="$output_dir/application.dump")
for table in "${allowed_tables[@]}"; do dump_args+=(--table="$table"); done
pg_dump "$APPLICATION_DATABASE_URL" "${dump_args[@]}"
pg_dump "$AUTHULA_DATABASE_URL" --format=custom --create --no-owner --no-privileges \
  --file="$output_dir/authula.dump"
pg_dumpall --database="$APPLICATION_DATABASE_URL" --roles-only --no-role-passwords >"$output_dir/roles.sql"

query --command="SELECT pg_get_functiondef(p.oid) || E'\\nALTER FUNCTION ' || p.oid::regprocedure::text ||
       ' OWNER TO ' || quote_ident(pg_get_userbyid(p.proowner)) || ';'
FROM unnest(ARRAY[
  'public.claim_e2e_test_suite_owner(uuid,integer,interval)'::regprocedure,
  'public.complete_e2e_run_recovery(uuid,integer)'::regprocedure,
  'public.enforce_e2e_principal_singleton_binding()'::regprocedure,
  'public.heartbeat_e2e_test_suite_owner(uuid,integer,interval)'::regprocedure,
  'public.release_e2e_test_suite_owner(uuid,integer)'::regprocedure,
  'public.start_e2e_run_recovery(uuid,integer)'::regprocedure,
  'public.validate_e2e_provenance()'::regprocedure
]) AS routine
JOIN pg_proc p ON p.oid = routine
ORDER BY p.oid::regprocedure::text;" >"$output_dir/routines.sql"
cat >>"$output_dir/routines.sql" <<'SQL'
REVOKE EXECUTE ON FUNCTION public.claim_e2e_test_suite_owner(uuid, integer, interval) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.complete_e2e_run_recovery(uuid, integer) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.heartbeat_e2e_test_suite_owner(uuid, integer, interval) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.release_e2e_test_suite_owner(uuid, integer) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.start_e2e_run_recovery(uuid, integer) FROM PUBLIC;
SQL

query_csv --command="SELECT dataset, row_count FROM ($count_sql) counts ORDER BY dataset;" \
  >"$output_dir/row_counts.csv"
query_csv --command="WITH allowed(schema_name, table_name) AS (VALUES $table_values)
SELECT sn.nspname AS schemaname, seq.relname AS sequencename, ps.last_value
FROM pg_class seq
JOIN pg_namespace sn ON sn.oid = seq.relnamespace
JOIN pg_sequences ps ON ps.schemaname = sn.nspname AND ps.sequencename = seq.relname
JOIN pg_depend d ON d.classid = 'pg_class'::regclass AND d.objid = seq.oid AND d.deptype IN ('a','i')
JOIN pg_class tbl ON tbl.oid = d.refobjid
JOIN pg_namespace tn ON tn.oid = tbl.relnamespace
JOIN allowed a ON a.schema_name = tn.nspname AND a.table_name = tbl.relname
WHERE seq.relkind = 'S' ORDER BY 1,2;" \
  >"$output_dir/sequence_state.csv"

migration_head=$(query --command='SELECT COALESCE(max(version_id) FILTER (WHERE is_applied), 0) FROM public.goose_db_version')
application_database=$(query --command='SELECT current_database()')
authula_database=$(auth_query --command='SELECT current_database()')
for database in "$application_database" "$authula_database"; do
  [[ "$database" =~ ^[a-zA-Z_][a-zA-Z0-9_-]*$ ]] || fail "unsafe database name: $database"
  [[ "$database" != "postgres" && "$database" != template* ]] || fail "reserved database name: $database"
done
[[ "$application_database" != "$authula_database" ]] || fail "application and Authula databases must differ"
{
  echo "archive_format=1"
  echo "application_database=$application_database"
  echo "authula_database=$authula_database"
  echo "migration_head=$migration_head"
  echo "created_at=$(date -u +%Y-%m-%dT%H:%M:%SZ)"
} >"$output_dir/metadata.txt"
cp "$readiness_file" "$output_dir/readiness.tsv"
(cd "$output_dir" && sha256sum application.dump authula.dump roles.sql routines.sql row_counts.csv sequence_state.csv metadata.txt readiness.tsv >SHA256SUMS)
echo "slim PostgreSQL archive created: $output_dir"
