#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "archive verification failed: $*" >&2
  exit 1
}

[[ $# -eq 1 ]] || fail "usage: $0 /absolute/archive-dir"
archive_dir=$1
[[ -d "$archive_dir" && ! -L "$archive_dir" ]] || fail "archive directory is missing or is a symlink"
[[ ! -e "$archive_dir/INCOMPLETE" ]] || fail "archive is marked incomplete"

for command in sha256sum pg_restore stat; do
  command -v "$command" >/dev/null || fail "$command is required"
done

mode=$(stat -c %a "$archive_dir")
(( (8#$mode & 8#077) == 0 )) || fail "archive directory grants group or other permissions"

for file in SHA256SUMS metadata.txt row_counts.csv authula_row_counts.csv application.dump authula.dump roles.sql \
  workflow_state.csv indicator_events.csv indicator_feedback.csv suspicious_contract_verdicts.csv \
  suspicious_contract_verdict_history.csv indicator_weight_history.csv indicator_weights.csv \
  sequence_state.csv export_objects.csv; do
  [[ -f "$archive_dir/$file" ]] || fail "$file is missing"
done

IFS= read -r archive_format <"$archive_dir/metadata.txt"
[[ "$archive_format" == "archive_format=1" ]] || fail "unsupported archive format"

(cd "$archive_dir" && sha256sum --check --strict SHA256SUMS)
pg_restore --list "$archive_dir/application.dump" >/dev/null
pg_restore --list "$archive_dir/authula.dump" >/dev/null
echo "archive verified: $archive_dir"
