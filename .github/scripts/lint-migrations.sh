#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: $0 SQUAWK [BACKEND_DIR]" >&2
  exit 2
fi

squawk=$1
backend_dir=${2:-$(cd "$(dirname "${BASH_SOURCE[0]}")/../../src/backend" && pwd)}
baseline="$backend_dir/migrations/20260723120000_baseline.sql"

if [ ! -s "$baseline" ]; then
  echo "required baseline migration is missing or empty: $baseline" >&2
  exit 1
fi
if ! grep -Fqx -- '-- +goose Up' "$baseline" || ! grep -Fqx -- '-- +goose Down' "$baseline"; then
  echo "required baseline migration has invalid Goose boundaries: $baseline" >&2
  exit 1
fi

mapfile -d '' migrations < <(
  find "$backend_dir/migrations" -maxdepth 1 -type f -name '*.sql' ! -name '20260723120000_baseline.sql' -print0 | sort -z
)
if [ "${#migrations[@]}" -eq 0 ]; then
  echo "Squawk: baseline migration validated and explicitly exempted; no later migrations to lint"
  exit 0
fi

(
  cd "$backend_dir"
  "$squawk" --config=.squawk.toml "${migrations[@]}"
)
