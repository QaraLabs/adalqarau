# DACA

> DACA — **Адал Қарау** (каз. "честный взгляд") — система анализа государственных закупок Республики Казахстан с функциями выявления коррупционных рисков.

## Репозиторий (монорепо)

```
daca/
├── src/backend/   # Go API, jobs, миграции, Docker Compose
└── src/frontend/  # Vue 3 SPA (Vite, Tailwind v4)
```

## Быстрый старт

### Требования

- Go 1.24+
- Node.js 24+
- pnpm
- Docker & Docker Compose
- just (опционально, для общего запуска команд)

### Локальный запуск

Backend (Docker Compose):

```bash
cd src/backend
cp .env.example .env
docker compose up -d --build
```

Frontend:

```bash
cd src/frontend
pnpm install
pnpm dev
```

### Общие команды (из корня репозитория)

```bash
just --list
just generate
just lint
just format
just build
just test
just release
```

Backend/Frontend отдельно:

```bash
just backend-build
just backend-test
just frontend-dev
just frontend-build
```

## Backend

Contract analysis and fraud detection system for Kazakhstan government procurement data.

### Технологии

| Component     | Technology                              |
| ------------- | --------------------------------------- |
| Language      | Go 1.24.4                               |
| API           | gRPC + Vanguard                         |
| Database      | PostgreSQL (pgx)                        |
| Cache         | Valkey (Redis-compatible)               |
| Storage       | MinIO (S3-compatible)                   |
| Secrets       | HashiCorp Vault                         |
| Notifications | Telegram Bot API                        |
| Scheduler     | gocron/v2                               |

### Local Docker Compose

```bash
cd src/backend
docker compose up -d --build
```

API is exposed on `http://localhost:7000`, Swagger UI on `http://localhost:7003`, configurable in `.env`.

### Backend commands (monorepo)

| Command                 | Description                               |
| ----------------------- | ----------------------------------------- |
| `just backend-generate` | Regenerate protobufs and config           |
| `just backend-build`    | Build local binaries into `bin/`          |
| `just backend-test`     | Run tests with coverage output            |
| `just backend-test-race`| Run tests with race detector              |
| `just backend-lint`     | Run Go, SQL, and protobuf linters         |
| `just backend-format`   | Format code and tidy modules              |

### Environment Variables (core)

| Variable         | Required | Description                                              |
| ---------------- | -------- | -------------------------------------------------------- |
| `ENVIRONMENT`    | yes      | Runtime mode (`production` or `test`)                    |
| `CONFIG_PATH`    | no       | Override config file path (default `config/config.yaml`) |
| `MIGRATION_PATH` | no       | Override migrations path (default `./migrations`)        |
| `BUILD_HASH`     | no       | Build metadata injected into the binary                  |

Database:

| Variable      | Required | Description                                        |
| ------------- | -------- | -------------------------------------------------- |
| `DB_USER`     | yes      | PostgreSQL username                                |
| `DB_PASSWORD` | yes      | PostgreSQL password                                |
| `DB_NAME`     | yes      | Database name                                      |
| `DB_HOST`     | yes      | Database host (use `localhost` for local binaries) |
| `DB_PORT`     | yes      | Database port (default 5432)                       |

MinIO:

| Variable              | Required            | Description                                  |
| --------------------- | ------------------- | -------------------------------------------- |
| `MINIO_BUCKET`        | yes                 | Bucket name for exports                      |
| `MINIO_ENDPOINT`      | yes                 | MinIO endpoint (default `http://minio:9000`) |
| `MINIO_ACCESS`        | yes                 | Access key                                   |
| `MINIO_SECRET`        | yes                 | Secret key                                   |
| `MINIO_PUBLIC_URL`    | yes                 | Public URL for download links                |
| `MINIO_ROOT_USER`     | required for Docker | Root user for MinIO container                |
| `MINIO_ROOT_PASSWORD` | required for Docker | Root password for MinIO container            |

### Project Structure (backend)

```
src/backend/
├── api/                    # Protocol Buffer definitions and Swagger output
├── cmd/
│   ├── api/                # Connect API server
│   └── cronjobs/           # Background job processors
├── config/                 # Config schema and config.yaml template
├── internal/
│   ├── app/                # RPC implementations
│   ├── service/            # Business logic layer
│   ├── repository/         # Data access layer
│   ├── model/              # Domain models
│   ├── adapter/            # External service adapters
│   ├── middleware/         # HTTP/Connect middleware
│   ├── pb/                 # Generated protobuf/Connect code
│   └── tools/              # Utilities
├── migrations/             # SQL migrations (goose)
├── scripts/                # Code generation helpers
└── docker-compose.yaml     # Local stack (API, jobs, storage)
```

## Frontend

This is the frontend for DACA, built with Vue 3 and Vite. It uses a feature-sliced
structure (app/pages/widgets/features/entities/shared), Tailwind CSS v4, Pinia for
state, and TanStack Vue Query for server data.

### Quick start

```bash
cd src/frontend
pnpm install
pnpm dev
```

### Frontend commands (monorepo)

| Command               | Description                     |
| --------------------- | ------------------------------- |
| `just frontend-dev`   | Start Vite dev server           |
| `just frontend-build` | Type-check + production build   |
| `just frontend-lint`  | Run oxlint + eslint             |
| `just frontend-format`| Prettier formatting             |
| `just frontend-openapi` | Generate API types from backend |

### Environment and configuration

- `VITE_SERVER_URL` (optional): Overrides API base URL.
  - Default: `https://api.daca.kz/`
  - Set in `.env` or your shell environment.

### Project structure (frontend)

- `src/app` - App shell and top-level composition.
  - `App.vue` wires auth redirects, global UI (toasts/devtools), and router view.
  - `router/index.ts` defines routes and auth guards.
  - `layouts/` contains layout shells (dashboard).
- `src/pages` - Route-level pages (Home, Indicators, Unloads, etc).
- `src/widgets` - Page sections/layout widgets (header, sidebar, footer).
- `src/features` - User flows and interactive features (login, filters, tools).
- `src/entities` - Domain-level UI pieces (indicator, contract, unload).
- `src/shared` - Reusable UI, utilities, assets, and infra:
  - `api/` - OpenAPI client, models, and schema.
  - `ui/` - Shared UI components (shadcn-vue/reka-ui based).
  - `lib/` - Utilities (formatters, dates, bindings, query client, posthog).
  - `stores/` - Pinia stores (`user`, `settings`).
  - `assets/` - Base Tailwind theme and global styles.

## Документация

- **[📋 Implementation Plan](Plan.md)** - Complete v2.0 roadmap with phases and tasks

---

_Last Updated: February 7, 2026_
