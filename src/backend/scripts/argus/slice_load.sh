#!/usr/bin/env bash
# Loads a slice fetched by slice_fetch.sh into a PostgreSQL that has the
# backend schema (apply it with the migrator first) and no procurement rows.
#
#   SLICE_TARGET_URL=postgres://postgres:pass@localhost:55432/adal \
#     src/backend/scripts/argus/slice_load.sh 2025
set -euo pipefail

year="${1:?usage: slice_load.sh <financial year>}"
target="${SLICE_TARGET_URL:?set SLICE_TARGET_URL to the database to load into}"

scripts="$(cd "$(dirname "$0")" && pwd)"
dir="$(cd "$scripts/../../.." && pwd)/.local-data/slice-$year"
[[ -d "$dir" ]] || { echo "no slice at $dir; run slice_fetch.sh $year first" >&2; exit 1; }

psql -X -q -v ON_ERROR_STOP=1 "$target" -c \
  'CREATE TABLE IF NOT EXISTS prod_super_dumping (LIKE indicators.super_dumping)'

# regions and service_config are seeded by migrations; the slice replaces them
# so thresholds and region aliases are the ones production computed with.
psql -X -q -v ON_ERROR_STOP=1 "$target" -c 'TRUNCATE regions, service_config, prod_super_dumping'

for table in regions service_config company contracts contract_plans acts contract_payments tender_participants prod_super_dumping; do
  file="$dir/$table.csv"
  # Columns are named from the header, so a different column order between
  # the source and the target schema does not matter.
  columns="$(head -n 1 "$file")"
  psql -X -q -v ON_ERROR_STOP=1 "$target" \
    -c "\\copy $table ($columns) FROM '$file' WITH (FORMAT csv, HEADER)"
  echo "$table: $(psql -X -At "$target" -c "SELECT count(*) FROM $table") rows"
done
