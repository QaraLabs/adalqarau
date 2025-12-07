# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Essential Commands

### Development Setup

- `make setup` - Complete project setup (Go dependencies, protobuf tools, linters)
- `make deps` - Install Go modules and protobuf dependencies
- `make generate` - Generate Go code from protobuf files and RPC stubs
- `make generate-full` - Full generation workflow (deps + generate)

### Development Workflow

- `make build` - Build main binaries (daca-api, daca-cronjobs, telegram-bot)
- `make test` - Run tests with coverage reports (outputs to coverage/coverage.html)
- `make lint` - Run all linters (Go, protobuf, SQL migrations)
- `make format` - Format Go code and organize imports
- `make clean` - Remove built artifacts and generated files
- `make prepare-release` - Full pre-commit validation pipeline (generate, format, lint, test)

### Docker Compose (Local Development)

- `make up` - Start all services (docker compose up -d)
- `make down` - Stop all services (docker compose down)
- `make restart` - Restart all services
- `make logs` - Show logs for all services
- `make ps` - Show running containers

### Release Management

- `make tag` - Create git tag + GitHub release (interactive)

### Testing Commands

- `go test ./...` - Run all tests
- `go test -race ./...` - Run tests with race detection
- `go test ./internal/app/auth/...` - Run tests for specific package
- `go generate ./...` - Generate mock files for testing
- `make test` - Run tests with coverage

## Architecture Overview

This is a Go-based API server using gRPC with HTTP gateway support for contract analysis and data export.

### Key Technologies

- **Language**: Go 1.24.4
- **API Framework**: gRPC + gRPC-Gateway (dual gRPC/REST support)
- **Database**: PostgreSQL with pgx driver
- **Storage**: MinIO (S3-compatible) for file exports
- **Authentication**: JWT with role-based access control
- **Code Generation**: Protocol Buffers with buf toolchain
- **Notifications**: Telegram Bot API integration
- **Secrets Management**: HashiCorp Vault for secure storage

### Project Structure

```
cmd/
  api/           - Main API server entry point
  cronjobs/      - Background job processors
    telegram_bot/     - Telegram bot polling service
    process_*/        - Data processing cronjobs
internal/
  app/           - Application services (business logic)
  service/       - Service layer implementations
  repository/    - Data access layer
  pb/            - Generated protobuf code
  models/        - Data models and types
  middleware/    - HTTP/gRPC middleware
  adapter/       - External service adapters
    telegram/         - Telegram API client
    vault/           - HashiCorp Vault client
    s3/              - MinIO/S3 client
api/             - Protocol Buffer service definitions
migrations/      - Database migration files
config/          - Configuration files
```

### Core Services

- **auth/v1** - JWT authentication, user management, role-based access
- **contract_diff/v1** - Contract comparison and difference analysis
- **customer_supplier_pair/v1** - Business relationship analysis
- **dumping_contracts/v1** - Anti-dumping detection and analysis
- **problematic_contracts/v1** - Contract issue identification
- **unload_excel/v1** - Data export and Excel generation (background processing)
- **telegram/v1** - Telegram bot integration for user notifications and account linking

### Background Services (Cronjobs)

- **telegram_bot** - Telegram bot polling and message handling
- **process_contract_diff** - Contract difference analysis processing
- **process_pairs** - Customer-supplier pair analysis
- **process_problematic_contracts** - Problematic contract identification
- **process_dumping_contracts** - Anti-dumping analysis
- **process_unload_requests** - Export request processing with Telegram notifications
- **sync_contracts** - Contract data synchronization
- **resync_contracts** - Contract data re-synchronization

## Development Guidelines

### Logger Usage

**CRITICAL**: Always use the project's logger library from `internal/tools/logger` instead of the global `slog` package.

#### Logger Import and Usage
```go
import (
    "ctx_timeout"
    "github.com/DACA-Project/daca-api/internal/tools/logger"
)

// Always pass ctx_timeout as first parameter
func SomeFunction(ctx context.Context, ...) {
    logger.Debug(ctx, "Debug message", "key", value)
    logger.Info(ctx, "Info message", "key", value)
    logger.Error(ctx, "Error message", logger.WithError(err))
    logger.Warn(ctx, "Warning message", "key", value)
}
```

#### Context Requirements
- **ALWAYS** pass `context.Context` as the first parameter to logger functions
- Use `context.Background()` only in tests when no specific context is available
- Prefer extracting context from gRPC requests, HTTP requests, or function parameters
- Never use global `slog` functions directly

#### Structured Logging
Use the provided helper functions for typed attributes:
```go
logger.Debug(ctx, "Processing data",
    logger.WithString("operation", "filter"),
    logger.WithInt("count", len(items)),
    logger.WithError(err))
```

### Protocol Buffer Workflow

1. Edit `.proto` files in `api/` directory
2. Run `make generate` to generate Go code
3. Implement service methods in `internal/app/`
4. Register services in `cmd/api/internal/` files
5. Test with `make test`

### Database Changes

1. Create migration files in `migrations/` directory
2. Use sequential timestamps: `YYYYMMDDHHMMSS_description.sql`
3. Migrations run automatically on application startup
4. Use `make lint-migrations` to validate SQL changes

### Adding New Services

1. Create protobuf definition in `api/new_service/v1/`
2. Run `make generate` to create boilerplate
3. Implement service in `internal/app/new_service/`
4. Add repository layer in `internal/repository/new_service/`
5. Register in gRPC server setup

### Testing Strategy

- Unit tests for service layers with mocks (generated by minimock)
- Test files follow `*_test.go` naming convention
- Use testify for assertions
- Mock interfaces are in `mocks/` subdirectories
- Coverage reports generated in `coverage/` directory

## Important Configuration

### Environment Setup

The project uses a unified `docker-compose.yaml` that supports both production and test environments through `.env` configuration.

#### Production Environment (main branch)
**Ports:**
- PostgreSQL: `5432`
- MinIO API: `9000`
- MinIO Console: `9001`
- Vault: `8200`
- API Server: `7000`
- Swagger UI: `7003`

#### Test Environment (test branch)
**Ports:**
- PostgreSQL: `6432`
- MinIO API: `9100`
- MinIO Console: `9101`
- Vault: `8300`
- API Server: `7100`
- Swagger UI: `7103`

#### Local Development Setup
```bash
# Copy example and configure
cp .env.example .env

# Edit .env with your settings, then:
make up      # Start all services
make logs    # View logs
make down    # Stop services
```

#### Remote Testing (adalqarau server)
Access via SSH alias `ssh aq` (configured in ~/.ssh/config).

**Test environment location:** `/home/vm/daca-api/test`

```bash
# Connect and check status
ssh aq "cd /home/vm/daca-api/test && docker compose ps"

# View logs
ssh aq "cd /home/vm/daca-api/test && docker compose logs api --tail 50"

# Check database
ssh aq "cd /home/vm/daca-api/test && docker compose exec db psql -U daca-admin -d daca -c 'SELECT COUNT(*) FROM contracts'"

# Restart services
ssh aq "cd /home/vm/daca-api/test && docker compose restart"

# Pull latest and restart
ssh aq "cd /home/vm/daca-api/test && docker compose pull && docker compose up -d"
```

**Test DB credentials:** `daca-admin` / see `.env` on server

### Environment Variables

Configuration is managed through `.env` file. Key variables:

**Docker Compose Configuration**:
- `COMPOSE_PROJECT_NAME` - Project name prefix for containers
- `IMAGE_TAG` - Docker image tag (main/test)

**External Ports**:
- `DB_PORT_EXTERNAL` - PostgreSQL external port
- `MINIO_PORT_API` - MinIO API port
- `MINIO_PORT_CONSOLE` - MinIO Console port
- `VAULT_PORT` - Vault port
- `API_PORT` - API server port
- `SWAGGER_PORT` - Swagger UI port

**Core Configuration**:
- `ENVIRONMENT` - Environment name (production/test)
- `MIGRATION_PATH` - Database migration path

**Database Configuration**:
- `DB_USER`, `DB_PASSWORD`, `DB_NAME`, `DB_HOST`, `DB_PORT`

**MinIO Configuration**:
- `MINIO_BUCKET`, `MINIO_ENDPOINT`, `MINIO_ACCESS`, `MINIO_SECRET`, `MINIO_PUBLIC_URL`
- `MINIO_ROOT_USER`, `MINIO_ROOT_PASSWORD`

**Other**:
- `VAULT_ADDR`, `VAULT_TOKEN`
- `JWT_AUTH_KEY`
- `GZ_BASE_URL`, `GZ_TOKEN`
- `TELEGRAM_BOT_TOKEN`, `TELEGRAM_CHAT_ID`

See `.env.example` for complete list.

### Build Tools

- **buf** (v1.4.0) - Protocol Buffer build system
- **golangci-lint** (v1.64.8) - Go code linting
- **squawk** (v2.11.0) - SQL migration linting
- **goose** - Database migration management
- **minimock** (v3.4.0) - Mock generation for interfaces
- **excelize** (v2.8.1) - Excel file generation
- **zerolog** (v1.33.0) - Structured logging

### Code Generation

- Protocol Buffer code generation uses buf with custom plugins
- RPC stubs auto-generated via `scripts/generate_rpc_stubs/`
- OpenAPI specs generated in `api/swagger/`
- Use `go generate ./...` for mock generation
- All generated code is in `internal/pb/` directory
- Mock files are in `mocks/` subdirectories within service packages

## Security Notes

- JWT-based authentication with role-based access control
- Regional data access restrictions
- Input validation via protobuf schema validation
- SQL injection prevention through parameterized queries
- CORS protection enabled

## Common Tasks

### Debugging

- Use structured logging with zerolog
- Log levels configurable via config files
- Health check endpoints available
- Database connection pooling with pgx

### Performance

- Connection pooling configured for PostgreSQL
- Background job processing for heavy operations
- S3-compatible storage for large file exports
- gRPC for high-performance internal communication

## CI/CD Pipeline

### Branch Strategy
- **main** - Production environment, auto-deploys to prod
- **test** - Test environment, auto-deploys to test

### Automatic Deployment
- Push to `main` → builds image with tag `main` → deploys to `/home/vm/daca-api/prod`
- Push to `test` → builds image with tag `test` → deploys to `/home/vm/daca-api/test`

### GitHub Actions Workflows
- `ci-pipeline.yaml` - Main CI/CD pipeline (validates, builds, deploys)
- `lint.yaml` - Code quality checks (lint, test, build)
- `publish.yaml` - Container image building and publishing
- `deploy.yaml` - Deployment to adalqarau server

### Server Structure (adalqarau)
```
/home/vm/daca-api/
├── prod/           # Production environment
│   ├── .env        # Production config (ports 5432, 9000, 8200, 7000)
│   └── ...
└── test/           # Test environment
    ├── .env        # Test config (ports 6432, 9100, 8300, 7100)
    └── ...
```

### Runner Configuration
- **Runner name**: adalqarau
- **Labels**: self-hosted, adalqarau
- **Location**: `/home/vm/actions-runner/`

## Git Commit and PR Guidelines

- **Do NOT include "Generated with Claude Code" footer** in commit messages or PR descriptions
- **Do NOT include "Co-Authored-By: Claude" footer** in commits
- Write clean, professional commit messages without AI attribution
- Use conventional commit format: `type(scope): description`

## Important Notes

- Always run `make lint` and `make test` before committing changes
- The project uses comprehensive linting for Go code, Protocol Buffers, and database migrations
- Use `make prepare-release` for full pre-commit validation pipeline
- All cronjobs are separate binaries in `cmd/cronjobs/` and run as background services
- Database migrations run automatically on application startup
- OpenAPI documentation is available at `/swagger/` endpoint when running locally
- All tools are installed locally in `bin/` directory to avoid version conflicts
