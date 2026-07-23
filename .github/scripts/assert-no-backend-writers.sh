#!/usr/bin/env bash
set -euo pipefail

previous_image_id=${1:?previous image ID is required}
phase=${2:?fence phase is required}

inspect_and_remove_backend_container() {
  local container_id=$1 compose_service image_id executable environment semantic_writer=false
  if ! compose_service=$(docker inspect --format '{{index .Config.Labels "com.docker.compose.service"}}' "$container_id") ||
     ! image_id=$(docker inspect --format '{{.Image}}' "$container_id") ||
     ! executable=$(docker inspect --format '{{.Path}} {{json .Args}}' "$container_id") ||
     ! environment=$(docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$container_id"); then
    echo "Could not inspect container $container_id during $phase; refusing migration" >&2
    exit 1
  fi

  if printf '%s\n' "$executable" | grep -Eq '(^|[/[:space:]".])(adalqarau-)?(runtime|api|cron-scheduler|cron-runner|sync-worker|telegram-bot|e2e-principal)([[:space:]"|]|$)'; then
    semantic_writer=true
  fi
  if printf '%s\n' "$environment" | grep -Eq '^ADALQARAU_(PROCESS_)?ROLE=(runtime|api|cron-scheduler|cron-runner|sync-worker|telegram-bot|e2e-principal)$'; then
    semantic_writer=true
  fi

  if [ "$image_id" = "$previous_image_id" ] || [ "$compose_service" = adalqarau ] || [ "$semantic_writer" = true ]; then
    docker stop -t 180 "$container_id" >/dev/null 2>&1 || true
    docker rm -f "$container_id" >/dev/null
  fi
}

# A removed container cannot be restarted by its restart policy. Repeating the
# complete semantic inventory removes a container recreated by an external race.
for _ in 1 2 3; do
  while IFS= read -r container_id; do
    [ -z "$container_id" ] || inspect_and_remove_backend_container "$container_id"
  done < <(docker ps -aq)
  sleep 1
done

remaining=""
while IFS= read -r container_id; do
  [ -z "$container_id" ] && continue
  compose_service=$(docker inspect --format '{{index .Config.Labels "com.docker.compose.service"}}' "$container_id") || exit 1
  image_id=$(docker inspect --format '{{.Image}}' "$container_id") || exit 1
  executable=$(docker inspect --format '{{.Path}} {{json .Args}}' "$container_id") || exit 1
  environment=$(docker inspect --format '{{range .Config.Env}}{{println .}}{{end}}' "$container_id") || exit 1
  if [ "$image_id" = "$previous_image_id" ] || [ "$compose_service" = adalqarau ] ||
     printf '%s\n%s\n' "$executable" "$environment" | grep -Eq '(adalqarau-)?(runtime|api|cron-scheduler|cron-runner|sync-worker|telegram-bot|e2e-principal)|ADALQARAU_(PROCESS_)?ROLE='; then
    remaining="${remaining}${container_id} image=${image_id} service=${compose_service} executable=${executable}\n"
  fi
done < <(docker ps -aq)
if [ -n "$remaining" ]; then
  echo "Backend writer containers remain during $phase, regardless of image tag, digest, alias, image ID, registry, entrypoint wrapper, or restart policy" >&2
  printf '%b' "$remaining" >&2
  exit 1
fi
