#!/usr/bin/env bash
set -euo pipefail

ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT
mkdir -p "$ROOT/bin" "$ROOT/postgres"
touch "$ROOT/postgres/Dockerfile"
SCRIPT_DIR=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)
SCRIPT="$SCRIPT_DIR/ensure-postgres-image.sh"
PIN_SCRIPT="$SCRIPT_DIR/pin-postgres-compose-image.sh"
CALLS="$ROOT/docker-calls"

cat > "$ROOT/bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$*" >> "$TEST_DOCKER_CALLS"
if [ "$1" = image ] && [ "$2" = inspect ]; then
  [ "${TEST_IMAGE_PRESENT:-false}" = true ]
  exit
fi
if [ "$1" = build ]; then
  exit 0
fi
echo "unexpected Docker operation: $*" >&2
exit 1
SH
chmod +x "$ROOT/bin/docker"
export PATH="$ROOT/bin:$PATH" TEST_DOCKER_CALLS="$CALLS"

"$SCRIPT" adalqarau-postgres:18-pg-cron-v1 "$ROOT/postgres"
grep -Fqx 'image inspect adalqarau-postgres:18-pg-cron-v1' "$CALLS"
grep -Fqx "build --tag adalqarau-postgres:18-pg-cron-v1 --file $ROOT/postgres/Dockerfile $ROOT/postgres" "$CALLS"
if grep -Eq 'pull|compose|volume|down' "$CALLS"; then
  echo "PostgreSQL image recovery touched a registry, compose project, or volume" >&2
  exit 1
fi

: > "$CALLS"
TEST_IMAGE_PRESENT=true "$SCRIPT" adalqarau-postgres:18-pg-cron-v1 "$ROOT/postgres"
grep -Fqx 'image inspect adalqarau-postgres:18-pg-cron-v1' "$CALLS"
if grep -Fq 'build ' "$CALLS"; then
  echo "existing custom PostgreSQL image was rebuilt" >&2
  exit 1
fi

cat > "$ROOT/compose.yml" <<'YAML'
services:
  db:
    image: postgres:18
    volumes:
      - db_data:/data/postgres
  application:
    image: postgres:18
volumes:
  db_data:
YAML
"$PIN_SCRIPT" "$ROOT/compose.yml" adalqarau-postgres:18-pg-cron-v1
grep -Fq '    image: adalqarau-postgres:18-pg-cron-v1' "$ROOT/compose.yml"
grep -Fq '    pull_policy: never' "$ROOT/compose.yml"
grep -Fq '      - db_data:/data/postgres' "$ROOT/compose.yml"
grep -Fq '  application:' "$ROOT/compose.yml"
grep -A1 -F '  application:' "$ROOT/compose.yml" | grep -Fq '    image: postgres:18'

for unsafe_image in postgres:18 docker.io/library/postgres:18 postgres:18.4; do
  if "$SCRIPT" "$unsafe_image" "$ROOT/postgres" >/dev/null 2>&1; then
    echo "accepted official PostgreSQL image identity: $unsafe_image" >&2
    exit 1
  fi
done

echo "Custom PostgreSQL image recovery fixture tests passed"
