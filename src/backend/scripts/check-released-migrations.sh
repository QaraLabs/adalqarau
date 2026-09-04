#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -ne 1 ]; then
  echo "usage: $0 BASE_COMMIT" >&2
  exit 2
fi

base_commit=$1
repository_root=$(git rev-parse --show-toplevel)
migration_directory=src/backend/migrations

if ! git cat-file -e "${base_commit}^{commit}" 2>/dev/null; then
  echo "cannot verify released migrations: base commit '$base_commit' is unavailable" >&2
  echo "fetch the target branch history, then retry" >&2
  exit 2
fi

released_ref=$(git tag --merged "$base_commit" --list 'backend-v*' --sort=-v:refname | head -n 1)
if [ -z "$released_ref" ]; then
  echo "cannot verify released migrations: no backend release tag is reachable from '$base_commit'" >&2
  exit 2
fi

mapfile -t released_migrations < <(
  git ls-tree -r --name-only "$released_ref" -- "$migration_directory" |
    grep -E '\.sql$' |
    LC_ALL=C sort
)

changed=()
for migration in "${released_migrations[@]}"; do
  if [ ! -f "$repository_root/$migration" ] ||
    ! git show "$released_ref:$migration" | cmp -s - "$repository_root/$migration"; then
    changed+=("$migration")
  fi
done

if [ "${#changed[@]}" -ne 0 ]; then
  echo "released migrations are immutable; add a new forward migration instead:" >&2
  printf '  %s\n' "${changed[@]}" >&2
  exit 1
fi

echo "Released migration history at $released_ref is unchanged (${#released_migrations[@]} files checked)"
