#!/usr/bin/env bash
# Start ClickHouse and the analytics service from a compose file and wait until
# both are stably healthy. A compose file without an analytics service is a no-op, so recovery
# paths can call this for any compose file.
#
# The writer fence removes every container of the previous backend image,
# the analytics service included, so each deployment and recovery restarts it
# here.
set -euo pipefail

compose_file=${1:?compose file is required}
project_directory=${2:?compose project directory is required}
clickhouse_config_source=${3:-}

compose() {
  docker compose --project-directory "$project_directory" -f "$compose_file" "$@"
}

# Read the list first: under pipefail, grep -q closing the pipe early can fail
# compose with SIGPIPE, which reads as "no analytics service" and skips it.
services=$(compose config --services)
if ! grep -qx analytics <<<"$services"; then
  echo "Compose file defines no analytics service; nothing to start"
  exit 0
fi

for key in ANALYTICS_AUTH_TOKEN ANALYTICS_CLICKHOUSE_PASSWORD; do
  if ! grep -Eq "^${key}=.+" "$project_directory/.env"; then
    echo "$key must be set in the protected production .env" >&2
    exit 1
  fi
done

# The server configuration is mounted from the project directory; install the
# copy that belongs to the release being started.
if [ -n "$clickhouse_config_source" ]; then
  mkdir -p "$project_directory/clickhouse"
  cp -R "$clickhouse_config_source/." "$project_directory/clickhouse/"
fi
for file in config.d/analytics.xml users.d/analytics.xml; do
  if [ ! -f "$project_directory/clickhouse/$file" ]; then
    echo "ClickHouse configuration is missing: clickhouse/$file" >&2
    exit 1
  fi
done

# Three consecutive healthy checks without a restart. The first start applies
# the ClickHouse schema, so allow a few minutes.
stable_ready() {
  local service=$1 initial_id="" initial_restarts="" id running health restarts consecutive=0
  for _ in $(seq 1 90); do
    id=$(compose ps -q "$service" 2>/dev/null || true)
    if [ -n "$id" ]; then
      read -r running health restarts < <(docker inspect --format '{{.State.Running}} {{.State.Health.Status}} {{.RestartCount}}' "$id")
      if [ "$id" != "$initial_id" ]; then
        initial_id=$id
        initial_restarts=$restarts
        consecutive=0
      fi
      if [ "$running" = true ] && [ "$health" = healthy ] && [ "$restarts" = "$initial_restarts" ]; then
        consecutive=$((consecutive + 1))
        if [ "$consecutive" -ge 3 ]; then
          return 0
        fi
      else
        consecutive=0
      fi
    fi
    sleep 2
  done
  return 1
}

# --no-deps skips the health condition in depends_on, so wait for ClickHouse
# here: The analytics service exits when it cannot reach the server at startup.
for service in clickhouse analytics; do
  compose up -d --no-deps --no-build "$service"
  if ! stable_ready "$service"; then
    echo "$service did not reach stable readiness" >&2
    compose logs "$service" --tail 100 >&2
    exit 1
  fi
done
echo "ClickHouse and the analytics service are stably healthy and have not restarted"
