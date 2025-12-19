# DACA API

Contract analysis and fraud detection system for Kazakhstan government procurement data.

## Overview

DACA API provides comprehensive tools for identifying suspicious contract modifications, supplier relationships, and anti-dumping violations in government procurement.

### Key Features

- **Contract Analysis** - Diff analysis for contract modifications and amendments
- **Fraud Detection** - Anti-dumping and problematic contract identification
- **Supplier Analytics** - Customer-supplier relationship pattern detection
- **Data Export** - Excel export with Telegram notifications
- **Authentication** - JWT-based auth with role-based access control

### Technology Stack

| Component | Technology |
|-----------|------------|
| Language | Go 1.24.4 |
| API | gRPC + gRPC-Gateway |
| Database | PostgreSQL (pgx) |
| Storage | MinIO (S3-compatible) |
| Secrets | HashiCorp Vault |
| Notifications | Telegram Bot API |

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
cp .env.example.prod .env
# Edit .env with your credentials

make generate           # Generate protobuf code
make build              # Build binaries
make test               # Run tests
```

### Deployment

```bash
# Production (ports: 5432, 9000-9001, 8200, 7000, 7003)
make deploy-databases   # PostgreSQL, MinIO, Vault
make deploy             # API and background jobs

# Test environment (ports: 6432, 9100-9101, 8300, 7100, 7103)
make deploy-test
```

### Essential Commands

| Command | Description |
|---------|-------------|
| `make setup` | Complete project setup |
| `make generate` | Generate protobuf code |
| `make build` | Build all binaries |
| `make test` | Run tests with coverage |
| `make lint` | Run all linters |
| `make format` | Format code |
| `make deploy` | Deploy production |
| `make deploy-test` | Deploy test environment |

## Architecture

```
┌─────────────────┐     ┌─────────────────┐     ┌─────────────────┐
│   Web Client    │────▶│   API Server    │────▶│   PostgreSQL    │
└─────────────────┘     │   (gRPC/REST)   │     └─────────────────┘
                        └─────────────────┘              │
┌─────────────────┐              │               ┌───────┴───────┐
│  Telegram Bot   │──────────────┤               │               │
└─────────────────┘              ▼               ▼               ▼
                        ┌─────────────────┐  ┌───────┐    ┌─────────┐
                        │ Background Jobs │  │ MinIO │    │  Vault  │
                        └─────────────────┘  └───────┘    └─────────┘
```

### Project Structure

```
daca-api/
├── api/                    # Protocol Buffer definitions
├── cmd/
│   ├── api/                # Main API server
│   └── cronjobs/           # Background job processors
├── internal/
│   ├── app/                # gRPC service implementations
│   ├── service/            # Business logic layer
│   ├── repository/         # Data access layer
│   ├── model/              # Domain models
│   ├── middleware/         # HTTP/gRPC middleware
│   ├── adapter/            # External service adapters
│   ├── pb/                 # Generated protobuf code
│   └── tools/              # Utilities
├── migrations/             # SQL migrations (goose)
└── docker-compose.*.yaml   # Container orchestration
```

## API Services

### Authentication (`/v1/auth`)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/login` | POST | Authenticate user |
| `/refresh` | POST | Refresh JWT tokens |
| `/validate` | POST | Validate access token |
| `/register` | POST | Create new user (admin) |

### Contract Analysis

| Service | Endpoint | Description |
|---------|----------|-------------|
| Contract Diff | `/v1/contract_diffs` | Contract modification analysis |
| Customer-Supplier | `/v1/customer_supplier_pairs` | Relationship analysis |
| Dumping Contracts | `/v1/dumping_contracts` | Anti-dumping violations |
| Minimal Dumping | `/v1/minimal_dumping_contracts` | Fast dumping analysis |
| Problematic | `/v1/problematic_contracts` | Contract issue detection |

### Company Indicators (`/v1/company_indicators`)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/{bin}` | GET | All indicator appearances for a company |
| `/{bin}/summary` | GET | Summary counts by indicator type |

**Company Roles:**
- `CUSTOMER` - Company acts as buyer
- `SUPPLIER` - Company acts as seller
- `TENDER_PARTICIPANT` - Company participates in tender (for frequent cobidders analysis)

**Filtering Options:**
- Filter by indicator status and hidden state
- Summary counts respect applied filters

### Excel Export (`/v1/unload_excel`)

| Endpoint | Method | Description |
|----------|--------|-------------|
| `/create` | POST | Create export request |
| `/list` | POST | List user exports |
| `/download` | GET | Download export file |

### Background Jobs

| Job | Description |
|-----|-------------|
| `collect_enstru_prices` | Collects ENSTRU price data with resumable offset persistence |
| `telegram_bot` | Processes Telegram notifications for exports |
| `data_sync` | Synchronizes procurement data from external sources |

## Development

### Workflow

```bash
make format         # Format code
make lint           # Run linters
make test           # Run tests
make prepare-release # Full validation pipeline
```

### Adding New Services

1. Create proto definition: `api/new_service/v1/new_service.proto`
2. Generate code: `make generate`
3. Implement service: `internal/app/new_service/`
4. Add repository: `internal/repository/new_service/`
5. Register in gRPC server: `cmd/api/internal/grpc.go`

### Database Migrations

```bash
# Create migration
touch migrations/$(date +%Y%m%d%H%M%S)_description.sql

# Validate
make lint-migrations

# Applied automatically on startup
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

### Core Tables

| Table | Description |
|-------|-------------|
| `contracts` | Main contract data |
| `acts` | Contract execution records |
| `payment` | Payment schedule and history |
| `company` | Company information |

### Analysis Tables

| Table | Description |
|-------|-------------|
| `contract_diffs` | Modification analysis results |
| `customer_supplier_pairs` | Relationship analysis |
| `dumping_contracts` | Anti-dumping violations |
| `minimal_dumping_contracts` | Lightweight dumping analysis |
| `problematic_contracts` | Contract issue tracking |

### System Tables

| Table | Description |
|-------|-------------|
| `users` | User accounts with RBAC |
| `unload_requests` | Export job queue |
| `regions` | Geographic access control |

## Environment Configuration

### Port Configuration

| Service | Production | Test |
|---------|------------|------|
| PostgreSQL | 5432 | 6432 |
| MinIO API | 9000 | 9100 |
| MinIO Console | 9001 | 9101 |
| Vault | 8200 | 8300 |
| API Server | 7000 | 7100 |
| Swagger UI | 7003 | 7103 |

### Environment Variables

```bash
# Database
DB_USER=daca-admin
DB_PASSWORD=your_password
DB_NAME=daca
DB_HOST=localhost
DB_PORT=5432

# MinIO
MINIO_BUCKET=dacadb
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS=your_access_key
MINIO_SECRET=your_secret_key

# Authentication
JWT_AUTH_KEY="your_jwt_secret"

# Telegram
TELEGRAM_BOT_TOKEN=your_bot_token

# Vault
VAULT_ADDR=http://vault:8200
VAULT_TOKEN=root
```

## Security

### Authentication

- JWT tokens (1h access, 1 week refresh)
- bcrypt password hashing
- Role-based access control (USER, ADMIN, VIEWER)
- Regional data isolation

### Data Protection

- Protocol Buffer validation (protoc-gen-validate)
- SQL injection prevention via prepared statements
- TLS for external communication

## Testing

```bash
# Run all tests
make test

# Run specific package
go test ./internal/service/auth/...

# Run with race detection
go test -race ./...

# Generate coverage report
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

## CI/CD

### GitHub Actions Workflows

| Workflow | Trigger | Description |
|----------|---------|-------------|
| `ci-pipeline.yaml` | Push to main, PRs | Main CI/CD pipeline |
| `auto-deploy.yaml` | Push to main | Automatic deployment |
| `manual-deploy.yaml` | Manual | Deploy with tag selection |
| `rollback.yaml` | Manual | Emergency rollback |

### Quality Gates

- All linters pass (Go, protobuf, SQL)
- Test coverage >80%
- Security scans clean
- Database migrations validated

## Troubleshooting

### Common Issues

**Port conflict:**

```bash
sudo lsof -i :7000
make stop-all-envs
```

**Database connection:**

```bash
docker ps | grep postgres
docker compose -f docker-compose.databases.yaml logs db
```

**Container issues:**

```bash
docker compose -f docker-compose.apps.yaml logs -f api
docker ps --format "table {{.Names}}\t{{.Status}}"
```

## Contributing

### Git Workflow

```bash
# 1. Create feature branch from main
git checkout main
git pull
git checkout -b feature/description

# 2. Make changes and push
git commit -am "feat: description"
git push origin feature/description

# 3. Create PR: feature -> test
gh pr create --base test --head feature/description

# 4. After merge, auto-deploy to test environment
# Test your changes on test environment

# 5. Create PR: test -> main
git checkout test
gh pr create --base main --head test

# 6. After merge to main, auto-deploy to production
```

### Code Standards

- Follow effective Go practices
- Maintain >80% test coverage
- Use protocol buffer best practices
- Document public APIs

---

_Last Updated: December 19, 2025_ | _Version: v1.4.0_ | _Go 1.24.4_ | _gRPC + HTTP Gateway_
