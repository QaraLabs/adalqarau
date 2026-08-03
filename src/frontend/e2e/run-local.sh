#!/usr/bin/env bash
set -euo pipefail

frontend_dir=$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)
cd "$frontend_dir"

if [[ ! -f .env.e2e.local ]]; then
  echo "Missing src/frontend/.env.e2e.local; copy .env.e2e.example first." >&2
  exit 1
fi

env_mode=$(stat -c '%a' .env.e2e.local)
if [[ "$env_mode" != "600" ]]; then
  echo "src/frontend/.env.e2e.local must have mode 0600 (found $env_mode)." >&2
  exit 1
fi

if [[ -e .dev.vars || -L .dev.vars ]]; then
  echo "Refusing to run while src/frontend/.dev.vars exists; E2E credentials must not be exposed to Vite." >&2
  exit 1
fi

export E2E_RUN_ID
E2E_RUN_ID=$(< /proc/sys/kernel/random/uuid)
export E2E_REMOTE_MUTATIONS
E2E_REMOTE_MUTATIONS=$(grep -E '^E2E_REMOTE_MUTATIONS=' .env.e2e.local | cut -d= -f2- | tr -d "\"'" | tr -d '\r' | xargs)
if [ -z "$E2E_REMOTE_MUTATIONS" ]; then
  E2E_REMOTE_MUTATIONS=1
fi
export E2E_REMOTE_MINIO_ALIAS
E2E_REMOTE_MINIO_ALIAS=$(grep -E '^E2E_REMOTE_MINIO_ALIAS=' .env.e2e.local | cut -d= -f2- | tr -d "\"'" | tr -d '\r' | xargs)
if [ -z "$E2E_REMOTE_MINIO_ALIAS" ]; then
  echo "Missing E2E_REMOTE_MINIO_ALIAS in src/frontend/.env.e2e.local. Copy src/frontend/.env.e2e.local.template and set E2E_REMOTE_MINIO_ALIAS to the cleanup alias (for example: e2e-cleanup)." >&2
  exit 1
fi

node --experimental-strip-types --no-warnings -e \
  'import("./e2e/support/env.ts").then(({ requireE2ESuiteEnv }) => requireE2ESuiteEnv())'

unset E2E_USERNAME E2E_PASSWORD E2E_EXPECTED_PRINCIPAL_ID
unset AUTHULA_SECRET AUTHULA_DATABASE_URL DB_PASSWORD
unset JWT_AUTH_KEY MINIO_SECRET MINIO_ROOT_PASSWORD TELEGRAM_BOT_TOKEN

pnpm test:e2e:deps
pnpm exec playwright test "$@"
