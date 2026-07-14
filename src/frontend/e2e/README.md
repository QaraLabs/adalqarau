# E2E

Default e2e mode is local full-stack:

```bash
pnpm test:e2e
```

It starts the backend from `src/backend` with `go run ./cmd/api`, starts the frontend on `http://127.0.0.1:3000`, and forces the frontend to call `http://127.0.0.1:7000`.

Local mode sets `TELEGRAM_DISABLED=1` for the local backend so test status changes do not send Telegram notifications. Final suspicious verdict requests update verdict, history, feedback, and weights synchronously; global suspicious score recalculation is handled by the scheduled backend job instead of blocking the verdict request.

The suite uses Authula session auth. Pass the raw `adalqarau.authula` cookie
value from a live login as `E2E_AUTHULA_SESSION_COOKIE`. Set
`E2E_EXPECTED_USERNAME` to make the suite fail before testing if the cookie
belongs to a different account. Keep these values in an ignored `.env` file or
the process environment; never commit them.

To test the local frontend against the production API without repeating Google
OAuth, use a short-lived cookie from the intended account:

```bash
E2E_LOCAL_API_BASE_URL=https://api.adalqarau.kz \
E2E_BACKEND_HEALTH_URL=https://api.adalqarau.kz/health \
E2E_AUTHULA_SESSION_COOKIE='<raw-cookie-value>' \
E2E_EXPECTED_USERNAME='roman.vassilchenko.work@gmail.com' \
pnpm test:e2e:local
```

The frontend still binds to `127.0.0.1`. When the API URL is production, all
mutation suites remain skipped unless `E2E_ALLOW_PRODUCTION_MUTATIONS=1` is set
explicitly. The `/login/dev-session` helper offers the same workflow for manual
browser testing: it exists only in a development build on a loopback hostname,
validates the cookie with the configured API, stores it as an HttpOnly cookie,
and has no production route or backend bypass.

Production/direct mode runs against the live site without local servers:

```bash
pnpm test:e2e:production
```

By default, production mode runs only read-only smoke coverage against `https://adalqarau.kz`. Status mutation tests are opt-in in production mode with `E2E_ALLOW_PRODUCTION_MUTATIONS=1`.

In production mode, authenticated suites require `E2E_AUTHULA_SESSION_COOKIE`.

Database rollback uses VPN-reachable PostgreSQL settings. Prefer `E2E_DATABASE_URL`; otherwise the tests build a connection string from `DB_HOST`, `DB_PORT`, `DB_USER`, `DB_PASSWORD`, and `DB_NAME` found in process env, `src/frontend/.env`, `src/backend/.env`, or repo root `.env`.

The final suspicious verdict test is enabled automatically only in local mode with database access. Production mode skips it unless both `E2E_ALLOW_PRODUCTION_MUTATIONS=1` and `E2E_ALLOW_SUSPICIOUS_FINAL_VERDICTS=1` are set.

Useful overrides:

```bash
E2E_LOCAL_API_BASE_URL=http://127.0.0.1:7000
E2E_LOCAL_BASE_URL=http://127.0.0.1:3000
E2E_PRODUCTION_BASE_URL=https://adalqarau.kz
E2E_PRODUCTION_API_BASE_URL=https://api.adalqarau.kz
E2E_BACKEND_COMMAND="go run ./cmd/api"
E2E_FRONTEND_COMMAND="pnpm dev --host 127.0.0.1"
E2E_SKIP_WEBSERVER=1
E2E_AUTHULA_SESSION_COOKIE=<raw-adalqarau.authula-cookie-value>
E2E_EXPECTED_USERNAME=<expected-account-email>
E2E_ALLOW_PRODUCTION_MUTATIONS=1
E2E_ALLOW_SUSPICIOUS_FINAL_VERDICTS=1
PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH=/run/current-system/sw/bin/google-chrome-stable
```
