#!/usr/bin/env bash
set -euo pipefail

frontend_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$frontend_dir"

if [[ ! -f .env.e2e.local ]]; then
  echo "Missing src/frontend/.env.e2e.local; copy .env.e2e.example first." >&2
  exit 1
fi

created_dev_vars=0
if [[ -e .dev.vars || -L .dev.vars ]]; then
  if [[ ! -L .dev.vars || "$(readlink .dev.vars)" != ".env.e2e.local" ]]; then
    echo "Refusing to replace existing src/frontend/.dev.vars." >&2
    exit 1
  fi
else
  ln -s .env.e2e.local .dev.vars
  created_dev_vars=1
fi

cleanup() {
  if [[ "$created_dev_vars" == 1 ]]; then
    rm -f .dev.vars
  fi
}
trap cleanup EXIT INT TERM

pnpm test:e2e:deps
pnpm exec playwright test "$@"
