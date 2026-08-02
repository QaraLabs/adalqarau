#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: APP_DATABASE_URL=... AUTHULA_DATABASE_URL=... CONFIRM_WRITES_QUIESCED=YES $0 /absolute/empty/archive-dir" >&2
}

fail() {
  echo "archive failed: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || { usage; exit 2; }
: "${APP_DATABASE_URL:?APP_DATABASE_URL is required}"
: "${AUTHULA_DATABASE_URL:?AUTHULA_DATABASE_URL is required}"
[[ "${CONFIRM_WRITES_QUIESCED:-}" == "YES" ]] || fail "set CONFIRM_WRITES_QUIESCED=YES after stopping application, auth, scheduler, and workers"

archive_dir=$1
[[ "$archive_dir" == /* ]] || fail "archive directory must be absolute"
[[ "$archive_dir" != *[[:space:]]* ]] || fail "archive directory must not contain whitespace"
[[ -d "$archive_dir" && ! -L "$archive_dir" ]] || fail "archive directory must be an existing non-symlink directory"
[[ -z "$(find "$archive_dir" -mindepth 1 -maxdepth 1 -print -quit)" ]] || fail "archive directory must be empty"

mode=$(stat -c %a "$archive_dir")
(( (8#$mode & 8#077) == 0 )) || fail "archive directory must not grant group or other permissions"

for command in psql pg_dump pg_dumpall pg_restore sha256sum stat; do
  command -v "$command" >/dev/null || fail "$command is required"
done

umask 077
touch "$archive_dir/INCOMPLETE"
trap 'echo "archive incomplete: inspect the protected directory before retrying" >&2' ERR

app_db=$(psql --dbname="$APP_DATABASE_URL" --no-psqlrc --tuples-only --no-align --command='SELECT current_database()')
authula_db=$(psql --dbname="$AUTHULA_DATABASE_URL" --no-psqlrc --tuples-only --no-align --command='SELECT current_database()')
[[ -n "$app_db" && -n "$authula_db" ]] || fail "database connectivity check returned an empty database name"
[[ "$app_db" != "$authula_db" ]] || fail "application and Authula connections must target different databases"

pg_dump --dbname="$APP_DATABASE_URL" --format=custom --create --serializable-deferrable --file="$archive_dir/application.dump"
pg_dump --dbname="$AUTHULA_DATABASE_URL" --format=custom --create --serializable-deferrable --file="$archive_dir/authula.dump"
pg_dumpall --database="$APP_DATABASE_URL" --roles-only >"$archive_dir/roles.sql"
pg_restore --list "$archive_dir/application.dump" >/dev/null
pg_restore --list "$archive_dir/authula.dump" >/dev/null

psql --dbname="$APP_DATABASE_URL" --no-psqlrc --set=ON_ERROR_STOP=1 \
  --set=workflow_file="$archive_dir/workflow_state.csv" \
  --set=events_file="$archive_dir/indicator_events.csv" \
  --set=feedback_file="$archive_dir/indicator_feedback.csv" \
  --set=verdicts_file="$archive_dir/suspicious_contract_verdicts.csv" \
  --set=verdict_history_file="$archive_dir/suspicious_contract_verdict_history.csv" \
  --set=weight_history_file="$archive_dir/indicator_weight_history.csv" \
  --set=weights_file="$archive_dir/indicator_weights.csv" \
  --set=sequences_file="$archive_dir/sequence_state.csv" \
  --set=objects_file="$archive_dir/export_objects.csv" \
  --set=counts_file="$archive_dir/row_counts.csv" <<'SQL'
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;

DO $$
DECLARE
  relation_name text;
BEGIN
  FOREACH relation_name IN ARRAY ARRAY[
    'indicators.accelerated_payments',
    'indicators.anomalous_prices',
    'indicators.contract_fragmentation',
    'indicators.contract_sum_increase',
    'indicators.duplicate_plan_costs',
    'indicators.minimal_dumping',
    'indicators.seasonal_year_end_spike',
    'indicators.super_dumping',
    'indicators.unit_quantity_anomalies',
    'partnerships.joint_bidders_2_workflow',
    'partnerships.joint_bidders_3_workflow',
    'partnerships.joint_bidders_4_years',
    'partnerships.partnership_intensity_years',
    'public.indicator_events',
    'public.indicator_feedback',
    'public.indicator_weight_history',
    'public.indicator_weights',
    'public.acts',
    'public.archival_contract_sync_tasks',
    'public.company',
    'public.contract_payments',
    'public.contract_plans',
    'public.contract_sync_chunks',
    'public.contract_sync_runs',
    'public.contracts',
    'public.enstru_price_data',
    'public.goose_db_version',
    'public.ref_enstru_registry',
    'public.ref_trade_methods',
    'public.regions',
    'public.scheduled_runs',
    'public.service_config',
    'public.suspicious_contract_verdict_history',
    'public.suspicious_contract_verdicts',
    'public.suspicious_recalculation_state',
    'public.tender_participant_sync_queue',
    'public.tender_participants',
    'public.unload_requests',
    'public.user_roles',
    'public.users'
  ] LOOP
    IF to_regclass(relation_name) IS NULL THEN
      RAISE EXCEPTION 'required archive relation % is missing', relation_name;
    END IF;
  END LOOP;
END
$$;

\o :workflow_file
COPY (
  SELECT 'accelerated_payments'::text AS dataset, id AS entity_id, status, reason, assigned_to,
         NULL::timestamptz AS assigned_at, hidden, NULL::timestamptz AS updated_at
  FROM indicators.accelerated_payments
  UNION ALL SELECT 'anomalous_prices', id, status, reason, assigned_to, NULL, hidden, NULL FROM indicators.anomalous_prices
  UNION ALL SELECT 'contract_fragmentation', id, status, reason, assigned_to, assigned_at, hidden, calculated_at FROM indicators.contract_fragmentation
  UNION ALL SELECT 'contract_sum_increase', id, status, reason, assigned_to, NULL, hidden, calculated_at FROM indicators.contract_sum_increase
  UNION ALL SELECT 'duplicate_plan_costs', id, status, reason, assigned_to, NULL, hidden, calculated_at FROM indicators.duplicate_plan_costs
  UNION ALL SELECT 'minimal_dumping', id, status, reason, assigned_to, NULL, hidden, created_at FROM indicators.minimal_dumping
  UNION ALL SELECT 'seasonal_year_end_spike', id, status, reason, assigned_to, NULL, hidden, calculated_at FROM indicators.seasonal_year_end_spike
  UNION ALL SELECT 'super_dumping', id, status, reason, assigned_to, NULL, hidden, last_contract_date FROM indicators.super_dumping
  UNION ALL SELECT 'unit_quantity_anomalies', id, status, reason, assigned_to, NULL, hidden, calculated_at FROM indicators.unit_quantity_anomalies
  UNION ALL SELECT 'joint_bidders_2', id, status, reason, assigned_to, NULL, hidden, updated_at FROM partnerships.joint_bidders_2_workflow
  UNION ALL SELECT 'joint_bidders_3', id, status, reason, assigned_to, NULL, hidden, updated_at FROM partnerships.joint_bidders_3_workflow
  UNION ALL SELECT 'joint_bidders_4', id, status, reason, assigned_to, NULL, hidden, updated_at FROM partnerships.joint_bidders_4_years
  UNION ALL SELECT 'partnership_intensity', id, status, reason, assigned_to, NULL, hidden, updated_at FROM partnerships.partnership_intensity_years
  ORDER BY 1, 2
) TO STDOUT WITH (FORMAT csv, HEADER true);
\o

\o :events_file
COPY (SELECT * FROM public.indicator_events ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :feedback_file
COPY (SELECT * FROM public.indicator_feedback ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :verdicts_file
COPY (SELECT * FROM public.suspicious_contract_verdicts ORDER BY contract_id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :verdict_history_file
COPY (SELECT * FROM public.suspicious_contract_verdict_history ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :weight_history_file
COPY (SELECT * FROM public.indicator_weight_history ORDER BY id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :weights_file
COPY (SELECT * FROM public.indicator_weights ORDER BY indicator_id) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :sequences_file
COPY (
  SELECT schemaname, sequencename, data_type, start_value, min_value, max_value,
         increment_by, cycle, cache_size, last_value
  FROM pg_sequences
  WHERE schemaname IN ('public', 'indicators', 'partnerships')
  ORDER BY schemaname, sequencename
) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :objects_file
COPY (
  SELECT id AS unload_request_id, 'publication'::text AS object_kind,
         publication_bucket AS bucket, publication_key AS object_key, status, url
  FROM public.unload_requests
  WHERE publication_bucket IS NOT NULL AND publication_key IS NOT NULL
  UNION ALL
  SELECT id, 'staging', staging_bucket, staging_key, status, url
  FROM public.unload_requests
  WHERE staging_bucket IS NOT NULL AND staging_key IS NOT NULL
  ORDER BY 1, 2
) TO STDOUT WITH (FORMAT csv, HEADER true);
\o
\o :counts_file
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
\o

COMMIT;
SQL

psql --dbname="$AUTHULA_DATABASE_URL" --no-psqlrc --set=ON_ERROR_STOP=1 \
  --set=counts_file="$archive_dir/authula_row_counts.csv" <<'SQL'
BEGIN TRANSACTION ISOLATION LEVEL REPEATABLE READ READ ONLY;

\pset format csv
\o :counts_file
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
\o

COMMIT;
SQL

migration_head=$(psql --dbname="$APP_DATABASE_URL" --no-psqlrc --tuples-only --no-align \
  --command='SELECT COALESCE(max(version_id) FILTER (WHERE is_applied), 0) FROM public.goose_db_version')
{
  printf 'archive_format=1\n'
  printf 'created_at_utc=%s\n' "$(date -u +%Y-%m-%dT%H:%M:%SZ)"
  printf 'application_database=%s\n' "$app_db"
  printf 'authula_database=%s\n' "$authula_db"
  printf 'migration_head=%s\n' "$migration_head"
  printf 'pg_dump=%s\n' "$(pg_dump --version)"
} >"$archive_dir/metadata.txt"

(
  cd "$archive_dir"
  sha256sum application.dump authula.dump roles.sql workflow_state.csv indicator_events.csv \
    indicator_feedback.csv suspicious_contract_verdicts.csv suspicious_contract_verdict_history.csv \
    indicator_weight_history.csv indicator_weights.csv sequence_state.csv export_objects.csv \
    row_counts.csv authula_row_counts.csv metadata.txt >SHA256SUMS
)

rm "$archive_dir/INCOMPLETE"
trap - ERR
echo "archive complete: $archive_dir"
