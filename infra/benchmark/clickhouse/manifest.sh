#!/usr/bin/env bash
set -euo pipefail

usage() {
  echo "usage: $0 create|verify SNAPSHOT_DIR" >&2
  exit 2
}

[[ $# -eq 2 ]] || usage
mode=$1
snapshot_dir=$2
manifest="$snapshot_dir/SHA256SUMS"
files=(
  acts.csv
  anomalous_prices.csv
  companies.csv
  contract_payments.csv
  contract_plans.csv
  contracts.csv
  indicator_signals.csv
  regions.csv
  snapshot_counts.tsv
  snapshot_metadata.tsv
  tender_participants.csv
  trade_methods.csv
)

reject_unexpected_files() {
  local path base allowed expected
  shopt -s dotglob nullglob
  for path in "$snapshot_dir"/*; do
    base=${path##*/}
    [[ $base == SHA256SUMS ]] && continue
    allowed=false
    for expected in "${files[@]}"; do
      if [[ $base == "$expected" ]]; then
        allowed=true
        break
      fi
    done
    if [[ $allowed != true || ! -f $path || -L $path ]]; then
      echo "unexpected snapshot entry: $base" >&2
      exit 1
    fi
  done
}

case "$mode" in
  create)
    umask 077
    reject_unexpected_files
    for file in "${files[@]}"; do
      [[ -f "$snapshot_dir/$file" ]] || {
        echo "missing snapshot file: $file" >&2
        exit 1
      }
    done
    (
      cd "$snapshot_dir"
      sha256sum "${files[@]}" >SHA256SUMS.tmp
      mv SHA256SUMS.tmp SHA256SUMS
    )
    ;;
  verify)
    [[ -f "$manifest" ]] || {
      echo "missing manifest: $manifest" >&2
      exit 1
    }
    reject_unexpected_files
    (cd "$snapshot_dir" && sha256sum --check --strict SHA256SUMS)
    ;;
  *) usage ;;
esac
