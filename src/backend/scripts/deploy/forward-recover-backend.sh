#!/usr/bin/env bash
set -euo pipefail

backup_dir=${1:?deployment backup directory is required}
compose_file=${2:?active compose file is required}
project_directory=${3:?compose project directory is required}
recovery_image=${4:-}

if [ ! -f "$backup_dir/migration-started" ]; then
  echo "forward recovery is only valid after the migration-started marker" >&2
  exit 64
fi
for state_file in candidate-compose candidate-image-ref previous-image-id previous-image-ref; do
  if [ ! -s "$backup_dir/$state_file" ]; then
    echo "deployment recovery state is incomplete: $state_file" >&2
    exit 1
  fi
done

candidate_image=$(cat "$backup_dir/candidate-image-ref")
previous_image_id=$(cat "$backup_dir/previous-image-id")
previous_image_ref=$(cat "$backup_dir/previous-image-ref")
recovery_image=${recovery_image:-$candidate_image}
if [ "$recovery_image" = "$previous_image_ref" ]; then
  echo "the pre-migration image is permanently fenced after migration-started" >&2
  exit 1
fi
docker pull "$recovery_image"
recovery_image_id=$(docker image inspect --format '{{.Id}}' "$recovery_image")
if [ "$recovery_image_id" = "$previous_image_id" ]; then
  echo "the selected recovery tag resolves to the pre-migration image" >&2
  exit 1
fi

recovery_compose="$backup_dir/docker-compose.forward-recovery.yml"
cp "$(cat "$backup_dir/candidate-compose")" "$recovery_compose"
sed -E -i "s|(^[[:space:]]+image:[[:space:]]+)localhost:5000/adalqarau-backend:[^ #]+|\1${recovery_image}|" "$recovery_compose"
if ! grep -Fq -- "$recovery_image" "$recovery_compose"; then
  echo "could not bind the candidate-or-newer image into recovery compose" >&2
  exit 1
fi

writer_fence=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/assert-no-backend-writers.sh
docker compose --project-directory "$project_directory" -f "$compose_file" stop -t 180 adalqarau >/dev/null 2>&1 || true
docker compose --project-directory "$project_directory" -f "$compose_file" rm -f adalqarau >/dev/null 2>&1 || true
"$writer_fence" "$previous_image_id" "forward recovery"

MIGRATION_OVERALL_TIMEOUT=10m \
MIGRATION_CONNECT_TIMEOUT=10s \
MIGRATION_DDL_LOCK_TIMEOUT=30s \
MIGRATION_STATEMENT_TIMEOUT=5m \
MIGRATION_UNLOCK_TIMEOUT=10s \
  docker compose --project-directory "$project_directory" -f "$recovery_compose" --profile migrations run --rm --no-deps migrator

cp "$recovery_compose" "$compose_file"
docker compose --project-directory "$project_directory" -f "$compose_file" pull clickhouse
docker compose --project-directory "$project_directory" -f "$compose_file" up -d --no-deps --no-build clickhouse
docker compose --project-directory "$project_directory" -f "$compose_file" up -d --no-deps --no-build adalqarau

initial_id=""
initial_restarts=""
consecutive=0
for _ in $(seq 1 30); do
  id=$(docker compose --project-directory "$project_directory" -f "$compose_file" ps -q clickhouse 2>/dev/null || true)
  if [ -n "$id" ]; then
    read -r running health restarts < <(docker inspect --format '{{.State.Running}} {{.State.Health.Status}} {{.RestartCount}}' "$id")
    if [ "$id" != "$initial_id" ]; then
      initial_id=$id
      initial_restarts=$restarts
      consecutive=0
    fi
    if [ "$running" = true ] && [ "$health" = healthy ] && [ "$restarts" = "$initial_restarts" ]; then
      consecutive=$((consecutive + 1))
      [ "$consecutive" -ge 3 ] && break
    else
      consecutive=0
    fi
  fi
  sleep 2
done
if [ "$consecutive" -lt 3 ]; then
  echo "candidate ClickHouse did not reach stable readiness" >&2
  exit 1
fi

API_PORT=$(awk -F= '$1 == "API_PORT" {print $2}' "$project_directory/.env" 2>/dev/null || true)
API_PORT=${API_PORT:-7000}
initial_id=""
initial_restarts=""
consecutive=0
for _ in $(seq 1 30); do
  id=$(docker compose --project-directory "$project_directory" -f "$compose_file" ps -q adalqarau 2>/dev/null || true)
  if [ -n "$id" ]; then
    read -r running health restarts < <(docker inspect --format '{{.State.Running}} {{.State.Health.Status}} {{.RestartCount}}' "$id")
    if [ "$id" != "$initial_id" ]; then
      initial_id=$id
      initial_restarts=$restarts
      consecutive=0
    fi
    if [ "$running" = true ] && [ "$health" = healthy ] && [ "$restarts" = "$initial_restarts" ] \
       && curl -fsS --max-time 2 "http://localhost:${API_PORT}/health" >/dev/null; then
      consecutive=$((consecutive + 1))
      if [ "$consecutive" -ge 3 ]; then
        touch "$backup_dir/candidate-verified"
        printf 'Forward recovery completed with candidate-or-newer image %s\n' "$recovery_image"
        exit 0
      fi
    else
      consecutive=0
    fi
  fi
  sleep 2
done

echo "candidate-or-newer forward recovery did not reach stable readiness" >&2
exit 1
