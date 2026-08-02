#!/usr/bin/env bash
set -euo pipefail

: "${CLICKHOUSE_CONTAINER:?CLICKHOUSE_CONTAINER is required}"
args=()
while [[ $# -gt 0 ]]; do
  case "$1" in
    --host|--port) shift 2 ;;
    *) args+=("$1"); shift ;;
  esac
done
exec docker exec -i "$CLICKHOUSE_CONTAINER" clickhouse-client "${args[@]}"
