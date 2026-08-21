# AdalQarau

AdalQarau, or **Адал Қарау** ("honest view" in Kazakh), is a Kazakhstan
public procurement analysis system for corruption-risk detection, analyst
workflows, exports, and administration.

> **Source-available software:** noncommercial use is permitted under the
> [PolyForm Noncommercial License 1.0.0](LICENSE). Commercial use requires a
> [separate written license](COMMERCIAL_LICENSE.md) from the joint licensors.
>
> Risk indicators are analytical signals for further review. They are not proof
> of corruption, collusion, or any other legal violation.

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

Enter the pinned development environment with `nix develop` (or enable it with
`direnv allow`). The flake provides the Go, Node.js, protobuf, generation, SQLC,
and lint toolchain used by the repository commands.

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
server URL is printed by `pnpm dev`. User authentication is provided exclusively
through Google OAuth; AdalQarau does not expose username/password login.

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
pnpm type-check
pnpm lint
pnpm build
```

The repository intentionally keeps frontend verification to static analysis and
production builds. Automated unit tests are maintained for the backend only.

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

## Environments and deployment

AdalQarau has one deployed environment: production. The Compose file and active
operator tooling live in [`infra/production`](infra/production/README.md).
`src/backend/docker-compose.yaml` is only the local development stack.

The repository intentionally has a single backend deployment workflow. Detailed
production operation and cleanup notes are kept beside the infrastructure rather
than in this contributor quick start.

## Verification

Use the narrowest useful check first, then broaden when a change affects shared
contracts, authentication, migrations, packaging, or release-sensitive paths.

```bash
just test      # backend unit tests
just lint      # backend, SQL, protobuf, and frontend linting
just build     # backend and frontend builds
just release   # generate, format, lint, and test
```

## License

AdalQarau is source-available under the
[PolyForm Noncommercial License 1.0.0](LICENSE). Noncommercial research,
experimentation, education, and the organizational uses described by that
license are permitted. Commercial use requires a separate written agreement;
see [`COMMERCIAL_LICENSE.md`](COMMERCIAL_LICENSE.md).

The joint licensors and copyright registration details are listed in
[`NOTICE`](NOTICE).
