# DACA

Contract analysis and fraud detection system for Kazakhstan government procurement data.

## Overview

DACA API provides comprehensive tools for identifying suspicious contract modifications, supplier relationships, and anti-dumping violations in government procurement.

### Live Environment

| Service    | URL                                        |
| ---------- | ------------------------------------------ |
| API        | [api.daca.kz](https://api.daca.kz)         |
| Swagger    | [swagger.daca.kz](https://swagger.daca.kz) |
| S3 Storage | [s3.daca.kz](https://s3.daca.kz)           |

### Key Features

- **Contract Sum Increase** - Diff analysis for contract amendments and sum increases
- **Contract Fragmentation** - Detects split procurements and suspicious partitioning
- **Dumping Detection** - Super and minimal dumping indicators
- **Accelerated Payments** - Early payment anomalies and problematic contracts
- **Anomalous Prices** - ENSTRU-based outlier pricing detection
- **Partnership Intensity** - Customer-supplier relationship patterns
- **Joint Bidders** - Frequent co-bidding pattern detection
- **Company Indicators** - Aggregated indicator history and summaries per company
- **Dashboards** - Analytics endpoints for market stats and trends
- **Excel Export** - Asynchronous exports with Telegram notifications
- **Authentication** - JWT auth with RBAC and regional restrictions

### Technology Stack

| Component     | Technology                                                   |
| ------------- | ------------------------------------------------------------ |
| Language      | Go 1.24.4                                                    |
| API           | gRPC + Vanguard                                              |
| Database      | PostgreSQL (pgx)                                             |
| Cache         | Valkey (Redis-compatible)                                    |
| Storage       | MinIO (S3-compatible)                                        |
| Secrets       | HashiCorp Vault                                              |
| Notifications | Telegram Bot API                                             |
| Scheduler     | gocron/v2                                                    |
| Monitoring    | Prometheus, Loki, Promtail, Grafana, cAdvisor, node-exporter |

## Quick Start

### Prerequisites

- Go 1.24.4+
- Docker & Docker Compose
- Make

### Setup

```bash
git clone https://github.com/DACA-Project/daca-api
cd daca-api

make setup              # Install dependencies and tools
cp .env.example .env
# Edit .env with your credentials

make generate           # Regenerate protobuf, OpenAPI, and config (optional if unchanged)
make build              # Build local binaries into ./bin
```

### Local Docker Compose

```bash
docker compose up -d --build
```

API is exposed on `http://localhost:7000`, Swagger UI on `http://localhost:7003`, and Grafana on `http://localhost:3000`, configurable in `.env`.

### Essential Commands

| Command          | Description                               |
| ---------------- | ----------------------------------------- |
| `make setup`     | Install tools and Go dependencies         |
| `make generate`  | Regenerate protobufs, OpenAPI, and config |
| `make build`     | Build local binaries into `bin/`          |
| `make test`      | Run tests with coverage output            |
| `make test-race` | Run tests with race detector              |
| `make lint`      | Run Go, SQL, and protobuf linters         |
| `make format`    | Format code and tidy modules              |
| `make up`        | Start Docker Compose services             |
| `make down`      | Stop Docker Compose services              |
| `make logs`      | Tail Docker Compose logs                  |
| `make release`   | Run generate, format, lint, and test      |

## Deployment

Deployments are driven by GitHub Actions:

- `.github/workflows/ci-pipeline.yaml` runs lint and tests on pushes/PRs to `main`, then triggers deployment.
- `.github/workflows/deploy.yaml` runs on a self-hosted runner and rebuilds only the application containers.

For a manual server deploy, prepare `.env` on the host and run:

```bash
docker compose up -d --build --force-recreate api jobs telegram-bot swagger
```

Infrastructure services (PostgreSQL, MinIO, Vault, Valkey, monitoring) are defined in `docker-compose.yaml` and are expected to persist across deploys.

## Architecture

```
┌─────────────────┐     ┌─────────────────────┐     ┌─────────────────┐
│   Web Client    │────▶│  Connect API Server │────▶│   PostgreSQL    │
└─────────────────┘     │ (gRPC/REST + /health)    └─────────────────┘
                        └─────────────┬─────────┘              │
                                      │                        │
                                      ▼                        ▼
                               ┌─────────────┐          ┌─────────────┐
                               │ Background  │          │   MinIO     │
                               │   Jobs      │          └─────────────┘
                               └─────────────┘
                                      │
                                      ▼
                               ┌─────────────┐
                               │ Telegram Bot│
                               └─────────────┘

                 ┌─────────────┐   ┌─────────────┐   ┌─────────────────┐
                 │   Valkey    │   │    Vault    │   │ Monitoring Stack│
                 └─────────────┘   └─────────────┘   │ (Prom/Loki/Graf)│
                                                     └─────────────────┘
```

Monitoring components are configured in `monitoring/` and started via `docker-compose.yaml`.

### Project Structure

```
daca-api/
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
│   ├── adapter/            # External service adapters (GosZakup, S3, etc.)
│   ├── middleware/         # HTTP/Connect middleware
│   ├── pb/                 # Generated protobuf/Connect code
│   └── tools/              # Utilities
├── migrations/             # SQL migrations (goose)
├── monitoring/             # Prometheus/Loki/Promtail/Grafana configs
├── scripts/                # Code generation helpers
└── docker-compose.yaml     # Local stack (API, jobs, storage, monitoring)
```

## API Services

### Authentication (`/v1/auth`)

| Endpoint                     | Method | Description                 |
| ---------------------------- | ------ | --------------------------- |
| `/login`                     | POST   | Authenticate user           |
| `/refresh`                   | POST   | Refresh JWT tokens          |
| `/validate`                  | POST   | Validate access token       |
| `/register`                  | POST   | Create new user (admin)     |
| `/users`                     | GET    | List users (admin)          |
| `/users/search`              | GET    | Search users (admin)        |
| `/users/{username}`          | DELETE | Delete user (admin)         |
| `/users/{username}/roles`    | PUT    | Update roles (admin)        |
| `/users/{username}/regions`  | PUT    | Update regions (admin)      |
| `/users/{username}/password` | PUT    | Admin password reset        |
| `/users/{username}/name`     | PUT    | Update display name (admin) |
| `/change-password`           | PUT    | Change own password         |

### Admin (`/v1/admin`)

| Endpoint        | Method | Description               |
| --------------- | ------ | ------------------------- |
| `/tables/stats` | GET    | Database table statistics |
| `/user-actions` | GET    | Recent user activity      |

### Home Dashboard (`/v1/home`)

| Endpoint              | Method | Description                      |
| --------------------- | ------ | -------------------------------- |
| `/indicators-summary` | GET    | Summary counts across indicators |
| `/my-tasks`           | GET    | Current user's tasks             |
| `/my-activity`        | GET    | Current user's recent actions    |
| `/recent-decisions`   | GET    | Recent indicator decisions       |
| `/all-tasks`          | GET    | All tasks (admin)                |
| `/team-activity`      | GET    | Team activity summary            |

### Contract Analysis and Indicators

| Service                | Query                             | Years                                  | Trade Methods                                       | Update                                   |
| ---------------------- | --------------------------------- | -------------------------------------- | --------------------------------------------------- | ---------------------------------------- |
| Contract Sum Increase  | `POST /v1/contract_sum_increase`  | `GET /v1/contract_sum_increase/years`  | `GET /v1/contract_sum_increase/fakt_trade_methods`  | `POST /v1/contract_sum_increase/update`  |
| Contract Fragmentation | `POST /v1/contract_fragmentation` | `GET /v1/contract_fragmentation/years` | `GET /v1/contract_fragmentation/fakt_trade_methods` | `POST /v1/contract_fragmentation/update` |
| Accelerated Payments   | `POST /v1/accelerated_payments`   | `GET /v1/accelerated_payments/years`   | `GET /v1/accelerated_payments/fakt_trade_methods`   | `POST /v1/accelerated_payments/update`   |
| Super Dumping          | `POST /v1/super_dumping`          | `GET /v1/super_dumping/years`          | `GET /v1/super_dumping/fakt_trade_methods`          | `POST /v1/super_dumping/update`          |
| Minimal Dumping        | `POST /v1/minimal_dumping`        | `GET /v1/minimal_dumping/years`        | `GET /v1/minimal_dumping/fakt_trade_methods`        | `POST /v1/minimal_dumping/update`        |
| Anomalous Prices       | `POST /v1/anomalous_prices`       | `GET /v1/anomalous_prices/years`       | -                                                   | `POST /v1/anomalous_prices/update`       |
| Partnership Intensity  | `POST /v1/partnership_intensity`  | -                                      | -                                                   | `POST /v1/partnership_intensity/update`  |
| Joint Bidders          | `POST /v1/joint_bidders`          | `GET /v1/joint_bidders/years`          | -                                                   | `POST /v1/joint_bidders/update`          |

Contract sum increase also supports bulk lookups via `GET /v1/contract_sum_increase/root_contract_ids`.

### Company Indicators (`/v1/company_indicators`)

| Endpoint         | Method | Description                             |
| ---------------- | ------ | --------------------------------------- |
| `/{bin}`         | GET    | All indicator appearances for a company |
| `/{bin}/summary` | GET    | Summary counts by indicator type        |

**Company Roles:**

- `CUSTOMER` - Company acts as buyer
- `SUPPLIER` - Company acts as seller
- `TENDER_PARTICIPANT` - Company participates in tenders (joint bidders)

**Filtering Options:**

- Filter by indicator status and hidden state
- Summary counts respect applied filters

### Visualization (`/v1/visualization`)

| Endpoint                         | Method | Description                           |
| -------------------------------- | ------ | ------------------------------------- |
| `/market-stats`                  | GET    | Market statistics summary             |
| `/tender-competition`            | GET    | Tender competition metrics            |
| `/tender-distribution`           | GET    | Distribution by tender type           |
| `/indicators-by-region`          | GET    | Indicator counts by region            |
| `/indicators-by-year`            | GET    | Indicator counts by year              |
| `/regional-trends`               | GET    | Regional trends over time             |
| `/procurement-by-trade-method`   | GET    | Procurement by trade method           |
| `/high-risk-cobidders`           | GET    | High-risk cobidder clusters           |
| `/indicator-status-distribution` | GET    | Status distribution across indicators |

### Excel Export (`/v1/unload`)

| Endpoint                | Method | Description              |
| ----------------------- | ------ | ------------------------ |
| `/{login}`              | GET    | List exports for a user  |
| `/all`                  | GET    | List all exports (admin) |
| `/`                     | POST   | Create export request    |
| `/download/{unload_id}` | GET    | Download export file     |
| `/{unload_id}/cancel`   | POST   | Cancel export request    |

### Telegram Integration (`/v1/telegram`)

| Endpoint        | Method | Description                    |
| --------------- | ------ | ------------------------------ |
| `/auth/connect` | POST   | Link Telegram account via code |

Additional HTTP endpoints: `GET /health` for readiness and `GET /short_hash` for build metadata.

## Usage

REST endpoints are served from `http://localhost:7000` (Docker Compose defaults). Swagger UI uses the generated OpenAPI spec at `http://localhost:7003`.

```bash
# Login
curl -s http://localhost:7000/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"username":"admin","password":"your_password"}'

# Query contract sum increases (requires Bearer token)
curl -s http://localhost:7000/v1/contract_sum_increase \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer ${TOKEN}" \
  -d '{"pagination":{"page":1,"limit":20}}'

# Health check
curl -s http://localhost:7000/health
```

## Background Jobs

Job schedules are defined in `config/config.yaml` (6-field cron with seconds). Thresholds and tunables can also be stored in the `service_config` table.

| Job                                 | Schedule                           | Description                     |
| ----------------------------------- | ---------------------------------- | ------------------------------- |
| `process_contract_diff`             | Night window (`0 2 20 * * *`)      | Contract sum increase analysis  |
| `process_contract_fragmentation`    | Night window (`0 6 20 * * *`)      | Contract fragmentation analysis |
| `process_pairs`                     | Night window (`0 10 20 * * *`)     | Partnership intensity analysis  |
| `process_frequent_cobidders`        | Night window (`0 14 20 * * *`)     | Joint bidder analysis           |
| `process_problematic_contracts`     | Night window (`0 18 20 * * *`)     | Accelerated payments analysis   |
| `process_dumping_contracts`         | Night window (`0 22 20 * * *`)     | Super dumping analysis          |
| `process_minimal_dumping_contracts` | Night window (`0 26 20 * * *`)     | Minimal dumping analysis        |
| `collect_enstru_prices`             | Night window (`0 */5 20-23 * * *`) | ENSTRU price collection         |
| `process_anomalous_prices`          | Night window (`0 30 20 * * *`)     | Anomalous price detection       |
| `process_unload_requests`           | Every minute (`0 */1 * * * *`)     | Excel export processing         |
| `process_analytics`                 | Night window (`0 0 23 * * *`)      | Refresh analytics caches        |

Standalone commands:
`cmd/sync_contracts` (continuous contract sync) and `cmd/telegram_bot` (Telegram notification bot).

## Development

### Workflow

```bash
make format         # Format code
make lint           # Run linters
make test           # Run tests
make test-race      # Run tests with race detector
make release        # Generate, format, lint, test
```

### Adding New Services

1. Create proto definition: `api/<service>/v1/<service>.proto`
2. Generate code: `make generate`
3. Implement service: `internal/app/<service>/`
4. Add repository and business logic: `internal/repository/<service>/`, `internal/service/<service>/`
5. Register dependencies in `cmd/api/internal/setup.go`
6. Register handlers in `cmd/api/internal/connect.go` (vanguard, health, reflection)

### Database Migrations

```bash
# Create migration
touch migrations/$(date +%Y%m%d%H%M%S)_description.sql

# Validate SQL (via squawk)
make lint

# Applied automatically on startup (MIGRATION_PATH can override)
```

### Logger Usage

Always use the project logger:

```go
import "github.com/DACA-Project/daca-api/internal/tools/logger"

func Example(ctx context.Context) {
    logger.Info(ctx, "Processing", "key", value)
    logger.Error(ctx, "Failed", logger.WithError(err))
}
```

## Database Schema

Schema is managed by Goose migrations in `migrations/`.

### Core Tables (examples)

| Table                 | Description                   |
| --------------------- | ----------------------------- |
| `contracts`           | Main contract data            |
| `contract_plans`      | Contract plan line items      |
| `contract_payments`   | Payment schedule/history      |
| `acts`                | Contract execution records    |
| `company`             | Company reference data        |
| `tender_participants` | Tender participant data       |
| `users`               | User accounts and roles       |
| `service_config`      | Dynamic thresholds and config |

### Indicator Tables (examples)

| Table                                | Description                       |
| ------------------------------------ | --------------------------------- |
| `contract_diffs`                     | Contract sum increase analysis    |
| `problematic_contracts`              | Accelerated payments indicators   |
| `dumping_contracts`                  | Super dumping violations          |
| `minimal_dumping_contracts`          | Minimal dumping indicators        |
| `frequent_cobidders`                 | Joint bidder indicators           |
| `anomalous_prices`                   | Price anomalies                   |
| `indicators.contract_fragmentation`  | Contract fragmentation indicators |
| `partnerships.partnership_intensity` | Partnership intensity indicators  |

### Analytics and Ops Tables (examples)

| Table             | Description             |
| ----------------- | ----------------------- |
| `unload_requests` | Export job queue        |
| `cron_info`       | Cron job metadata       |
| `job_failures`    | Job failure tracking    |
| `job_telemetry`   | Job telemetry data      |
| `analytics_*`     | Cached dashboard tables |

## Environment Configuration

Configuration is loaded from `.env` (via `godotenv`) and merged into `config/config.yaml` (default path). You can override with `CONFIG_PATH`. Job schedules and tunables are stored in `config/config.yaml`, with additional dynamic thresholds in the `service_config` table.

### Port Configuration

| Service       | Port |
| ------------- | ---- |
| PostgreSQL    | 5432 |
| MinIO API     | 9000 |
| MinIO Console | 9001 |
| Vault         | 8200 |
| Valkey        | 6379 |
| API Server    | 7000 |
| Swagger UI    | 7003 |
| Grafana       | 3000 |

### Environment Variables

#### Core

| Variable         | Required | Description                                              |
| ---------------- | -------- | -------------------------------------------------------- |
| `ENVIRONMENT`    | yes      | Runtime mode (`production` or `test`)                    |
| `CONFIG_PATH`    | no       | Override config file path (default `config/config.yaml`) |
| `MIGRATION_PATH` | no       | Override migrations path (default `./migrations`)        |
| `BUILD_HASH`     | no       | Build metadata injected into the binary                  |

#### GosZakup

| Variable      | Required | Description                                                   |
| ------------- | -------- | ------------------------------------------------------------- |
| `GZ_BASE_URL` | yes      | GosZakup API base URL (default `https://ows.goszakup.gov.kz`) |
| `GZ_TOKEN`    | yes      | GosZakup API token for sync jobs                              |

#### Authentication

| Variable       | Required | Description                   |
| -------------- | -------- | ----------------------------- |
| `JWT_AUTH_KEY` | yes      | Secret for signing JWT tokens |

#### Database (PostgreSQL)

| Variable      | Required | Description                                        |
| ------------- | -------- | -------------------------------------------------- |
| `DB_USER`     | yes      | PostgreSQL username                                |
| `DB_PASSWORD` | yes      | PostgreSQL password                                |
| `DB_NAME`     | yes      | Database name                                      |
| `DB_HOST`     | yes      | Database host (use `localhost` for local binaries) |
| `DB_PORT`     | yes      | Database port (default 5432)                       |

#### MinIO (S3)

| Variable              | Required            | Description                                  |
| --------------------- | ------------------- | -------------------------------------------- |
| `MINIO_BUCKET`        | yes                 | Bucket name for exports                      |
| `MINIO_ENDPOINT`      | yes                 | MinIO endpoint (default `http://minio:9000`) |
| `MINIO_ACCESS`        | yes                 | Access key                                   |
| `MINIO_SECRET`        | yes                 | Secret key                                   |
| `MINIO_PUBLIC_URL`    | yes                 | Public URL for download links                |
| `MINIO_ROOT_USER`     | required for Docker | Root user for MinIO container                |
| `MINIO_ROOT_PASSWORD` | required for Docker | Root password for MinIO container            |

#### Vault

| Variable      | Required                      | Description                             |
| ------------- | ----------------------------- | --------------------------------------- |
| `VAULT_ADDR`  | required for Telegram linking | Vault URL (default `http://vault:8200`) |
| `VAULT_TOKEN` | required for Telegram linking | Vault token for code storage            |

#### Valkey (Redis-compatible)

| Variable          | Required            | Description                            |
| ----------------- | ------------------- | -------------------------------------- |
| `VALKEY_ADDR`     | yes                 | Valkey address (default `valkey:6379`) |
| `VALKEY_PASSWORD` | yes                 | Valkey password                        |
| `VALKEY_PORT`     | required for Docker | Exposed Valkey port (default 6379)     |

#### Telegram

| Variable                      | Required                   | Description                                         |
| ----------------------------- | -------------------------- | --------------------------------------------------- |
| `TELEGRAM_BOT_TOKEN`          | required for notifications | Bot token                                           |
| `TELEGRAM_CHAT_ID`            | required for notifications | Target chat ID                                      |
| `TELEGRAM_TOPIC_ERRORS`       | no                         | Topic ID for error notifications (0 disables)       |
| `TELEGRAM_TOPIC_UNLOADS`      | no                         | Topic ID for export notifications (0 disables)      |
| `TELEGRAM_TOPIC_USER_ACTIONS` | no                         | Topic ID for user action notifications (0 disables) |

#### Docker Compose and Monitoring

| Variable               | Required | Description                       |
| ---------------------- | -------- | --------------------------------- |
| `COMPOSE_PROJECT_NAME` | no       | Docker Compose project name       |
| `IMAGE_TAG`            | no       | Image tag (when building/pulling) |
| `DB_PORT_EXTERNAL`     | no       | Exposed PostgreSQL port           |
| `MINIO_PORT_API`       | no       | Exposed MinIO API port            |
| `MINIO_PORT_CONSOLE`   | no       | Exposed MinIO console port        |
| `VAULT_PORT`           | no       | Exposed Vault port                |
| `API_PORT`             | no       | Exposed API port                  |
| `SWAGGER_PORT`         | no       | Exposed Swagger port              |
| `GRAFANA_PORT`         | no       | Exposed Grafana port              |
| `GRAFANA_USER`         | no       | Grafana admin user                |
| `GRAFANA_PASSWORD`     | no       | Grafana admin password            |

## Security

### Authentication

- JWT tokens (1h access, 1 week refresh)
- bcrypt password hashing
- Role-based access control (USER, ADMIN, VIEWER)
- Regional access restrictions

### Data Protection

- Protocol Buffer validation (protoc-gen-validate)
- Token revocation and caching backed by Valkey

## Testing

```bash
# Run all tests (writes coverage/coverage.out and coverage/coverage.html)
make test

# Run with race detection
make test-race
```

## CI/CD

### GitHub Actions Workflows

| Workflow           | Trigger             | Description                                 |
| ------------------ | ------------------- | ------------------------------------------- |
| `ci-pipeline.yaml` | Push to `main`, PRs | Lint and test pipeline, triggers deployment |
| `deploy.yaml`      | Called from CI      | Self-hosted deployment via Docker Compose   |

## Troubleshooting

### Common Issues

**Port conflict:**

```bash
sudo lsof -i :7000
make down
```

**Missing or invalid `.env`:**

```bash
cp .env.example .env
# Update required values (DB, Valkey, MinIO, JWT, GZ_TOKEN)
```

**Database connection failures:**

```bash
docker compose ps | grep db
# If running binaries locally, DB_HOST should be localhost
```

**Valkey authentication errors:**

```bash
# Ensure VALKEY_PASSWORD is set and matches the container
# Then restart the stack
make down
make up
```

**Swagger UI shows stale schema:**

```bash
make generate
docker compose up -d --build swagger
```

**Linters or code generation failing:**

```bash
make setup
make generate
```

**Telegram notifications not delivered:**

```bash
docker compose logs -f telegram-bot
# Verify TELEGRAM_BOT_TOKEN and TELEGRAM_CHAT_ID
```

**GosZakup sync jobs failing:**

```bash
docker compose logs -f jobs
# Verify GZ_TOKEN and GZ_BASE_URL
```

## Contributing

### Git Workflow

```bash
# Create feature branch
git checkout main && git pull
git checkout -b feature/description

# Make changes
git commit -am "feat: description"

# Run checks locally
make release

# Push and create PR
git push origin feature/description
gh pr create --base main

# After merge to main, auto-deploys to production (api.daca.kz)
# Then merge release-please PR
```

### Code Standards

- Follow effective Go practices
- Maintain >80% test coverage
- Use protocol buffer best practices
- Document public APIs

---

_Last Updated: January 30, 2026_ | _Go 1.24.4_ | _ConnectRPC + Vanguard_
