# Local E2E

The browser suite always runs a local frontend on `127.0.0.1`. By default,
Playwright opens an SSH tunnel to the deployed API at `aq` and starts the local
Vite server:

```bash
just frontend-e2e
# or: cd src/frontend && pnpm test:e2e
```

There is no direct/live-site E2E mode. Both configured URLs must use loopback
hostnames. The suite is serial (`workers: 1`) because mutable tests snapshot and
restore shared state.

## Local authentication without Google UI

Create the ignored file `src/frontend/.env.e2e.local` with mode `0600`:

```dotenv
E2E_AUTH_KEY=<random-local-key-at-least-16-characters>
E2E_AUTHULA_SESSION_COOKIE=<short-lived-raw-adalqarau.authula-cookie>
E2E_EXPECTED_USERNAME=<exact-authula-user.username>
E2E_REMOTE_MUTATIONS=1
```

Generate the local key with `openssl rand -hex 32`. The Authula cookie remains
server-side: Playwright sends the local key to `/api/dev-session`, the local
Vite server validates the configured cookie against the API, and only then sets
an HttpOnly browser cookie. Neither the key nor the raw Authula cookie is
committed or logged. The endpoint exists only in a development build on a
loopback hostname. `/login/dev-session` accepts the same local key for manual
testing.

A live Authula cookie is still required because the deployed API remains the
authority for the test account. Refresh only the ignored local value when the
session expires; Google OAuth is not part of the test flow.

The account must be a dedicated admin E2E account. `E2E_EXPECTED_USERNAME` must
match its Authula `user.username`, not merely an alternate Google email.

## Mutation rollback

Mutable tests fail rather than skip when `E2E_REMOTE_MUTATIONS=1` or the scoped
username is missing. Cleanup connects with `ssh aq`, runs `psql` inside the
configured PostgreSQL container, and executes in `finally` blocks.

The harness:

- restores the complete original indicator row and removes only newly-created
  `indicator_events` for the E2E username;
- restores suspicious verdict, verdict history, factor feedback, all learned
  weights, and weight history;
- rejects final-verdict testing if synchronous global score recalculation is
  enabled on the API process;
- invalidates affected PostgreSQL-backed API caches after direct restoration;
- snapshots current-day company report cache rows for the tested BIN, forces a
  cache miss, restores those rows, and verifies the restored snapshots;
- diffs the report's MinIO prefix and deletes every newly-created DOCX, including
  an object left behind if generation fails before the DB upsert.

Sequence values are intentionally not rewound: doing so would be unsafe with
concurrent production inserts. The dedicated account and serial worker prevent
E2E activity from overlapping itself. Do not use the E2E account manually while
the suite runs.

Telegram delivery is external and cannot be rolled back. Configure the deployed
API and unload worker with the authenticated username:

```dotenv
E2E_TEST_USERNAMES=<exact-authula-user.username>
```

Its status, report, and unload notifications are prefixed with `[E2E TEST]`.
Ordinary users' messages are unchanged. A locally-run API can instead suppress
all Telegram calls with `TELEGRAM_DISABLED=1`.

## Overrides

```dotenv
E2E_LOCAL_API_BASE_URL=http://127.0.0.1:7000
E2E_LOCAL_BASE_URL=http://127.0.0.1:3000
E2E_BACKEND_COMMAND=ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 7000:localhost:7000 aq
E2E_BACKEND_HEALTH_URL=http://127.0.0.1:7000/health
E2E_FRONTEND_COMMAND=pnpm dev --host 127.0.0.1
E2E_SKIP_BACKEND=1
E2E_SKIP_FRONTEND=1
E2E_REMOTE_HOST=aq
E2E_REMOTE_DB_CONTAINER=daca-prod-db
E2E_REMOTE_API_CONTAINER=daca-prod-adalqarau
E2E_REMOTE_MINIO_CONTAINER=daca-prod-minio
PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH=/usr/bin/google-chrome-stable
```

On Fedora, `pnpm test:e2e:deps` installs Chromium and extracts missing runtime
RPM libraries into the ignored `src/frontend/.cache` directory without sudo.
Playwright receives the corresponding `LD_LIBRARY_PATH` automatically.
