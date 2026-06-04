# AdalQarau

> AdalQarau — **Адал Қарау** (каз. "честный взгляд") — система анализа государственных закупок Республики Казахстан с функциями выявления коррупционных рисков.

## Репозиторий (монорепо)

```
adalqarau/
├── src/backend/         # Go backend, jobs, migrations, Docker Compose
├── src/protobuf/        # Shared protobuf contracts
└── src/frontend/        # React 19 + TanStack Start frontend
```

## Быстрый старт

### Требования

- Go 1.24+
- Node.js 25+
- pnpm 11+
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
| API           | Connect RPC / gRPC                      |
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

API is exposed on `http://localhost:7000`, configurable in `.env`.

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
├── cmd/
│   ├── api/                # Connect API server
│   └── hatchet_worker/     # Hatchet worker for scheduled jobs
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

The frontend lives in `src/frontend`, built on React 19 + TanStack Start with
ConnectRPC-generated clients.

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
| `just frontend-build` | Build active React frontend     |
| `just frontend-lint`  | Run frontend linting            |
| `just frontend-format`| Run frontend formatting         |
| `just frontend-generate` | Generate Connect client types |

### Project structure (frontend)

- `src/routes` - Route tree and page-level screens.
- `src/components` - Reusable UI and feature components.
- `src/shared/api` - Connect transports and API wrappers.
- `src/gen` - Generated protobuf/Connect client types.
- `src/lib` - Shared utilities.
- `src/hooks` - Shared React hooks.


---

_Last Updated: February 7, 2026_
