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
| `adalqarau-runtime` | Runs the API, sync worker, scheduler, and Telegram bot |
| `adalqarau-api` | Serves Connect RPC and health endpoints |
| `adalqarau-sync-worker` | Processes durable synchronization and scheduled work |
| `adalqarau-cron-scheduler` | Enqueues configured jobs |
| `adalqarau-cron-runner` | Runs one job manually |
| `adalqarau-telegram-bot` | Sends configured Telegram notifications |
| `adalqarau-migrator` | Applies advisory-locked Goose migrations |

PostgreSQL owns transactional and operational state. ClickHouse serves selected
analytics workloads, and RustFS stores generated files through its
S3-compatible API. See [ARCHITECTURE.md](ARCHITECTURE.md) for module boundaries
and dependency rules.

## Local development

Use the repository Nix shell so Go, Buf, sqlc, linters, and generators match CI.
Docker Compose starts the local dependencies and backend:

```bash
nix develop
cp src/backend/.env.example src/backend/.env
docker compose -f src/backend/docker-compose.yaml up -d --build
```

Review `src/backend/.env` before starting. Placeholder OAuth and external API
credentials are not suitable for a shared or public instance. The API listens
on `http://localhost:7000` by default.

To run a command directly while the dependencies are available:

```bash
cd src/backend
go run ./cmd/api
```

## Common commands

Run these from the repository root inside `nix develop`:

| Command | Purpose |
| --- | --- |
| `just backend-generate` | Regenerate protobuf, OpenAPI, sqlc, and config code |
| `just backend-format` | Format handwritten Go and SQL |
| `just backend-lint` | Run Go, SQL, migration, and generation checks |
| `just backend-test` | Run the backend test suite with coverage |
| `just backend-build` | Build every backend command |

Generated files under `internal/pb` and `internal/db` must be regenerated with
`just backend-generate`, not edited by hand.

## Database changes

Schema changes are forward Goose migrations in `migrations/`.
Migration history is append-only after release. The baseline initializes only a
fresh database and intentionally refuses unknown or partially migrated schemas.

Use sqlc for application queries and keep migrations transactional whenever
PostgreSQL permits it. Run `just backend-lint` and `just backend-test` after a
database change.

## Contributing and license

Read the repository [contribution guide](../../CONTRIBUTING.md) and
[security policy](../../SECURITY.md) before submitting changes or vulnerability
reports.

AdalQarau is source-available under the
[PolyForm Noncommercial License 1.0.0](../../LICENSE). Commercial use requires a
separate agreement; see [COMMERCIAL_LICENSE.md](../../COMMERCIAL_LICENSE.md).
