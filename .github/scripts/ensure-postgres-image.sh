#!/usr/bin/env bash
set -euo pipefail

image=${1:?custom PostgreSQL image is required}
postgres_directory=${2:?PostgreSQL build directory is required}

case "$image" in
  postgres:* | docker.io/library/postgres:* | index.docker.io/library/postgres:*)
    echo "refusing official PostgreSQL image identity: $image" >&2
    exit 1
    ;;
esac
if [ ! -f "$postgres_directory/Dockerfile" ]; then
  echo "checked-in PostgreSQL Dockerfile is missing" >&2
  exit 1
fi
if docker image inspect "$image" >/dev/null 2>&1; then
  exit 0
fi

echo "Custom PostgreSQL image $image is absent; rebuilding it from the checked-in Dockerfile"
docker build --tag "$image" --file "$postgres_directory/Dockerfile" "$postgres_directory"
