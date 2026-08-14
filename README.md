# AdalQarau

AdalQarau, or **Адал Қарау** ("honest view" in Kazakh), is a Kazakhstan
public procurement analysis system for corruption-risk detection, analyst
workflows, exports, and administration.

## Monorepo Layout

```text
adalqarau/
├── AGENTS.md            # Repository instructions for AI agents
├── justfile             # Canonical build, test, lint, and generation commands
├── src/
│   ├── backend/         # Go backend, workers, migrations, queries, local stack
│   ├── frontend/        # React 19 + TanStack Start frontend
│   └── protobuf/        # Shared protobuf API contracts
└── README.md
```

## Requirements

- Go 1.26.4+
- Node.js 25+
- pnpm 11+
- Docker and Docker Compose
- `just` for repository-level commands

Install the pinned backend generation and Go lint tools with
`just backend-install-tools`. Full backend linting also requires `protolint` and
`squawk` on `PATH`.

## Quick Start

Start the backend local stack:

```bash
cd src/backend
cp .env.example .env
docker compose up -d --build
```

Start the frontend:

```bash
cd src/frontend
pnpm install
pnpm dev
```

The backend API listens on `http://localhost:7000` by default. The frontend dev
server URL is printed by `pnpm dev`.

## Repository Commands

Run these from the repository root:

```bash
just --list
just generate
just format
just lint
just test
just build
just release
```

Common scoped commands:

| Command                    | Description                                      |
| -------------------------- | ------------------------------------------------ |
| `just backend-generate`    | Regenerate and format backend generated code     |
| `just backend-build`       | Generate, then build all backend binaries        |
| `just backend-test`        | Generate, then run backend tests with coverage   |
| `just backend-test-race`   | Generate, then run tests with the race detector  |
| `just backend-lint`        | Generate, then run Go, SQL, and protobuf linting |
| `just backend-format`      | Format handwritten Go and run `go mod tidy`      |
| `just frontend-dev`        | Start the frontend dev server                    |
| `just frontend-generate`   | Generate Connect client types and Paraglide data |
| `just frontend-type-check` | Generate route/i18n data and run TypeScript      |
| `just frontend-build`      | Build the frontend                               |
| `just frontend-lint`       | Run frontend linting                             |
| `just frontend-format`     | Run frontend formatting                          |

## Backend

The backend is a Go service using Connect RPC/gRPC with REST transcoding. It
analyzes Kazakhstan public procurement data, calculates risk indicators,
handles analyst workflows, and runs scheduled/background processing.

### Backend Stack

| Component     | Technology                        |
| ------------- | --------------------------------- |
| Language      | Go 1.26.4+                        |
| API           | Connect RPC / gRPC                |
| Database      | PostgreSQL with `pgx` and `sqlc`  |
| Cache         | Valkey / Redis-compatible storage |
| Storage       | MinIO / S3-compatible storage     |
| Secrets       | HashiCorp Vault                   |
| Notifications | Telegram Bot API                  |
| Jobs          | Runtime, sync worker, and cron jobs |
| Migrations    | goose                             |

### Backend Layout

```text
src/backend/
├── cmd/                     # Thin executable adapters
│   ├── api/                 # Connect API server
│   ├── adalqarau_runtime/   # Production process supervisor
│   ├── cron_runner/         # Manual one-shot job runner
│   ├── cron_scheduler/      # Scheduled job process
│   ├── migrator/            # One-shot database migrator
│   ├── sync_worker/         # Contract sync worker
│   └── telegram_bot/        # Telegram bot
├── config/                  # Configuration schema and templates
├── internal/
│   ├── adapter/             # Outbound adapters: goszakup, S3, Telegram, etc.
│   ├── app/                 # Connect inbound adapters and protobuf conversion
│   ├── bootstrap/           # Process lifecycle, job wiring, and composition roots
│   ├── db/                  # Generated sqlc code
│   ├── middleware/          # HTTP and Connect middleware
│   ├── model/               # Domain models and policy
│   ├── pb/                  # Generated protobuf and Connect code
│   ├── repository/          # Persistence adapters
│   ├── service/             # Application use cases and ports
│   └── tools/               # Shared backend utilities
├── migrations/              # goose SQL migrations
├── queries/                 # sqlc query sources
├── scripts/                 # Generation helpers
├── tests/                   # Backend integration/contract utilities
├── docker-compose.yaml      # Local backend stack
├── Dockerfile
├── go.mod
└── sqlc.yaml
```

`internal/db` sqlc output and all files under `internal/pb` are generated
locally by `just backend-generate`, ignored by Git, and should not be edited by
hand. The handwritten `internal/db/schema_test.go` remains version-controlled.
Backend build, test, and lint recipes run generation first, so install the
backend tools before using them on a fresh checkout. Docker and CI also generate
these packages before compiling.

### Backend Environment

For local Docker Compose, copy the example environment file first:

```bash
cd src/backend
cp .env.example .env
```

Core variables:

| Variable         | Required | Description                                              |
| ---------------- | -------- | -------------------------------------------------------- |
| `ENVIRONMENT`    | yes      | Runtime mode, for example `production` or `test`         |
| `CONFIG_PATH`    | no       | Override config file path, default `config/config.yaml`  |
| `MIGRATION_PATH` | no       | Override migrations path, default `./migrations`         |
| `BUILD_HASH`     | no       | Build metadata injected into the binary                  |

Database variables:

| Variable      | Required | Description                                        |
| ------------- | -------- | -------------------------------------------------- |
| `DB_USER`     | yes      | PostgreSQL username                                |
| `DB_PASSWORD` | yes      | PostgreSQL password                                |
| `DB_NAME`     | yes      | PostgreSQL database name                           |
| `DB_HOST`     | yes      | PostgreSQL host, use `localhost` for local binaries |
| `DB_PORT`     | yes      | PostgreSQL port, default `5432`                    |

MinIO variables:

| Variable              | Required            | Description                                  |
| --------------------- | ------------------- | -------------------------------------------- |
| `MINIO_BUCKET`        | yes                 | Bucket name for exports                      |
| `MINIO_ENDPOINT`      | yes                 | MinIO endpoint, default `http://minio:9000`  |
| `MINIO_ACCESS`        | yes                 | Access key                                   |
| `MINIO_SECRET`        | yes                 | Secret key                                   |
| `MINIO_PUBLIC_URL`    | yes                 | Public URL for download links                |
| `MINIO_ROOT_USER`     | required for Docker | Root user for the MinIO container            |
| `MINIO_ROOT_PASSWORD` | required for Docker | Root password for the MinIO container        |

## Frontend

The frontend is a React 19 application built with TanStack Start, TanStack
Router, TanStack Query, Tailwind CSS v4, shadcn/ui, Radix primitives, and
ConnectRPC-generated clients.

### Frontend Layout

```text
src/frontend/
├── e2e/                     # Playwright end-to-end tests
├── messages/                # Paraglide/inlang source messages
├── project.inlang/          # Localization project configuration
├── proto/                   # Generated protobuf/Connect TypeScript
├── src/
│   ├── components/          # UI primitives and domain components
│   ├── integrations/        # Framework integrations
│   ├── lib/                 # Shared frontend utilities and hooks
│   ├── paraglide/           # Generated localization runtime
│   ├── routes/              # TanStack file routes
│   ├── shared/api/          # Connect transports, API wrappers, query keys
│   └── types/               # Shared TypeScript types
├── components.json          # shadcn/ui configuration
├── package.json
├── pnpm-workspace.yaml
├── vite.config.ts
└── wrangler.jsonc
```

Generated directories such as `proto` and `src/paraglide` are produced by the
frontend generation commands and should not be edited by hand.

### Frontend Commands

Run from `src/frontend` when working directly in the frontend:

```bash
pnpm install
pnpm dev
pnpm test
pnpm test:e2e # local frontend + SSH API tunnel + rollback-safe mutations
pnpm build
```

`just frontend-e2e` runs the same complete browser suite from the repository
root. See [`src/frontend/e2e/README.md`](src/frontend/e2e/README.md) for the
ignored local auth key/session configuration and SSH/MinIO rollback contract.
If API access is only available through an SSH tunnel from `aq`, use
`just e2e-aq` (or `just frontend-e2e-aq`).

You can also run `just e2e` as a shorthand alias.

### Как запускать e2e

Базовый путь:

```bash
just e2e
just e2e-aq

```
или ручной запуск:

```bash
just frontend-e2e-aq
```

или старый алиас:
```bash
just frontend-e2e
```

Порядок:

1. Подготовить `src/frontend/.env.e2e.local` из шаблона:
   `cp src/frontend/.env.e2e.local.template src/frontend/.env.e2e.local`.
2. Проверить локальный API/инфраструктуру и provision E2E principal.
3. Запустить `just e2e`.
4. suite сама делает rollback: завершает run, очищает run-owned MinIO/выгрузки и сессию.

Для ручной проверки latency-guard:

```bash
just api-latency-slo dev <fixture> http://127.0.0.1:7000 <region-id> "snapshot trade method"
```

Acceptance mode samples all 17 indicator lists (including each of the six
roadmap keys) 30 times after five warmups and reports server p50/p95/p99 with
the snapshot, filter shape, total, and ordered-ID attestation.

## Protobuf

Shared API contracts live under `src/protobuf/api`. Backend generation writes
Go code to `src/backend/internal/pb`; frontend generation writes TypeScript code
to `src/frontend/proto`.

```text
src/protobuf/
├── api/
│   ├── <domain>/v1/*.proto  # Domain service contracts
│   └── shared/v1/*.proto    # Shared API messages
├── buf.lock
├── buf.yaml
└── .protolint.yaml
```

After editing protobuf files, run:

```bash
just generate
just backend-lint
just frontend-type-check
```

## Production Docker Maintenance

Production Docker cleanup assets live in [`infra/production`](infra/production).
Install or refresh them on the production host from a trusted checkout:

```bash
infra/production/test-docker-cleanup.sh
infra/production/install-docker-cleanup.sh
```

The daily timer checks storage at 03:15 with a randomized delay. It deletes
nothing below 75% filesystem usage, considers only build cache and unreferenced
images older than 72 hours, and stops after usage reaches 65%. Running and
stopped container images, deployed Compose references, deployment recovery
metadata, explicit keep-file entries, aliases, and the latest three backend
releases are protected. Containers and volumes are never pruned.

Cleanup and backend deployment workflows share
`/run/lock/adalqarau-docker-maintenance.lock`. Automatic deletion remains
fail-closed until a deployment using the lock creates the readiness marker.
Each non-dry-run attempt writes correlated, timestamped before/after filesystem
byte counts and net reclaimed bytes to journald. Inspect dry-run output and
service history with:

```bash
sudo /usr/local/sbin/adalqarau-docker-cleanup --dry-run
systemctl list-timers adalqarau-docker-cleanup.timer
journalctl -u adalqarau-docker-cleanup.service
```

`--force-now` bypasses watermarks and the readiness marker and is reserved for
an explicitly authorized, supervised cleanup while the shared lock is held.
It still enforces the 72-hour age floor and all image protections.

## Verification

Use the narrowest useful check first, then broaden when a change affects shared
contracts, authentication, migrations, packaging, or release-sensitive paths.

```bash
just test      # backend tests + frontend type check
just lint      # backend, SQL, protobuf, and frontend linting
just build     # backend and frontend builds
just release   # generate, format, lint, and test
```

### Deploy flow (production)

`trunk` → release-please:

1. `git push origin trunk`
2. `gh run list --branch trunk --limit 5` → ждём PR из `release-please`
3. `gh pr list --state open --json number,title,headRefName,baseRefName,url`
4. merge релизных PR (frontend/backend), затем `gh run watch <run-id> --exit-status`
5. подтвердить прогон:
   - frontend: `release-frontend`
   - backend: `[backend] Docker Build`
