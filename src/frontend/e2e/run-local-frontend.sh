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
  echo "Refusing to start while src/frontend/.dev.vars exists." >&2
  exit 1
fi

unset E2E_USERNAME E2E_PASSWORD E2E_EXPECTED_PRINCIPAL_ID E2E_RUN_ID
unset AUTHULA_SECRET AUTHULA_DATABASE_URL DB_PASSWORD GOOGLE_CLIENT_SECRET
unset JWT_AUTH_KEY MINIO_SECRET MINIO_ROOT_PASSWORD TELEGRAM_BOT_TOKEN

pnpm dev "$@"
