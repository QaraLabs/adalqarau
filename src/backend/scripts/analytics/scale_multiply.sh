#!/usr/bin/env bash
# Fills the landing tables of an analytics service base database with K copies of a
# real-data slice, to measure builds at a multiple of today's volume. Each copy
# is the slice moved to its own identifiers and shifted back in time; see
# scale_multiply.sql for exactly what a copy contains. The target must already
# have the analytics schema and must not hold other contracts.
#
#   SCALE_CLIENT="docker exec -i analytics-scale-ch clickhouse-client --user procurement --password scale" \
#   SCALE_SRC=analytics-par-ch:9000 SCALE_SRC_PASSWORD=chpass \
#     src/backend/scripts/analytics/scale_multiply.sh 10
#
# SCALE_SRC is the source server as the target server reaches it.
# SCALE_PLAN_COPIES limits planned items to the first copies (all by default):
# they take most of the disk, and only some steps read them. A second
# argument resumes at that copy after an interruption; a copy that was only
# partly inserted must be removed first (drop the target database and start
# again).
set -euo pipefail

copies="${1:?usage: scale_multiply.sh <K> [first copy]}"
first="${2:-0}"
client="${SCALE_CLIENT:-clickhouse-client}"
database="${SCALE_DATABASE:-procurement}"
sql="$(cd "$(dirname "$0")" && pwd)/scale_multiply.sql"

for ((k = first; k < copies; k++)); do
  start=$SECONDS
  # shellcheck disable=SC2086 # the client command is split on purpose
  $client --database "$database" --multiquery \
    --param_k="$k" \
    --param_src="${SCALE_SRC:?set SCALE_SRC to the source server, host:port}" \
    --param_src_db="${SCALE_SRC_DB:-procurement}" \
    --param_src_user="${SCALE_SRC_USER:-procurement}" \
    --param_src_password="${SCALE_SRC_PASSWORD:?set SCALE_SRC_PASSWORD}" \
    --param_plan_copies="${SCALE_PLAN_COPIES:-$copies}" \
    < "$sql"
  echo "copy $k of $copies: $((SECONDS - start)) s"
done
