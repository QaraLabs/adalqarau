#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
clickhouse_client=${CLICKHOUSE_CLIENT:-clickhouse-client}
clickhouse_args=(--host "${CLICKHOUSE_HOST:-127.0.0.1}" --port "${CLICKHOUSE_PORT:-9000}")
database="adalqarau_generation_test_${RANDOM}_$$"
work_dir=$(mktemp -d)
generation_a=018f47d2-5b6c-4a8d-9e0f-123456789abc
generation_b=028f47d2-5b6c-4a8d-9e0f-123456789abc

cleanup() {
  "$clickhouse_client" "${clickhouse_args[@]}" --query "DROP DATABASE IF EXISTS \`$database\`" >/dev/null 2>&1 || true
  rm -rf "$work_dir"
}
trap cleanup EXIT

export GENERATION_DATABASE=$database
loader="$script_dir/load-anomalous-generation.sh"

fake_psql="$work_dir/psql"
printf '#!/usr/bin/env bash\ncat %q\n' "$script_dir/generation-fixture/anomalous-a.csv" >"$fake_psql"
chmod +x "$fake_psql"
PSQL_CLIENT="$fake_psql" \
  "$script_dir/extract-anomalous-generation.sh" "$work_dir/extracted.csv" >/dev/null
cmp "$script_dir/generation-fixture/anomalous-a.csv" "$work_dir/extracted.csv"

"$loader" load "$generation_b" "$script_dir/generation-fixture/anomalous-b.csv" "$work_dir/b.json" >/dev/null
"$loader" load "$generation_a" "$work_dir/extracted.csv" "$work_dir/a.json" >/dev/null
"$loader" validate "$generation_a" "$work_dir/a.json" >/dev/null
"$loader" validate "$generation_b" "$work_dir/b.json" >/dev/null

"$loader" load "$generation_a" "$work_dir/extracted.csv" "$work_dir/a-replay.json" >/dev/null
cmp "$work_dir/a.json" "$work_dir/a-replay.json"
if "$loader" load "$generation_a" "$script_dir/generation-fixture/anomalous-b.csv" "$work_dir/reused.json" >/dev/null 2>&1; then
  echo "loader allowed a generation UUID to be reused for a different source" >&2
  exit 1
fi

generation_crash=038f47d2-5b6c-4a8d-9e0f-123456789abc
if GENERATION_FAIL_AFTER_PARTITIONS=1 "$loader" load "$generation_crash" "$work_dir/extracted.csv" "$work_dir/crash.json" >/dev/null 2>&1; then
  echo "failure injection unexpectedly succeeded" >&2
  exit 1
fi
"$loader" load "$generation_crash" "$work_dir/extracted.csv" "$work_dir/crash.json" >/dev/null
"$loader" validate "$generation_crash" "$work_dir/crash.json" >/dev/null

cp "$work_dir/a.json" "$work_dir/corrupt.json"
sed -i 's/"row_count":1/"row_count":3/' "$work_dir/corrupt.json"
if "$loader" validate "$generation_a" "$work_dir/corrupt.json" >/dev/null 2>&1; then
  echo "validation accepted a corrupt manifest" >&2
  exit 1
fi

row_count=$("$clickhouse_client" "${clickhouse_args[@]}" --database "$database" --query "SELECT count() FROM anomalous_prices_generations")
[[ $row_count -eq 6 ]] || {
  echo "idempotent replay duplicated rows: $row_count" >&2
  exit 1
}
projection_rows=$("$clickhouse_client" "${clickhouse_args[@]}" --database "$database" --query "SELECT coalesce(sum(rows), 0) FROM system.projection_parts WHERE database = currentDatabase() AND table = 'anomalous_prices_generations' AND name = 'anomalous_prices_by_deviation' AND active")
[[ $projection_rows -eq $row_count ]] || {
  echo "anomalous price projection is incomplete: $projection_rows/$row_count" >&2
  exit 1
}

echo "anomalous generation integration passed"
