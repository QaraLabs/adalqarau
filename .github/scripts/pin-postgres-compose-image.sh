#!/usr/bin/env bash
set -euo pipefail

compose_file=${1:?compose file is required}
image=${2:?custom PostgreSQL image is required}
case "$image" in
  postgres:* | docker.io/library/postgres:* | index.docker.io/library/postgres:*)
    echo "refusing official PostgreSQL image identity: $image" >&2
    exit 1
    ;;
esac

temporary=$(mktemp "${compose_file}.XXXXXX")
trap 'rm -f "$temporary"' EXIT
awk -v image="$image" '
  $0 == "  db:" { in_db=1; print; next }
  in_db && /^    image:/ {
    print "    image: " image
    print "    pull_policy: never"
    replaced=1
    next
  }
  in_db && /^    pull_policy:/ { next }
  in_db && /^  [^ ]/ { in_db=0 }
  { print }
  END { if (!replaced) exit 42 }
' "$compose_file" > "$temporary"
chmod --reference="$compose_file" "$temporary"
mv "$temporary" "$compose_file"
trap - EXIT
