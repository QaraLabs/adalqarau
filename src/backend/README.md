# AdalQarau backend

The Go backend for [AdalQarau](../../README.md). It exposes the Connect RPC API,
ingests public-procurement data, calculates explainable risk indicators, runs
durable scheduled jobs, and produces reports and exports.

Risk indicators support human review; they are not proof of corruption or a
legal conclusion.

## Architecture

The production image contains these commands:

| Command | Purpose |
| --- | --- |
| `adalqarau-runtime` | Runs the API, the River job engine, and the Telegram bot |
| `adalqarau-migrator` | Applies advisory-locked Goose migrations, then River's migrations |
| `adalqarau-analytics` | Runs the analytics service, which owns ClickHouse |

PostgreSQL owns application state; procurement facts and analytics live in
ClickHouse behind the analytics service. RustFS stores generated files through its S3-compatible API. See
[ARCHITECTURE.md](ARCHITECTURE.md) for module boundaries and dependency rules.

Generated Excel exports and company reports are private, retained for at most
24 hours, and downloaded through authorization-time presigned URLs. A durable
scheduled cleanup removes expired objects and finalizes their metadata; failed
storage deletion remains retryable instead of being acknowledged as complete.

Individual and combined Excel exports read evidence from the analytics build
published when they open, bounded by `EXPORT_ALL_INDICATORS_SNAPSHOT_DEADLINE`
(`30m` in the Compose files and the example environment). This setting applies
to every indicator export; a retry reads the build published by then.

## Local development

Make sure Go, Buf, sqlc, linters, and generators are available on `PATH`.
Docker Compose starts the local dependencies and backend:

```bash
pnpm bootstrap
# Edit src/backend/.env and replace every placeholder.
pnpm backend:config-check
cd src/backend
docker compose --env-file .env up -d db pgbouncer rustfs clickhouse analytics
docker compose --env-file .env --profile migrations run --rm migrator
docker compose --env-file .env up -d --build adalqarau
```

Review `src/backend/.env` before starting. Placeholder OAuth and external API
credentials are not suitable for a shared or public instance. The API listens
on `http://localhost:7000` by default.

To run a command directly while the dependencies are available:

```bash
cd src/backend
go run ./cmd/runtime
```

## Common commands

Run these from the repository root:

| Command | Purpose |
| --- | --- |
| `pnpm backend:generate` | Regenerate protobuf, sqlc, and config code |
| `pnpm backend:format` | Format handwritten Go and SQL |
| `pnpm backend:lint` | Run Go, SQL, migration, and generation checks |
| `pnpm backend:test` | Run the backend test suite with coverage |
| `pnpm backend:build` | Build the runtime, migrator, and analytics service |

Generated files under `internal/pb` and `internal/db` must be regenerated with
`pnpm backend:generate`, not edited by hand.

## Database changes

Schema changes are forward Goose migrations in `migrations/`.
Migration history is append-only after release. The baseline initializes only a
fresh database and intentionally refuses unknown or partially migrated schemas.

Use sqlc for application queries and keep migrations transactional whenever
PostgreSQL permits it. Run `pnpm backend:lint` and `pnpm backend:test` after a
database change.

## Contributing and license

Read the repository [contribution guide](../../CONTRIBUTING.md) and
[security policy](../../SECURITY.md) before submitting changes or vulnerability
reports.

AdalQarau is source-available under the
[PolyForm Noncommercial License 1.0.0](../../LICENSE). Commercial use requires a
separate agreement; see [COMMERCIAL_LICENSE.md](../../COMMERCIAL_LICENSE.md).
