#!/usr/bin/env bash
set -euo pipefail

script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
archive_script="$script_dir/archive-analyst-workflow.sh"
verify_script="$script_dir/verify-analyst-workflow-archive.sh"

bash -n "$archive_script" "$verify_script"
grep -q "UNION ALL SELECT 'contracts', count(\*) FROM public.contracts" "$archive_script"
grep -q 'authula_row_counts.csv' "$archive_script"

test_root=$(mktemp -d)
trap 'rm -rf "$test_root"' EXIT

mkdir -m 0755 "$test_root/insecure"
if APP_DATABASE_URL=x AUTHULA_DATABASE_URL=y CONFIRM_WRITES_QUIESCED=YES \
  "$archive_script" "$test_root/insecure" >/dev/null 2>&1; then
  echo "archive script accepted an insecure destination" >&2
  exit 1
fi

mkdir -m 0700 "$test_root/nonempty"
touch "$test_root/nonempty/existing"
if APP_DATABASE_URL=x AUTHULA_DATABASE_URL=y CONFIRM_WRITES_QUIESCED=YES \
  "$archive_script" "$test_root/nonempty" >/dev/null 2>&1; then
  echo "archive script accepted a non-empty destination" >&2
  exit 1
fi

fixture="$test_root/fixture"
mkdir -m 0700 "$fixture"
files=(metadata.txt row_counts.csv authula_row_counts.csv application.dump authula.dump roles.sql workflow_state.csv
  indicator_events.csv indicator_feedback.csv suspicious_contract_verdicts.csv
  suspicious_contract_verdict_history.csv indicator_weight_history.csv indicator_weights.csv
  sequence_state.csv export_objects.csv)
for file in "${files[@]}"; do
  printf 'fixture\n' >"$fixture/$file"
done
printf 'archive_format=1\n' >"$fixture/metadata.txt"
(cd "$fixture" && sha256sum "${files[@]}" >SHA256SUMS)

stub_dir="$test_root/bin"
mkdir "$stub_dir"
printf '#!/usr/bin/env bash\nexit 0\n' >"$stub_dir/pg_restore"
chmod +x "$stub_dir/pg_restore"
PATH="$stub_dir:$PATH" "$verify_script" "$fixture" >/dev/null

printf 'archive_format=2\n' >"$fixture/metadata.txt"
(cd "$fixture" && sha256sum "${files[@]}" >SHA256SUMS)
if PATH="$stub_dir:$PATH" "$verify_script" "$fixture" >/dev/null 2>&1; then
  echo "verification accepted an unsupported archive format" >&2
  exit 1
fi

printf 'archive_format=1\n' >"$fixture/metadata.txt"
(cd "$fixture" && sha256sum "${files[@]}" >SHA256SUMS)
printf 'tampered\n' >>"$fixture/metadata.txt"
if PATH="$stub_dir:$PATH" "$verify_script" "$fixture" >/dev/null 2>&1; then
  echo "verification accepted a modified archive" >&2
  exit 1
fi

echo "analyst workflow archive tests passed"
