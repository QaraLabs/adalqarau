#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: PG_BENCHMARK_URL=... $0 RESULTS_DIR" >&2
  exit 2
fi

: "${PG_BENCHMARK_URL:?PG_BENCHMARK_URL is required}"
results_dir=$(realpath -m "$1")
script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
clickhouse_client=${CLICKHOUSE_CLIENT:-clickhouse-client}
clickhouse_args=(--host "${CLICKHOUSE_HOST:-127.0.0.1}" --port "${CLICKHOUSE_PORT:-9000}")
[[ -z ${CLICKHOUSE_PASSWORD:-} ]] || clickhouse_args+=(--password "$CLICKHOUSE_PASSWORD")
ch_database=adalqarau_benchmark
all_workloads=(market_stats participant_distribution company_indicator_counts anomalous_list export_1m joint_bidder_pairs)
read -r -a workloads <<<"${BENCHMARK_WORKLOADS:-${all_workloads[*]}}"
for workload in "${workloads[@]}"; do
  [[ " ${all_workloads[*]} " == *" $workload "* ]] || {
    echo "unsupported benchmark workload: $workload" >&2
    exit 2
  }
done
read -r -a databases <<<"${BENCHMARK_DATABASES:-postgres clickhouse}"
for database in "${databases[@]}"; do
  [[ $database == postgres || $database == clickhouse ]] || {
    echo "unsupported benchmark database: $database" >&2
    exit 2
  }
done

mkdir -p "$results_dir/postgres" "$results_dir/clickhouse"
if [[ ${BENCHMARK_APPEND:-NO} != YES ]]; then
  printf 'database\tworkload\twarm_samples\tcold_ms\tp50_ms\tp95_ms\toutput_sha256\n' >"$results_dir/summary.tsv"
else
  [[ -s $results_dir/summary.tsv ]] || {
    echo "cannot append without an existing summary" >&2
    exit 2
  }
fi

elapsed_ms() {
  local start=$1 end=$2
  echo $(((end - start) / 1000000))
}

percentile() {
  local file=$1 rank=$2
  sort -n "$file" | sed -n "${rank}p"
}

execute_query() {
  local database=$1 query=$2
  if [[ $database == postgres ]]; then
    psql "$PG_BENCHMARK_URL" -X -qAt --field-separator=$'\t' \
      --set=ON_ERROR_STOP=1 --file="$query"
  else
    "$clickhouse_client" "${clickhouse_args[@]}" --database "$ch_database" \
      --multiquery --format TabSeparated <"$query"
  fi
}

run_one() {
  local database=$1 workload=$2 query=$3 output_dir="$results_dir/$database"
  local timings="$output_dir/$workload.timings_ms" output="$output_dir/$workload.tsv"
  local start end cold_ms p50 p95 checksum warm_runs=20

  [[ $workload != joint_bidder_pairs ]] || warm_runs=1

  start=$(date +%s%N)
  execute_query "$database" "$query" >/dev/null
  end=$(date +%s%N)
  cold_ms=$(elapsed_ms "$start" "$end")

  : >"$timings"
  for iteration in $(seq 1 "$warm_runs"); do
    start=$(date +%s%N)
    if [[ $iteration -eq $warm_runs ]]; then
      execute_query "$database" "$query" >"$output"
    else
      execute_query "$database" "$query" >/dev/null
    fi
    end=$(date +%s%N)
    elapsed_ms "$start" "$end" >>"$timings"
  done

  canonical="$script_dir/queries/$database/$workload.canonical.sql"
  if [[ -f $canonical ]]; then
    execute_query "$database" "$canonical" >"$output"
  fi

  p50=$(percentile "$timings" $(((warm_runs + 1) / 2)))
  p95=$(percentile "$timings" $(((95 * warm_runs + 99) / 100)))
  checksum=$(sha256sum "$output" | cut -d' ' -f1)
  printf '%s\t%s\t%s\t%s\t%s\t%s\t%s\n' "$database" "$workload" "$warm_runs" "$cold_ms" "$p50" "$p95" "$checksum" >>"$results_dir/summary.tsv"
}

for database in "${databases[@]}"; do
  for workload in "${workloads[@]}"; do
    run_one "$database" "$workload" "$script_dir/queries/$database/$workload.sql"
  done
done

for workload in "${workloads[@]}"; do
  cmp "$results_dir/postgres/$workload.tsv" "$results_dir/clickhouse/$workload.tsv"
done

echo "benchmark complete: $results_dir/summary.tsv"
