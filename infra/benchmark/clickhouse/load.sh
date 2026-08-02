#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: PG_BENCHMARK_URL=... $0 SNAPSHOT_DIR" >&2
  exit 2
fi

: "${PG_BENCHMARK_URL:?PG_BENCHMARK_URL is required}"
snapshot_dir=$(realpath "$1")
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
clickhouse_client=${CLICKHOUSE_CLIENT:-clickhouse-client}
clickhouse_args=(--host "${CLICKHOUSE_HOST:-127.0.0.1}" --port "${CLICKHOUSE_PORT:-9000}")
[[ -z ${CLICKHOUSE_PASSWORD:-} ]] || clickhouse_args+=(--password "$CLICKHOUSE_PASSWORD")
ch_database=adalqarau_benchmark
tables=(acts anomalous_prices companies contract_payments contract_plans contracts indicator_signals regions tender_participants trade_methods)

"$script_dir/manifest.sh" verify "$snapshot_dir"
psql "$PG_BENCHMARK_URL" -X --set=ON_ERROR_STOP=1 --file="$script_dir/postgres.sql"
psql "$PG_BENCHMARK_URL" -X --set=ON_ERROR_STOP=1 --command="TRUNCATE benchmark.acts, benchmark.anomalous_prices, benchmark.companies, benchmark.contract_payments, benchmark.contract_plans, benchmark.contracts, benchmark.indicator_signals, benchmark.regions, benchmark.tender_participants, benchmark.trade_methods, benchmark.joint_bidder_pairs_result"

(
  cd "$snapshot_dir"
  for table in "${tables[@]}"; do
    psql "$PG_BENCHMARK_URL" -X --set=ON_ERROR_STOP=1 \
      --command="\\copy benchmark.$table FROM '$table.csv' WITH (FORMAT csv, HEADER true, NULL '\N')"
  done
)

"$clickhouse_client" "${clickhouse_args[@]}" --multiquery <"$script_dir/clickhouse.sql"
"$clickhouse_client" "${clickhouse_args[@]}" --database "$ch_database" --multiquery \
  --query "TRUNCATE TABLE acts; TRUNCATE TABLE anomalous_prices; TRUNCATE TABLE companies; TRUNCATE TABLE contract_payments; TRUNCATE TABLE contract_plans; TRUNCATE TABLE contracts; TRUNCATE TABLE indicator_signals; TRUNCATE TABLE regions; TRUNCATE TABLE tender_participants; TRUNCATE TABLE trade_methods; TRUNCATE TABLE joint_bidder_pairs_result"

for table in "${tables[@]}"; do
  "$clickhouse_client" "${clickhouse_args[@]}" --database "$ch_database" \
    --date_time_input_format best_effort \
    --query "INSERT INTO $table FORMAT CSVWithNames" <"$snapshot_dir/$table.csv"
done

expected="$snapshot_dir/snapshot_counts.tsv"
pg_counts=$(mktemp)
ch_counts=$(mktemp)
trap 'rm -f "$pg_counts" "$ch_counts"' EXIT

psql "$PG_BENCHMARK_URL" -X -qAt --field-separator=$'\t' --command="
SELECT table_name, row_count FROM (
  SELECT 'acts' AS table_name, count(*) AS row_count FROM benchmark.acts
  UNION ALL SELECT 'anomalous_prices', count(*) FROM benchmark.anomalous_prices
  UNION ALL SELECT 'companies', count(*) FROM benchmark.companies
  UNION ALL SELECT 'contract_payments', count(*) FROM benchmark.contract_payments
  UNION ALL SELECT 'contract_plans', count(*) FROM benchmark.contract_plans
  UNION ALL SELECT 'contracts', count(*) FROM benchmark.contracts
  UNION ALL SELECT 'indicator_signals', count(*) FROM benchmark.indicator_signals
  UNION ALL SELECT 'regions', count(*) FROM benchmark.regions
  UNION ALL SELECT 'tender_participants', count(*) FROM benchmark.tender_participants
  UNION ALL SELECT 'trade_methods', count(*) FROM benchmark.trade_methods
) counts ORDER BY table_name" >"$pg_counts"

"$clickhouse_client" "${clickhouse_args[@]}" --database "$ch_database" --format TabSeparated --query "
SELECT table_name, row_count FROM (
  SELECT 'acts' AS table_name, count() AS row_count FROM acts
  UNION ALL SELECT 'anomalous_prices', count() FROM anomalous_prices
  UNION ALL SELECT 'companies', count() FROM companies
  UNION ALL SELECT 'contract_payments', count() FROM contract_payments
  UNION ALL SELECT 'contract_plans', count() FROM contract_plans
  UNION ALL SELECT 'contracts', count() FROM contracts
  UNION ALL SELECT 'indicator_signals', count() FROM indicator_signals
  UNION ALL SELECT 'regions', count() FROM regions
  UNION ALL SELECT 'tender_participants', count() FROM tender_participants
  UNION ALL SELECT 'trade_methods', count() FROM trade_methods
) ORDER BY table_name" >"$ch_counts"

cmp "$expected" "$pg_counts"
cmp "$expected" "$ch_counts"
echo "snapshot loaded with matching row counts"
