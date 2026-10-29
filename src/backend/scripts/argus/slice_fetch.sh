#!/usr/bin/env bash
# Fetches a one-year slice of procurement facts from a PostgreSQL that holds
# the full data set, into .local-data/slice-<year>/ (ignored by Git).
#
#   src/backend/scripts/argus/slice_fetch.sh 2025
#
# By default it reads the production database through `ssh aq`. The export is
# read-only (see slice_export.sql). Set SLICE_PSQL to a command that runs psql
# on the source database with a script on standard input to read elsewhere:
#
#   SLICE_PSQL='psql -X -q -h localhost -U postgres -d adal' slice_fetch.sh 2025
set -euo pipefail

year="${1:?usage: slice_fetch.sh <financial year>}"
[[ "$year" =~ ^20[0-9]{2}$ ]] || { echo "not a financial year: $year" >&2; exit 2; }

scripts="$(cd "$(dirname "$0")" && pwd)"
root="$(cd "$scripts/../../.." && pwd)"
out="$root/.local-data/slice-$year"

# The credentials stay on the host: psql runs inside the database container
# with the container's own environment.
container="${SLICE_DB_CONTAINER:-daca-db}"
remote_psql="docker exec -i $container sh -c 'psql -X -q -U \"\$POSTGRES_USER\" -d \"\$POSTGRES_DB\" -f -'"
source_psql="${SLICE_PSQL:-ssh aq $(printf '%q' "$remote_psql")}"

rm -rf "$out.partial"
mkdir -p "$out.partial"

# The stream is one CSV per table, each introduced by a marker line.
{ printf '\\set year %s\n' "$year"; cat "$scripts/slice_export.sql"; } |
  eval "$source_psql" |
  awk -v dir="$out.partial" '
    /^@@slice-table / { if (file) close(file); file = dir "/" $2 ".csv"; next }
    file { print > file }
    !file { print "unexpected output before the first table: " $0 > "/dev/stderr"; exit 1 }
  '

expected=(contracts contract_plans acts contract_payments tender_participants company regions service_config prod_super_dumping)
for table in "${expected[@]}"; do
  [[ -s "$out.partial/$table.csv" ]] || { echo "export is incomplete: $table is missing" >&2; exit 1; }
done

rm -rf "$out"
mv "$out.partial" "$out"
echo "slice of $year written to $out"
wc -l "$out"/*.csv
