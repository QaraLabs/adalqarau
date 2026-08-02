#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
operator="$script_dir/clickhouse-anomalous-generation.sh"
bash -n "$operator"

work_dir=$(mktemp -d)
trap 'rm -rf "$work_dir"' EXIT
stub_dir="$work_dir/bin"
mkdir "$stub_dir"
log="$work_dir/log"
source_csv="$work_dir/source.csv"
manifest="$work_dir/manifest.json"
printf 'header\nrow\n' >"$source_csv"
printf '{"generation_id":"018f47d2-5b6c-4a8d-9e0f-123456789abc","partitions":[],"total_rows":2}\n' >"$manifest"

cat >"$stub_dir/psql" <<'EOF'
#!/usr/bin/env bash
sql=$(cat)
printf 'psql %s %s\n' "$*" "$sql" >>"$TEST_LOG"
if [[ "$sql" == *'SELECT count(*) FROM changed'* ]]; then
  echo 1
elif [[ "$sql" == *'SELECT count(*) FROM clickhouse_generations'* ]]; then
  echo "${TEST_SOURCE_MATCH:-1}"
fi
EOF
cat >"$stub_dir/sha256sum" <<'EOF'
#!/usr/bin/env bash
printf 'aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa  %s\n' "$1"
EOF
cat >"$stub_dir/loader" <<'EOF'
#!/usr/bin/env bash
printf 'loader %s\n' "$*" >>"$TEST_LOG"
EOF
chmod +x "$stub_dir/psql" "$stub_dir/sha256sum" "$stub_dir/loader"

export TEST_LOG="$log" PGHOST=fixture PGDATABASE=fixture PGUSER=fixture \
  PSQL_CLIENT="$stub_dir/psql" GENERATION_LOADER="$stub_dir/loader"
PATH="$stub_dir:$PATH" "$operator" prepare 018f47d2-5b6c-4a8d-9e0f-123456789abc "$source_csv"
PATH="$stub_dir:$PATH" "$operator" load 018f47d2-5b6c-4a8d-9e0f-123456789abc "$source_csv" "$manifest"
PATH="$stub_dir:$PATH" "$operator" shadow 018f47d2-5b6c-4a8d-9e0f-123456789abc
PATH="$stub_dir:$PATH" "$operator" activate 018f47d2-5b6c-4a8d-9e0f-123456789abc
PATH="$stub_dir:$PATH" "$operator" rollback
PATH="$stub_dir:$PATH" "$operator" status

grep -q 'INSERT INTO clickhouse_generations' "$log"
grep -q 'loader load 018f47d2-5b6c-4a8d-9e0f-123456789abc' "$log"
grep -q "status = 'ready'" "$log"
grep -q "source_manifest_sha256 = :'source_hash'" "$log"
grep -q 'backend = EXCLUDED.backend' "$log"
grep -q "backend = 'postgres'" "$log"
grep -q 'LEFT JOIN clickhouse_generations' "$log"
if PATH="$stub_dir:$PATH" "$operator" activate invalid >/dev/null 2>&1; then
  echo "invalid generation UUID was accepted" >&2
  exit 1
fi
if TEST_SOURCE_MATCH=0 PATH="$stub_dir:$PATH" "$operator" load 018f47d2-5b6c-4a8d-9e0f-123456789abc "$source_csv" "$manifest" >/dev/null 2>&1; then
  echo "mismatched generation source was accepted" >&2
  exit 1
fi

echo "ClickHouse generation operator tests passed"
