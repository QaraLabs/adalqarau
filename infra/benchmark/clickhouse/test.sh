#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
snapshot_dir=$(mktemp -d)
trap 'rm -rf "$snapshot_dir"' EXIT

find "$script_dir" -maxdepth 1 -name '*.sh' -print0 | xargs -0 -n1 bash -n

grep -q 'PARTITION BY (generation_id, year)' "$script_dir/generation.sql"
grep -q 'ADD PROJECTION IF NOT EXISTS anomalous_prices_by_deviation' "$script_dir/generation.sql"
grep -q "validate_partition" "$script_dir/load-anomalous-generation.sh"
grep -q "MATERIALIZE PROJECTION anomalous_prices_by_deviation" "$script_dir/load-anomalous-generation.sh"
cp "$script_dir"/fixture/* "$snapshot_dir/"

"$script_dir/manifest.sh" create "$snapshot_dir"
"$script_dir/manifest.sh" verify "$snapshot_dir" >/dev/null
printf 'changed\n' >>"$snapshot_dir/contracts.csv"
if "$script_dir/manifest.sh" verify "$snapshot_dir" >/dev/null 2>&1; then
  echo "manifest verification accepted changed data" >&2
  exit 1
fi

cp "$script_dir/fixture/contracts.csv" "$snapshot_dir/unexpected.csv"
if "$script_dir/manifest.sh" create "$snapshot_dir" >/dev/null 2>&1; then
  echo "manifest creation accepted an unexpected snapshot file" >&2
  exit 1
fi

for database in postgres clickhouse; do
  count=$(find "$script_dir/queries/$database" -name '*.sql' ! -name '*.canonical.sql' | wc -l)
  [[ $count -eq 6 ]] || {
    echo "$database query count is $count, expected 6" >&2
    exit 1
  }
done

if grep -Eiq '(^|[^[:alnum:]_])(users|user_roles|e2e_[[:alnum:]_]*|indicator_events|verdict|feedback|assigned_to|reason)([^[:alnum:]_]|$)' "$script_dir/extract_snapshot.sql"; then
  echo "snapshot extractor references excluded workflow, auth, or analyst fields" >&2
  exit 1
fi

echo "clickhouse benchmark smoke passed"
