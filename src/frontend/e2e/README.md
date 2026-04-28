# E2E

Default e2e mode is local full-stack:

```bash
pnpm test:e2e
```

It starts the backend from `src/backend` with `go run ./cmd/api`, starts the frontend on `http://127.0.0.1:3000`, and forces the frontend to call `http://127.0.0.1:7000`.

Local mode sets `SUSPICIOUS_CONTRACTS_SKIP_SCORE_RECALC_AFTER_VERDICT=1` and `TELEGRAM_DISABLED=1` for the local backend. This keeps final suspicious verdict e2e tests fast by skipping the global suspicious score recalculation after verdict submit and prevents test status changes from sending Telegram notifications; verdict, history, feedback, and weight learning still run and are rolled back through the database snapshot.

Production/direct mode runs against the live site without local servers:

```bash
pnpm test:e2e:production
```

By default, production mode runs only read-only smoke coverage against `https://adalqarau.kz`. Status mutation tests are opt-in in production mode with `E2E_ALLOW_PRODUCTION_MUTATIONS=1`.

Database rollback uses VPN-reachable PostgreSQL settings. Prefer `E2E_DATABASE_URL`; otherwise the tests build a connection string from `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` found in process env, `src/frontend/.env`, `src/backend/.env`, or repo root `.env`.

The final suspicious verdict test is enabled automatically only in local mode with database access. Production mode skips it unless both `E2E_ALLOW_PRODUCTION_MUTATIONS=1` and `E2E_ALLOW_SUSPICIOUS_FINAL_VERDICTS=1` are set, because the production API runs the full global suspicious score recalculation after final verdicts.

Useful overrides:

```bash
E2E_LOCAL_API_BASE_URL=http://127.0.0.1:7000
E2E_LOCAL_BASE_URL=http://127.0.0.1:3000
E2E_PRODUCTION_BASE_URL=https://adalqarau.kz
E2E_PRODUCTION_API_BASE_URL=https://api.adalqarau.kz
E2E_BACKEND_COMMAND="go run ./cmd/api"
E2E_FRONTEND_COMMAND="pnpm dev --host 127.0.0.1"
E2E_SKIP_WEBSERVER=1
E2E_ALLOW_PRODUCTION_MUTATIONS=1
E2E_ALLOW_SUSPICIOUS_FINAL_VERDICTS=1
PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH=/run/current-system/sw/bin/google-chrome-stable
```
