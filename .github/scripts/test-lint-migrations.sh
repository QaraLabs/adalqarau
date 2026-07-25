#!/usr/bin/env bash
set -euo pipefail

repository_root=$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)
script="$repository_root/.github/scripts/lint-migrations.sh"
root=$(mktemp -d)
cleanup() {
  rm -rf "$root"
}
trap cleanup EXIT
mkdir -p "$root/backend/migrations" "$root/bin"

cat >"$root/bin/squawk" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
printf '%s\n' "$@" >"$SQUAWK_ARGS"
SH
chmod +x "$root/bin/squawk"

if "$script" "$root/bin/squawk" "$root/backend" >/dev/null 2>&1; then
  echo "migration lint accepted a missing baseline" >&2
  exit 1
fi
printf '%s\n' 'not a Goose migration' >"$root/backend/migrations/20260723120000_baseline.sql"
if "$script" "$root/bin/squawk" "$root/backend" >/dev/null 2>&1; then
  echo "migration lint accepted invalid baseline boundaries" >&2
  exit 1
fi
cat >"$root/backend/migrations/20260723120000_baseline.sql" <<'SQL'
-- +goose Up
SELECT 1;
-- +goose Down
SELECT 1;
SQL
export SQUAWK_ARGS="$root/squawk-args"
"$script" "$root/bin/squawk" "$root/backend" >/dev/null
if [ -e "$SQUAWK_ARGS" ]; then
  echo "migration lint passed the exempt baseline to Squawk" >&2
  exit 1
fi
cat >"$root/backend/migrations/20260723120001_future.sql" <<'SQL'
-- +goose Up
SELECT 1;
-- +goose Down
SELECT 1;
SQL
"$script" "$root/bin/squawk" "$root/backend" >/dev/null
grep -Fqx -- '--config=.squawk.toml' "$SQUAWK_ARGS"
grep -Fqx -- "$root/backend/migrations/20260723120001_future.sql" "$SQUAWK_ARGS"
if grep -Fq -- '20260723120000_baseline.sql' "$SQUAWK_ARGS"; then
  echo "migration lint passed the exempt baseline to Squawk" >&2
  exit 1
fi

cat >"$root/bin/squawk" <<'SH'
#!/usr/bin/env bash
exit 23
SH
chmod +x "$root/bin/squawk"
if "$script" "$root/bin/squawk" "$root/backend" >/dev/null 2>&1; then
  echo "migration lint ignored a Squawk failure" >&2
  exit 1
fi

echo "Migration lint fixture tests passed"
