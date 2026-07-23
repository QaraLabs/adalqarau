#!/usr/bin/env bash
set -euo pipefail

ROOT=$(mktemp -d)
trap 'rm -rf "$ROOT"' EXIT
mkdir -p "$ROOT/bin" "$ROOT/project/pgdata"
touch "$ROOT/project/compose.yml"
SCRIPT=$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/postgres-migration-preflight.sh

cat > "$ROOT/bin/docker" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
if [ "$1" = compose ]; then
  case " $* " in
    *" ps -q db "*) echo db-container ;;
    *) exit 1 ;;
  esac
elif [ "$1" = inspect ]; then
  echo true
elif [ "$1" = exec ]; then
  if [[ " $* " == *" -At -F "* ]]; then
    echo "1048576 0 0 0"
  elif [[ " $* " == *" df -PB1 "* ]]; then
    printf 'Filesystem 1-blocks Used Available Capacity Mounted on\n'
    printf '/dev/test 100000000000 1 %s 1%% /test\n' "${TEST_FREE_BYTES:-90000000000}"
  else
    cat >/dev/null
  fi
else
  exit 1
fi
SH
chmod +x "$ROOT/bin/docker"

cat > "$ROOT/bin/df" <<'SH'
#!/usr/bin/env bash
set -euo pipefail
printf 'Filesystem 1-blocks Used Available Capacity Mounted on\n'
printf '/dev/test 100000000000 1 %s 1%% /test\n' "${TEST_FREE_BYTES:-90000000000}"
SH
chmod +x "$ROOT/bin/df"

export PATH="$ROOT/bin:$PATH"

if "$SCRIPT" "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 0 1000 >/dev/null 2>&1; then
  echo "preflight accepted a missing recorded peak" >&2
  exit 1
fi
if "$SCRIPT" "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 10485760 not-numeric >/dev/null 2>&1; then
  echo "preflight accepted a non-numeric workflow reserve" >&2
  exit 1
fi

OUTPUT=$("$SCRIPT" "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 10485760 68719476736)
grep -q 'postgres_preflight=passed' <<<"$OUTPUT"
grep -q 'peak_wal_delta_bytes=10485760' <<<"$OUTPUT"
grep -q 'configured_reserve_bytes=68719476736' <<<"$OUTPUT"

if TEST_FREE_BYTES=1000000 "$SCRIPT" "$ROOT/project/compose.yml" "$ROOT/project" "$ROOT/project/pgdata" 10485760 68719476736 >/dev/null 2>&1; then
  echo "preflight accepted insufficient filesystem capacity" >&2
  exit 1
fi

echo "PostgreSQL migration preflight fail-closed fixture tests passed"
