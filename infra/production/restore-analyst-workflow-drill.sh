#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "restore drill failed: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || fail "usage: CONFIRM_ROLES_REVIEWED=YES $0 /absolute/archive-dir"
[[ "${CONFIRM_ROLES_REVIEWED:-}" == "YES" ]] || fail "review roles.sql and set CONFIRM_ROLES_REVIEWED=YES"

archive_dir=$1
[[ "$archive_dir" == /* ]] || fail "archive directory must be absolute"
keep_restore=${KEEP_RESTORE_CONTAINER:-NO}
[[ "$keep_restore" == "YES" || "$keep_restore" == "NO" ]] || fail "KEEP_RESTORE_CONTAINER must be YES or NO"

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
verify_script="$script_dir/verify-analyst-workflow-archive.sh"
container_cli=${CONTAINER_CLI:-docker}
for command in "$container_cli" cmp mktemp sed; do
  command -v "$command" >/dev/null || fail "$command is required"
done

"$verify_script" "$archive_dir"

metadata_value() {
  local key=$1
  local -a values
  mapfile -t values < <(sed -n "s/^${key}=//p" "$archive_dir/metadata.txt")
  [[ ${#values[@]} -eq 1 && -n "${values[0]}" ]] || fail "metadata must contain exactly one $key"
  printf '%s' "${values[0]}"
}

app_db=$(metadata_value application_database)
authula_db=$(metadata_value authula_database)
expected_head=$(metadata_value migration_head)
for database in "$app_db" "$authula_db"; do
  [[ "$database" =~ ^[a-zA-Z_][a-zA-Z0-9_-]*$ ]] || fail "unsafe database name in metadata: $database"
  [[ "$database" != "postgres" && "$database" != "restore_admin" && "$database" != template* ]] ||
    fail "reserved database name in metadata: $database"
done
[[ "$app_db" != "$authula_db" ]] || fail "application and Authula database names must differ"
[[ "$expected_head" =~ ^[0-9]+$ ]] || fail "invalid migration head in metadata"
grep -Fq 'restore_admin' "$archive_dir/roles.sql" && fail "roles.sql conflicts with the isolated restore_admin role"

work_dir=$(mktemp -d)
container="adalqarau-restore-drill-$$_$RANDOM"
network="${container}-network"
password="restore-$RANDOM-$RANDOM"
container_started=false
network_created=false
preserve_restore=false
cleanup() {
  if [[ "$container_started" == true && "$preserve_restore" != true ]]; then
    "$container_cli" rm -f -v "$container" >/dev/null 2>&1 || true
  fi
  if [[ "$network_created" == true && "$preserve_restore" != true ]]; then
    "$container_cli" network rm "$network" >/dev/null 2>&1 || true
  fi
  rm -rf -- "$work_dir"
}
trap cleanup EXIT

echo "restore drill: starting isolated PostgreSQL 18"
"$container_cli" network create --internal "$network" >/dev/null
network_created=true
"$container_cli" run -d --name "$container" \
  --network "$network" \
  -e POSTGRES_USER=restore_admin \
  -e POSTGRES_PASSWORD="$password" \
  -e POSTGRES_DB=postgres \
  --volume "$archive_dir:/archive:ro" \
  postgres:18.4@sha256:3a82e1f56c8f0f5616a11103ac3d47e632c3938698946a7ad26da0df1334744a \
  -c shared_preload_libraries=pg_stat_statements \
  -c max_wal_size=8GB \
  -c maintenance_work_mem=512MB >/dev/null
container_started=true

for _ in $(seq 1 60); do
  "$container_cli" exec "$container" pg_isready -U restore_admin -d postgres >/dev/null 2>&1 && break
  sleep 1
done
"$container_cli" exec "$container" pg_isready -U restore_admin -d postgres >/dev/null
echo "restore drill: restoring roles and databases"

"$container_cli" exec "$container" psql --no-psqlrc --set=ON_ERROR_STOP=1 \
  --username=restore_admin --dbname=postgres --file=/archive/roles.sql >/dev/null
for dump in application authula; do
  "$container_cli" exec "$container" pg_restore --username=restore_admin \
    --jobs=4 --exit-on-error --clean --if-exists --create --dbname=postgres \
    "/archive/$dump.dump" >/dev/null
done

server_version=$("$container_cli" exec "$container" psql --no-psqlrc --tuples-only --no-align \
  --username=restore_admin --dbname=postgres --command='SHOW server_version_num')
[[ "$server_version" =~ ^18[0-9]{4}$ ]] || fail "restore target is not PostgreSQL 18"

restored_head=$("$container_cli" exec "$container" psql --no-psqlrc --tuples-only --no-align \
  --username=restore_admin --dbname="$app_db" \
  --command='SELECT COALESCE(max(version_id) FILTER (WHERE is_applied), 0) FROM public.goose_db_version')
[[ "$restored_head" == "$expected_head" ]] || fail "migration head differs: expected $expected_head, restored $restored_head"

"$container_cli" exec -i "$container" psql --no-psqlrc --quiet \
  --username=restore_admin --dbname="$app_db" >"$work_dir/row_counts.csv" <<'SQL'
COPY (
  SELECT dataset, row_count
  FROM (
    SELECT 'accelerated_payments'::text AS dataset, count(*)::bigint AS row_count FROM indicators.accelerated_payments
    UNION ALL SELECT 'anomalous_prices', count(*) FROM indicators.anomalous_prices
    UNION ALL SELECT 'contract_fragmentation', count(*) FROM indicators.contract_fragmentation
    UNION ALL SELECT 'contract_sum_increase', count(*) FROM indicators.contract_sum_increase
    UNION ALL SELECT 'duplicate_plan_costs', count(*) FROM indicators.duplicate_plan_costs
    UNION ALL SELECT 'minimal_dumping', count(*) FROM indicators.minimal_dumping
    UNION ALL SELECT 'seasonal_year_end_spike', count(*) FROM indicators.seasonal_year_end_spike
    UNION ALL SELECT 'super_dumping', count(*) FROM indicators.super_dumping
    UNION ALL SELECT 'unit_quantity_anomalies', count(*) FROM indicators.unit_quantity_anomalies
    UNION ALL SELECT 'joint_bidders_2', count(*) FROM partnerships.joint_bidders_2_workflow
    UNION ALL SELECT 'joint_bidders_3', count(*) FROM partnerships.joint_bidders_3_workflow
    UNION ALL SELECT 'joint_bidders_4', count(*) FROM partnerships.joint_bidders_4_years
    UNION ALL SELECT 'partnership_intensity', count(*) FROM partnerships.partnership_intensity_years
    UNION ALL SELECT 'indicator_events', count(*) FROM public.indicator_events
    UNION ALL SELECT 'indicator_feedback', count(*) FROM public.indicator_feedback
    UNION ALL SELECT 'suspicious_contract_verdicts', count(*) FROM public.suspicious_contract_verdicts
    UNION ALL SELECT 'suspicious_contract_verdict_history', count(*) FROM public.suspicious_contract_verdict_history
    UNION ALL SELECT 'indicator_weight_history', count(*) FROM public.indicator_weight_history
    UNION ALL SELECT 'indicator_weights', count(*) FROM public.indicator_weights
    UNION ALL SELECT 'acts', count(*) FROM public.acts
    UNION ALL SELECT 'archival_contract_sync_tasks', count(*) FROM public.archival_contract_sync_tasks
    UNION ALL SELECT 'company', count(*) FROM public.company
    UNION ALL SELECT 'contract_payments', count(*) FROM public.contract_payments
    UNION ALL SELECT 'contract_plans', count(*) FROM public.contract_plans
    UNION ALL SELECT 'contract_sync_chunks', count(*) FROM public.contract_sync_chunks
    UNION ALL SELECT 'contract_sync_runs', count(*) FROM public.contract_sync_runs
    UNION ALL SELECT 'contracts', count(*) FROM public.contracts
    UNION ALL SELECT 'enstru_price_data', count(*) FROM public.enstru_price_data
    UNION ALL SELECT 'goose_db_version', count(*) FROM public.goose_db_version
    UNION ALL SELECT 'ref_enstru_registry', count(*) FROM public.ref_enstru_registry
    UNION ALL SELECT 'ref_trade_methods', count(*) FROM public.ref_trade_methods
    UNION ALL SELECT 'regions', count(*) FROM public.regions
    UNION ALL SELECT 'scheduled_runs', count(*) FROM public.scheduled_runs
    UNION ALL SELECT 'service_config', count(*) FROM public.service_config
    UNION ALL SELECT 'suspicious_recalculation_state', count(*) FROM public.suspicious_recalculation_state
    UNION ALL SELECT 'tender_participant_sync_queue', count(*) FROM public.tender_participant_sync_queue
    UNION ALL SELECT 'tender_participants', count(*) FROM public.tender_participants
    UNION ALL SELECT 'unload_requests', count(*) FROM public.unload_requests
    UNION ALL SELECT 'user_roles', count(*) FROM public.user_roles
    UNION ALL SELECT 'users', count(*) FROM public.users
    UNION ALL SELECT 'export_objects', count(*) FROM (
      SELECT publication_key FROM public.unload_requests WHERE publication_bucket IS NOT NULL AND publication_key IS NOT NULL
      UNION ALL
      SELECT staging_key FROM public.unload_requests WHERE staging_bucket IS NOT NULL AND staging_key IS NOT NULL
    ) objects
  ) counts
  ORDER BY dataset
) TO STDOUT WITH (FORMAT csv, HEADER true);
SQL
cmp "$archive_dir/row_counts.csv" "$work_dir/row_counts.csv" >/dev/null || fail "restored application row counts differ from archive"

"$container_cli" exec -i "$container" psql --no-psqlrc --quiet --csv \
  --set=ON_ERROR_STOP=1 --username=restore_admin --dbname="$authula_db" \
  >"$work_dir/authula_row_counts.csv" <<'SQL'
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;

SELECT string_agg(
  format(
    'SELECT %L AS dataset, count(*)::bigint AS row_count FROM %I.%I',
    n.nspname || '.' || c.relname,
    n.nspname,
    c.relname
  ),
  E'\nUNION ALL\n'
) || E'\nORDER BY dataset;'
FROM pg_class c
JOIN pg_namespace n ON n.oid = c.relnamespace
WHERE c.relkind = 'r'
  AND n.nspname NOT IN ('pg_catalog', 'information_schema')
  AND n.nspname !~ '^pg_toast'
  AND n.nspname !~ '^pg_temp_'
\gexec

COMMIT;
SQL
cmp "$archive_dir/authula_row_counts.csv" "$work_dir/authula_row_counts.csv" >/dev/null || fail "restored Authula row counts differ from archive"

"$container_cli" exec -i "$container" psql --no-psqlrc --quiet \
  --username=restore_admin --dbname="$app_db" >"$work_dir/sequence_state.csv" <<'SQL'
COPY (
  SELECT schemaname, sequencename, data_type, start_value, min_value, max_value,
         increment_by, cycle, cache_size, last_value
  FROM pg_sequences
  WHERE schemaname IN ('public', 'indicators', 'partnerships')
  ORDER BY schemaname, sequencename
) TO STDOUT WITH (FORMAT csv, HEADER true);
SQL
cmp "$archive_dir/sequence_state.csv" "$work_dir/sequence_state.csv" >/dev/null || fail "restored sequence state differs from archive"

if [[ "$keep_restore" == "YES" ]]; then
  preserve_restore=true
fi

echo "restore drill passed: PostgreSQL 18, application and Authula dumps, migration head, row counts, and sequences"
if [[ "$keep_restore" == "YES" ]]; then
  echo "restore drill preserved: container=$container network=$network"
  echo "cleanup: docker rm -f -v $container && docker network rm $network"
fi
