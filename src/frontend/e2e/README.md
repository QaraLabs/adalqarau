# Local E2E

The browser suite runs the frontend on loopback and can run against a loopback API
proxy from SSH or an already-provisioned local loopback endpoint. The complete suite has
one entry point from repo root:

```bash
just frontend-e2e
```

If your API endpoint is exposed only through `ssh -L 7000:localhost:7000 aq`, use:

```bash
just e2e-aq
```

For one-command recovery and setup from `.env.e2e.local`, run:

```bash
just e2e-aq-setup    # auto status + rotate if principal was unavailable
```

Then run:

```bash
just e2e-aq
```

If the run fails with:

```text
ERROR:  e2e suite owner principal is unavailable
```

recover the principal lifecycle using the same immutable ID from
`E2E_EXPECTED_PRINCIPAL_ID`:

```bash
./bin/adalqarau-e2e-principal status --principal-id <id>
read -rs E2E_PASSWORD
printf '%s' "$E2E_PASSWORD" | ./bin/adalqarau-e2e-principal rotate --principal-id <id> --password-stdin
```

`e2e-principal` now auto-switches to `E2E_REMOTE_HOST`/`E2E_PRINCIPAL_REMOTE_HOST` when
local DB vars are not configured, so this also works on laptops that only have
frontend e2e env:

```bash
E2E_PRINCIPAL_REMOTE_HOST=aq ./bin/adalqarau-e2e-principal status --principal-id <id>
read -rs E2E_PASSWORD
printf '%s' "$E2E_PASSWORD" | E2E_PRINCIPAL_REMOTE_HOST=aq ./bin/adalqarau-e2e-principal rotate --principal-id <id> --password-stdin
unset E2E_PASSWORD
```

`e2e-aq` explicitly sets the remote host to `aq` so stale local `E2E_REMOTE_HOST` values from older runs are ignored; other e2e lifecycle values come from `.env.e2e.local`.

or directly

```bash
just frontend-e2e-aq
```

The command generates a fresh UUID for the run, installs the Playwright browser
when needed, starts the tunnel and local frontend, executes the serial suite,
rolls back run-owned state, removes exact run-owned MinIO objects, invalidates
the E2E session, and closes the run. There is no direct live-site mode; frontend
and API URLs must both use a loopback hostname.

Full-suite mode requires `E2E_REMOTE_MUTATIONS=1` and
`E2E_REMOTE_MINIO_ALIAS` pointing to the dedicated cleanup identity.
Read-only mode (`E2E_REMOTE_MUTATIONS=0`) does not require alias.

For read-only latency checks use `just api-latency-slo` instead of `just e2e`; that
path intentionally sets `E2E_REMOTE_MUTATIONS=0` and does not require an alias.

Use `src/frontend/.env.e2e.local.template` as the baseline, copy it to
`src/frontend/.env.e2e.local`, and keep `.env.e2e.local` at mode `0600`.

## Dedicated principal

The E2E identity is a singleton app principal with provider `e2e`, a fixed
immutable app ID, the name `E2E test principal`, only the admin role, every
concrete region, no Google identity, and no Telegram binding. Ordinary users
continue to authenticate only with Google OAuth; password and signup plugins are
not installed in the ordinary Authula handler.

Build the operator with `just backend-build`. Run it in an environment that has
the same application and Authula database configuration as the API. Passwords
are accepted only on stdin and must contain 32–64 bytes:

```bash
read -rs E2E_PASSWORD
printf '%s' "$E2E_PASSWORD" | ./bin/adalqarau-e2e-principal provision \
  --username e2e.test --password-stdin
unset E2E_PASSWORD
```

The command prints the immutable `principal_id` but never the username,
password, hash, Authula ID, session, or secret. Existing mutable role, region,
name, or Telegram drift is repaired only after the immutable app/Authula binding
and supplied password have been verified.

Credential lifecycle commands are:

```bash
read -rs E2E_PASSWORD
printf '%s' "$E2E_PASSWORD" | ./bin/adalqarau-e2e-principal rotate \
  --principal-id 123 --password-stdin
unset E2E_PASSWORD

./bin/adalqarau-e2e-principal status --principal-id 123
./bin/adalqarau-e2e-principal disable --principal-id 123
```

Rotation and disable operations share the login advisory lock, revoke Authula
sessions, and delete durable session bindings. They refuse to run while any E2E
run is unfinished; recover that run with the browser harness before changing the
credential. If Authula revocation fails during rotation, the new credential
remains disabled.

## Configuration

The API reads these keys:

- `E2E_PASSWORD_AUTH_ENABLED`
- `E2E_PRINCIPAL_USER_ID`
- `E2E_PASSWORD_AUTH_ORIGIN`
- `E2E_TRUSTED_PROXY_CIDRS`
- `E2E_INSECURE_LOOPBACK_HTTP`
- `E2E_LIFECYCLE_DATABASE_URL` (must connect directly to PostgreSQL, never PgBouncer)
- `E2E_LIFECYCLE_DB_MAX_CONNS` (minimum 4; default 8)

Startup also probes the PgBouncer admin database and `SHOW pool_mode`; it
rejects every PgBouncer endpoint, including session mode. The ordinary API may
remain behind transaction-mode PgBouncer, but lifecycle locks use the dedicated
direct PostgreSQL pool.

The origin must exactly match the local frontend origin used by the browser.
Trusted proxy entries are optional IP addresses or CIDRs; forwarded addresses
are ignored unless the direct peer is trusted. HTTPS is required for the E2E
origin, Authula base URL, and frontend origin. Local `http://localhost` or
`http://127.0.0.1` is accepted only when `E2E_INSECURE_LOOPBACK_HTTP` is
explicitly enabled; non-loopback HTTP is always rejected.

Copy `src/frontend/.env.e2e.example` to the ignored
`src/frontend/.env.e2e.local`, fill it locally, and set its mode to `0600`. The
required harness keys are:

- `E2E_USERNAME`
- `E2E_PASSWORD`
- `E2E_EXPECTED_PRINCIPAL_ID`
- `E2E_REMOTE_MUTATIONS`
- `E2E_REMOTE_MINIO_ALIAS` (optional when `E2E_REMOTE_MUTATIONS=0`)

The runner refuses to start if `.dev.vars` exists, does not source the secret
file into the process environment, and passes an allowlist of non-secret
variables to Vite, browser, SSH, and curl child processes. It never writes a raw
session cookie. `E2E_RUN_ID` is generated by the runner and must not be stored in
the local file.

Optional harness overrides are:

- `E2E_LOCAL_API_BASE_URL`
- `E2E_LOCAL_BASE_URL`
- `E2E_BACKEND_COMMAND`
- `E2E_BACKEND_HEALTH_URL`
- `E2E_FRONTEND_COMMAND`
- `E2E_SKIP_BACKEND`
- `E2E_SKIP_FRONTEND`
- `E2E_REMOTE_HOST`
- `E2E_REMOTE_DB_CONTAINER`
- `E2E_REMOTE_MINIO_CONTAINER`
- `PLAYWRIGHT_CHROMIUM_EXECUTABLE_PATH`

## API latency guardrail

Run the performance specification only against an immutable, production-sized
development or replica snapshot:

```bash
just api-latency-slo dev fixture-2026-07-15 http://127.0.0.1:7000 71 "snapshot trade method"
```

Optional final arguments override the default 30 samples and 5 warm-ups. The
required region ID and trade method must identify nonempty suspicious-contract
subsets in that exact immutable snapshot. The target validates the `dev|replica`
label, explicit loopback API URL, disabled business mutations, sample counts,
and known production targets before Playwright starts.

The ignored E2E file supplies the dedicated username, password, immutable
principal ID, and explicit non-production `E2E_REMOTE_HOST` and
`E2E_REMOTE_DB_CONTAINER` used only for lifecycle ownership. The command
generates a fresh run UUID and does not pass credentials, cookies, or tokens to
SSH, database, browser, Vite, or backend child processes.

Latency setup and teardown may write only the dedicated principal's suite-owner,
run, lease, and session lifecycle rows. `E2E_REMOTE_MUTATIONS=0` remains a strict
prohibition on business and MinIO mutations. Teardown verifies that the run owns
no unload, report, or object rows before invalidating the session and finishing
the run. A live owner
blocks concurrent runs; an expired owner can be recovered only when the abandoned
run passes the same no-business-state check. A read-only database or unavailable
lifecycle target fails setup closed.

The region and trade-method scenarios require a positive, strictly narrower
total, stable repeated totals and ordered page IDs, and a page different from
the unfiltered first page. The response does not expose either predicate, so
the suite pairs the snapshot-specific narrowing proof with structural SQL
predicate tests.

The attached RPC/infrastructure inventory and authorization/timing-header probes
are coverage evidence only. Only authenticated representative requests with
warm-up and sampled executions contribute P50/P95/P99 evidence. No local result
is a production SLO claim without a representative snapshot and declared
concurrency policy.

Set `E2E_LATENCY_SLO_GENERATE_ATTESTATION=1` for the first acceptance run of a
new immutable snapshot. The read-only workloads write their totals and ordered
identity SHA-256 values to the ignored
`src/frontend/.latency-snapshot-attestation.json` file with mode `0600`; use its
`expectedResults` object as `E2E_LATENCY_SLO_EXPECTED_RESULTS_JSON` for later
runs.

## Authentication protections

`POST /api/auth/e2e/sign-in` is registered only when the server feature is
enabled. Authula's email-password plugin owns password verification, password
hash storage, and session creation; signup is disabled and the plugin's public
routes are not exposed. The application neither verifies an application-owned
password hash nor inserts Authula sessions manually.

The application restricts the endpoint to the exact configured `Origin` and
network policy, validates the request, rate-limits attempts, and accepts only
the pre-provisioned Authula account carrying the E2E metadata marker and mapped
application principal. A successful login is bound to one run and a one-hour
Authula session. Every authenticated request acquires a run lease and rejects
disabled, rotated, expired, finished, or orphaned bindings. A second run cannot
use the singleton principal concurrently.

Global setup claims the singleton suite owner and renews its heartbeat every 15
seconds without overlapping requests. A live owner blocks another suite;
recovery is allowed only after the previous owner and run have expired.

## Export cleanup and external effects

Company-report cache rows use a run-specific cache scope, leaving the shared
daily cache untouched. Company reports and unloads persist the principal/run
provenance. Async unload workers reconstruct that context before processing.
Every E2E object is registered before upload and stored below `e2e/<run-id>/`;
cleanup accepts and deletes only those exact registered keys, then records their
deletion. `E2E_REMOTE_MINIO_ALIAS` must already exist inside the MinIO container
and use a dedicated cleanup identity limited to the configured bucket and
`e2e/*` keys. It needs exact-object stat/list, multipart list/abort, version list,
and object/version delete permissions. The harness never reads root credentials
or creates an alias.

All E2E-aware notification paths return before calling the Telegram adapter,
and the adapter itself also rejects E2E context. Global teardown takes the
exclusive lifecycle lock, waits for request and async-worker leases to drain,
invalidates the run, deletes run-owned export rows and exact registered objects,
and only then marks the run finished. Any cleanup failure leaves the run
in `recovery_required` for the next invocation instead of claiming success.

On Fedora, the dependency helper extracts missing browser runtime libraries into
the ignored `src/frontend/.cache` directory without sudo.
