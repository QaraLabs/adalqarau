#!/usr/bin/env bash
set -euo pipefail

fail() {
  echo "ClickHouse generation: $*" >&2
  exit 1
}

[[ $# -ge 1 ]] || fail "usage: $0 prepare|load|shadow|activate|rollback|status ..."
: "${PGHOST:?PGHOST is required}"
: "${PGDATABASE:?PGDATABASE is required}"
: "${PGUSER:?PGUSER is required}"

command=$1
shift
module=anomalous_prices
script_dir=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd)
loader=${GENERATION_LOADER:-"$script_dir/../benchmark/clickhouse/load-anomalous-generation.sh"}
psql_client=${PSQL_CLIENT:-psql}

valid_uuid() {
  [[ $1 =~ ^[0-9a-fA-F]{8}-[0-9a-fA-F]{4}-[1-5][0-9a-fA-F]{3}-[89aAbB][0-9a-fA-F]{3}-[0-9a-fA-F]{12}$ ]] ||
    fail "invalid generation UUID"
}

pg() {
  local arg sql
  local -a args=()
  for arg in "$@"; do
    case "$arg" in
      --command=*) sql=${arg#--command=} ;;
      *) args+=("$arg") ;;
    esac
  done
  [[ -n ${sql+x} ]] || fail "internal error: SQL command is required"
  printf '%s\n' "$sql" | PGOPTIONS='-c default_transaction_read_only=off' "$psql_client" \
    -X -q --set=ON_ERROR_STOP=1 "${args[@]}"
}

case "$command" in
  prepare)
    [[ $# -eq 2 ]] || fail "prepare requires GENERATION_ID SOURCE.csv"
    generation_id=${1,,}
    source_csv=$2
    valid_uuid "$generation_id"
    [[ -f $source_csv && ! -L $source_csv ]] || fail "source must be a regular non-symlink file"
    source_hash=$(sha256sum "$source_csv" | cut -d' ' -f1)
    changed=$(pg --tuples-only --no-align --set=generation_id="$generation_id" \
      --set=source_hash="$source_hash" --command="
      WITH changed AS (
      INSERT INTO clickhouse_generations (id, module, source_manifest_sha256)
      VALUES (:'generation_id'::uuid, '$module', :'source_hash')
      ON CONFLICT (id) DO UPDATE SET source_manifest_sha256 = EXCLUDED.source_manifest_sha256
      WHERE clickhouse_generations.module = EXCLUDED.module
        AND clickhouse_generations.source_manifest_sha256 = EXCLUDED.source_manifest_sha256
      RETURNING id)
      SELECT count(*) FROM changed;")
    [[ $changed == 1 ]] || fail "generation UUID conflicts with existing metadata"
    ;;
  load)
    [[ $# -eq 3 ]] || fail "load requires GENERATION_ID SOURCE.csv MANIFEST.json"
    generation_id=${1,,}
    source_csv=$2
    manifest=$3
    valid_uuid "$generation_id"
    source_hash=$(sha256sum "$source_csv" | cut -d' ' -f1)
    source_matches=$(pg --tuples-only --no-align --set=generation_id="$generation_id" \
      --set=source_hash="$source_hash" --command="
      SELECT count(*) FROM clickhouse_generations
      WHERE id = :'generation_id'::uuid AND module = '$module' AND status = 'loading'
        AND source_manifest_sha256 = :'source_hash';")
    [[ $source_matches == 1 ]] || fail "generation is missing, no longer loading, or belongs to a different source"
    "$loader" load "$generation_id" "$source_csv" "$manifest"
    "$loader" validate "$generation_id" "$manifest"
    manifest_hash=$(sha256sum "$manifest" | cut -d' ' -f1)
    total_rows=$(sed -n 's/.*"total_rows":\([0-9][0-9]*\)}$/\1/p' "$manifest")
    [[ $total_rows =~ ^[0-9]+$ ]] || fail "manifest total_rows is invalid"
    manifest_json=$(<"$manifest")
    changed=$(pg --tuples-only --no-align --set=generation_id="$generation_id" --set=source_hash="$source_hash" --set=manifest_hash="$manifest_hash" \
      --set=total_rows="$total_rows" --set=manifest_json="$manifest_json" --command="
      WITH changed AS (
      UPDATE clickhouse_generations
      SET status = 'ready', manifest_sha256 = :'manifest_hash',
          manifest = :'manifest_json'::jsonb, total_rows = :'total_rows'::bigint,
          last_error = NULL, ready_at = NOW()
      WHERE id = :'generation_id'::uuid AND status = 'loading'
        AND source_manifest_sha256 = :'source_hash'
      RETURNING id)
      SELECT count(*) FROM changed;")
    [[ $changed == 1 ]] || fail "generation is missing or no longer loading"
    ;;
  shadow|activate)
    [[ $# -eq 1 ]] || fail "$command requires GENERATION_ID"
    generation_id=${1,,}
    valid_uuid "$generation_id"
    backend=shadow
    [[ $command == activate ]] && backend=clickhouse
    changed=$(pg --tuples-only --no-align --set=generation_id="$generation_id" \
      --set=backend="$backend" --command="
      WITH changed AS (
      INSERT INTO clickhouse_module_routes (module, backend, generation_id)
      SELECT generation.module, :'backend', generation.id
      FROM clickhouse_generations generation
      WHERE generation.module = '$module'
        AND generation.id = :'generation_id'::uuid
        AND generation.status = 'ready'
      ON CONFLICT (module) DO UPDATE
      SET backend = EXCLUDED.backend, generation_id = EXCLUDED.generation_id, updated_at = NOW()
      RETURNING module)
      SELECT count(*) FROM changed;")
    [[ $changed == 1 ]] || fail "ready generation was not found"
    ;;
  rollback)
    [[ $# -eq 0 ]] || fail "rollback accepts no arguments"
    pg --command="
      INSERT INTO clickhouse_module_routes (module, backend, generation_id)
      VALUES ('$module', 'postgres', NULL)
      ON CONFLICT (module) DO UPDATE
      SET backend = 'postgres', generation_id = NULL, updated_at = NOW()
      RETURNING module, backend;"
    ;;
  status)
    [[ $# -eq 0 ]] || fail "status accepts no arguments"
    pg --command="
      SELECT route.module, route.backend, route.generation_id,
             generation.status, generation.total_rows, generation.ready_at
      FROM clickhouse_module_routes route
      LEFT JOIN clickhouse_generations generation ON generation.id = route.generation_id
      WHERE route.module = '$module';"
    ;;
  *) fail "unknown command: $command" ;;
esac
