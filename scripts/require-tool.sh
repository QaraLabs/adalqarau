#!/usr/bin/env bash
set -euo pipefail

if [ "$#" -lt 1 ] || [ "$#" -gt 2 ]; then
  echo "usage: $0 TOOL [LOCAL_EXECUTABLE]" >&2
  exit 2
fi

tool=$1
local_executable=${2:-}

if [ -n "$local_executable" ] && [ -x "$local_executable" ]; then
  printf '%s\n' "$local_executable"
  exit 0
fi

if executable=$(command -v "$tool"); then
  printf '%s\n' "$executable"
  exit 0
fi

echo "required tool '$tool' was not found" >&2
echo "enter the pinned development environment with 'nix develop', then retry" >&2
exit 127
