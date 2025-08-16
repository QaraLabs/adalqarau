# DACA API - Project Documentation Index (last updated 16 August 2025)

## 📋 Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Architecture](#architecture)
- [API Services](#api-services)
- [Development](#development)
- [Database](#database)
- [Deployment](#deployment)
- [Infrastructure](#infrastructure)
- [Testing](#testing)
- [Security](#security)
- [Monitoring](#monitoring)
- [Contributing](#contributing)

---

## 🔍 Overview

**DACA API** is a Go-based contract analysis and fraud detection system for government procurement data. It provides comprehensive analysis tools for identifying suspicious contract modifications, supplier relationships, and anti-dumping violations.

### Key Features

- **Contract Analysis**: Diff analysis for contract modifications and amendments
- **Fraud Detection**: Anti-dumping and problematic contract identification
- **Supplier Analytics**: Customer-supplier pair relationship analysis
- **Data Export**: Excel export functionality with Telegram notifications
- **Authentication**: JWT-based auth with role-based access control
- **Real-time Notifications**: Telegram bot integration for user alerts

### Technology Stack

- **Language**: Go 1.24.4
- **API**: gRPC + gRPC-Gateway (dual gRPC/REST)
- **Database**: PostgreSQL with pgx driver
- **Storage**: MinIO (S3-compatible)
- **Auth**: JWT with role-based access
- **Notifications**: Telegram Bot API
- **Secrets**: HashiCorp Vault
- **Scheduler**: go-co-op/gocron v2

---

## ⚡ Quick Start

### Prerequisites

- Go 1.24.4+
- Docker & Docker Compose
- Make

### Setup & Development

```bash
# Clone repository
git clone https://github.com/DACA-Project/daca-api
cd daca-api

# Complete setup (dependencies + tools + generation)
make setup

# Generate code from protobuf
make generate

# Build binaries
make build

# Run tests with coverage
make test

# Start services
make deploy-databases  # Start PostgreSQL, MinIO, Vault
make deploy            # Start API and background jobs
```

### Deployment

```bash
# Start databases first
make deploy-databases

# Deploy applications
make deploy

# Deploy Swagger UI (optional)
make deploy-swagger
```

### Essential Commands

| Command                 | Description                     |
| ----------------------- | ------------------------------- |
| `make help`             | Show all available commands     |
| `make setup`            | Complete project setup          |
| `make generate`         | Generate protobuf code          |
| `make build`            | Build all binaries              |
| `make test`             | Run tests with coverage         |
| `make lint`             | Run all linters                 |
| `make format`           | Format code                     |
| `make prepare-release`  | Full validation pipeline        |
| `make deploy`           | Deploy application containers   |
| `make deploy-databases` | Deploy database containers      |
| `make tag`              | Create git tag + GitHub release |

---

## 🏗️ Architecture

### System Architecture

```
┌─────────────────┐    ┌─────────────────┐
│   Web Client    │───▶│  API:7000       │
└─────────────────┘    └─────────────────┘
┌─────────────────┐                    │
│ Telegram Users  │────────────────────┤
└─────────────────┘                    ▼
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│ Telegram Bot    │───▶│   Background     │───▶│   PostgreSQL    │
│   Polling       │    │     Jobs         │    │   Database      │
└─────────────────┘    └──────────────────┘    └─────────────────┘

┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│     MinIO       │    │  HashiCorp       │    │   External      │
│  (S3 Storage)   │    │    Vault         │    │  Gov APIs       │
└─────────────────┘    └──────────────────┘    └─────────────────┘
```

### Core Components

#### 1. API Server (`cmd/api/`)

- **gRPC Server**: High-performance contract analysis APIs
- **HTTP Gateway**: REST endpoints via gRPC-Gateway
- **Authentication**: JWT middleware with role validation
- **Health Checks**: Service monitoring endpoints

#### 2. Background Jobs (`cmd/cronjobs/`)

- **Telegram Bot**: Message polling and user notifications
- **Contract Processing**: Analysis pipelines for fraud detection
- **Data Sync**: Contract data synchronization
- **Export Processing**: Excel generation with S3 upload

#### 3. Data Layer (`internal/`)

- **Repository**: Data access with PostgreSQL
- **Models**: Domain entities and business logic
- **Services**: Business logic and orchestration
- **Adapters**: External service integrations

### Project Structure

```
daca-api/
├── cmd/                          # Application entry points
│   ├── api/                      # Main API server
│   └── cronjobs/                 # Background job processors
│       ├── telegram_bot/         # Telegram bot service
│       ├── process_*/            # Data processing jobs
│       ├── sync_contracts/       # Data synchronization
│       └── resync_contracts/     # Data re-sync
├── internal/                     # Internal application code
│   ├── app/                      # Application services (business logic)
│   ├── service/                  # Service layer implementations
│   ├── repository/               # Data access layer
│   ├── model/                    # Data models and types
│   ├── middleware/               # HTTP/gRPC middleware
│   ├── adapter/                  # External service adapters
│   ├── pb/                       # Generated protobuf code
│   └── tools/                    # Utility packages
├── api/                          # Protocol Buffer definitions
├── migrations/                   # Database migrations
├── config/                       # Configuration files
├── docker-compose.*.yaml        # Container orchestration
└── Makefile                     # Build automation
```

---

## 🚀 API Services

### Authentication Service (`auth/v1`)

**Purpose**: User authentication, authorization, and account management

| Endpoint                  | Method | Description                              |
| ------------------------- | ------ | ---------------------------------------- |
| `/v1/auth/login`          | POST   | Authenticate user with username/password |
| `/v1/auth/refresh`        | POST   | Refresh JWT tokens                       |
| `/v1/auth/validate`       | POST   | Validate access token                    |
| `/v1/auth/register`       | POST   | Create new user account                  |
| `/v1/auth/set_user_roles` | POST   | Assign roles to users (admin only)       |

**Features**:

- JWT-based authentication (1h access, 1 week refresh)
- Role-based access control (USER, ADMIN)
- Regional access restrictions
- Password hashing with bcrypt

### Contract Diff Service (`contract_diff/v1`)

**Purpose**: Contract modification analysis and fraud detection

| Endpoint                               | Method | Description                          |
| -------------------------------------- | ------ | ------------------------------------ |
| `/v1/contract_diffs`                   | POST   | Analyze contract modifications       |
| `/v1/contract_diff/root_contract_ids`  | GET    | Bulk analysis for specific contracts |
| `/v1/contract_diff/years`              | GET    | Available analysis periods           |
| `/v1/contract_diff/fakt_trade_methods` | GET    | Available trade methods              |
| `/v1/contract_diff/update`             | POST   | Update analysis results              |

**Analysis Indicators**:

- Contract amount changes
- Execution method modifications
- Suspicious amendment patterns
- Fraud risk scoring

### Customer Supplier Pair Service (`customer_supplier_pair/v1`)

**Purpose**: Business relationship analysis and pattern detection

| Endpoint                            | Method | Description                    |
| ----------------------------------- | ------ | ------------------------------ |
| `/v1/customer_supplier_pairs`       | POST   | Analyze business relationships |
| `/v1/customer_supplier_pair/update` | POST   | Update relationship status     |

**Analysis Features**:

- Supplier relationship mapping
- Contract volume analysis
- Relationship pattern detection
- Conflict of interest identification

### Dumping Contracts Service (`dumping_contracts/v1`)

**Purpose**: Anti-dumping violation detection and analysis

| Endpoint                                   | Method | Description                     |
| ------------------------------------------ | ------ | ------------------------------- |
| `/v1/dumping_contracts`                    | POST   | Analyze anti-dumping violations |
| `/v1/dumping_contracts/years`              | GET    | Available analysis periods      |
| `/v1/dumping_contracts/fakt_trade_methods` | GET    | Trade methods for analysis      |
| `/v1/dumping_contracts/update`             | POST   | Update violation status         |

**Detection Algorithms**:

- Price comparison analysis
- Market rate deviation detection
- Volume-based dumping identification
- Regulatory compliance checking

### Minimal Dumping Contracts Service (`minimal_dumping_contracts/v1`)

**Purpose**: Lightweight anti-dumping analysis for performance

| Endpoint                                           | Method | Description           |
| -------------------------------------------------- | ------ | --------------------- |
| `/v1/minimal_dumping_contracts`                    | POST   | Fast dumping analysis |
| `/v1/minimal_dumping_contracts/years`              | GET    | Available periods     |
| `/v1/minimal_dumping_contracts/fakt_trade_methods` | GET    | Trade methods         |
| `/v1/minimal_dumping_contracts/update`             | POST   | Update results        |

### Problematic Contracts Service (`problematic_contracts/v1`)

**Purpose**: General contract issue identification and analysis

| Endpoint                                       | Method | Description                |
| ---------------------------------------------- | ------ | -------------------------- |
| `/v1/problematic_contracts`                    | POST   | Identify contract issues   |
| `/v1/problematic_contracts/years`              | GET    | Available analysis periods |
| `/v1/problematic_contracts/fakt_trade_methods` | GET    | Trade methods              |
| `/v1/problematic_contracts/update`             | POST   | Update issue status        |

**Issue Detection**:

- Compliance violations
- Documentation issues
- Process irregularities
- Risk factor analysis

### Excel Export Service (`unload_excel/v1`)

**Purpose**: Data export and file generation with background processing

| Endpoint                    | Method | Description              |
| --------------------------- | ------ | ------------------------ |
| `/v1/unload_excel/create`   | POST   | Create export request    |
| `/v1/unload_excel/list`     | POST   | List user exports        |
| `/v1/unload_excel/all_list` | POST   | List all exports (admin) |
| `/v1/unload_excel/download` | GET    | Download export file     |
| `/v1/unload_excel/cancel`   | POST   | Cancel export request    |

**Export Features**:

- Background processing with job queue
- S3 file storage with presigned URLs
- Telegram notifications for completion
- Comprehensive date information
- Multiple export formats

### Telegram Service (`telegram/v1`)

**Purpose**: Bot integration and user notification management

| Endpoint               | Method | Description           |
| ---------------------- | ------ | --------------------- |
| `/v1/telegram/connect` | POST   | Link Telegram account |

**Bot Features**:

- Account linking with secure codes
- Real-time export notifications
- Multi-language support (Russian)
- Command handling (`/start`, `/connect`, `/help`)

---

## 🛠️ Development

### Development Workflow

1. **Setup Environment**

   ```bash
   make setup          # Install dependencies
   make generate       # Generate protobuf code
   ```

2. **Code Changes**

   ```bash
   make format         # Format code
   make lint          # Run linters
   make test          # Run tests
   ```

3. **Adding New Services**

   ```bash
   # 1. Create protobuf definition
   api/new_service/v1/new_service.proto

   # 2. Generate code
   make generate

   # 3. Implement service
   internal/app/new_service/service.go

   # 4. Add repository
   internal/repository/new_service/repository.go

   # 5. Register in gRPC server
   cmd/api/internal/grpc.go
   ```

4. **Database Changes**

   ```bash
   # Create migration using goose
   migrations/YYYYMMDDHHMMSS_description.sql

   # Validate migration
   make lint-migrations
   ```

### Code Generation

The project uses extensive code generation:

- **Protocol Buffers**: API definitions → Go code
- **RPC Stubs**: Auto-generated service implementations
- **OpenAPI**: Swagger documentation generation
- **Mocks**: Test mocks via minimock
- **Config**: YAML → Go structs

### Testing Strategy

```bash
# Run specific tests
go test ./internal/app/auth/...

# Run with race detection
go test -race ./...

# Generate coverage report
make test  # Opens coverage.html automatically
```

**Testing Patterns**:

- Unit tests for service layers
- Integration tests with PostgreSQL
- Mock-based testing with minimock
- Coverage tracking with `testify`

### Logger Usage

**CRITICAL**: Always use the project's logger:

```go
import "github.com/DACA-Project/daca-api/internal/tools/logger"

func SomeFunction(ctx context.Context) {
    logger.Info(ctx, "Processing data", "count", len(items))
    logger.Error(ctx, "Failed to process", logger.WithError(err))
}
```

**Requirements**:

- Always pass `context.Context` as first parameter
- Use structured logging with typed attributes
- Never use global `slog` package directly

---

## 🗄️ Database

### Schema Overview

The database consists of 11 core tables with optimized indexing:

#### Core Tables

- **contracts**: Main contract data with regional partitioning
- **acts**: Contract execution records
- **payment**: Payment schedule and history
- **company**: Company and supplier information

#### Analysis Tables

- **contract_diffs**: Contract modification analysis results
- **customer_supplier_pairs**: Business relationship analysis
- **dumping_contracts**: Anti-dumping violation records
- **minimal_dumping_contracts**: Lightweight dumping analysis
- **problematic_contracts**: General contract issue tracking

#### System Tables

- **users**: User accounts with role-based access
- **unload_requests**: Export job queue and status
- **cron_info**: Background job metadata
- **indicator_events**: Analysis event logging
- **regions**: Geographic access control

### Migration Management

**File Naming**: `YYYYMMDDHHMMSS_description.sql`

```bash
# Create new migration
touch migrations/$(date +%Y%m%d%H%M%S)_add_new_feature.sql

# Validate migrations
make lint-migrations

# Apply migrations (automatic on startup)
./bin/daca-api
```

**Migration Features**:

- Automatic execution on startup
- Sequential timestamp ordering
- SQL linting with Squawk
- Rollback support via goose

### Performance Optimization

**Recent Index Optimizations** (2025):

- Contract diff analysis: composite indexes on region + status
- Company lookups: optimized BIN and name searches
- Customer-supplier pairs: enhanced relationship queries
- Dumping contracts: performance indexes for large datasets
- Problematic contracts: optimized filtering and sorting

---

## 🚀 Deployment

### Docker Compose Deployment

**Standard deployment**:

```bash
# Start databases first
make deploy-databases

# Deploy applications
make deploy

# Deploy Swagger UI (optional)
make deploy-swagger
```

**Services**:

- **PostgreSQL**: Database with persistent volumes
- **MinIO**: S3-compatible storage
- **Vault**: Secrets management
- **API**: Main application server
- **Jobs**: Background job processors
- **Telegram Bot**: Message handling service

### Environment Configuration

**Environment Variables** - Core configuration now fully managed through environment variables:

```bash
# Core
ENVIRONMENT=production          # Set to "production" for production mode
MIGRATION_PATH=./migrations     # Database migration path

# Database
DB_USER=daca-admin
DB_PASSWORD=your_password
DB_NAME=daca
DB_HOST=localhost

# MinIO Storage
MINIO_BUCKET=dacadb
MINIO_ENDPOINT=minio:9000
MINIO_ACCESS=your_access_key
MINIO_SECRET=your_secret_key
MINIO_PUBLIC_URL=https://s3.daca.kz

# Authentication
JWT_AUTH_KEY="your_super_secret_jwt_auth_key_here"

# External API
GZ_BASE_URL=https://ows.goszakup.gov.kz
GZ_TOKEN=your_goszakup_token

# Telegram Bot
TELEGRAM_BOT_TOKEN=your_bot_token
TELEGRAM_CHAT_ID=your_chat_id

# HashiCorp Vault
VAULT_ADDR=http://vault:8200
VAULT_TOKEN=root

# PostgreSQL (for Docker)
POSTGRES_USER=${DB_USER}
POSTGRES_PASSWORD=${DB_PASSWORD}
POSTGRES_DB=${DB_NAME}

# MinIO (for Docker)
MINIO_ROOT_USER=admin
MINIO_ROOT_PASSWORD=password
```

**Configuration Files**:

- `.env`: Environment variables (copy from `.env.example`)
- `.env.example`: Template with all available configuration options
- `config/config.yaml`: YAML configuration with environment variable interpolation

---

## 🏗️ Infrastructure

### Container Architecture

**Multi-Service Docker Compose**:

```yaml
# docker-compose.apps.yaml - Application services
services:
  api:          # Main API server
  jobs:         # Background job processor
  telegram-bot: # Telegram bot service

# docker-compose.databases.yaml - Data services
services:
  db:     # PostgreSQL database
  minio:  # S3-compatible storage
  vault:  # HashiCorp Vault

# docker-compose.swagger.yaml - Documentation
services:
  swagger: # Swagger UI interface
```

**Service Dependencies**:

```
API Server → PostgreSQL + MinIO + Vault
Background Jobs → PostgreSQL + MinIO + Vault + Telegram API
Telegram Bot → PostgreSQL + Vault + Telegram API
```

### External Integrations

#### HashiCorp Vault

**Purpose**: Secure secrets management

```go
// Store temporary codes with TTL
vault.StoreWithTTL("telegram/codes/123456", "username", 5*time.Minute)

// Retrieve and delete
code, err := vault.Get("telegram/codes/123456")
vault.Delete("telegram/codes/123456")
```

**Features**:

- KV v2 secrets engine
- TTL-based expiration
- Health monitoring
- Connection pooling

#### MinIO (S3-Compatible Storage)

**Purpose**: File storage for Excel exports

```go
// Upload export file
url, err := s3.UploadFile(bucket, key, file)

// Generate presigned download URL
downloadURL, err := s3.GetPresignedURL(bucket, key, 1*time.Hour)
```

**Features**:

- S3-compatible API
- Presigned URL generation
- Lifecycle management
- Access control

#### Telegram Bot API

**Purpose**: User notifications and account linking

```go
// Send notification
telegram.SendMessage(chatID, "Export completed: filename.xlsx")

// Handle bot commands
telegram.HandleCommand("/start", startHandler)
telegram.HandleCommand("/connect", connectHandler)
```

**Bot Commands**:

- `/start`: Welcome and instructions
- `/connect`: Generate account linking code
- `/help`: Command help and support

### Monitoring & Health Checks

**Service Monitoring**:

- Application logging with structured output
- Database connection monitoring
- External service connectivity

**Logging**:

- Structured logging with zerolog
- Request tracing and correlation
- Error aggregation and alerting
- Performance metrics collection

---

## 🧪 Testing

### Test Organization

```
internal/
├── service/auth/
│   ├── service_test.go      # Service layer tests
│   ├── login_test.go        # Specific functionality tests
│   └── mocks/
│       └── repository_mock.go # Generated mocks
├── model/analysis/
│   ├── contract_diff_test.go    # Model validation tests
│   └── customer_supplier_pair_test.go
└── tools/
    ├── logger/logger_test.go    # Utility tests
    └── pagination/pagination_test.go
```

### Test Categories

#### 1. Unit Tests

**Coverage**: Service layer business logic

```bash
go test ./internal/service/auth/...
go test ./internal/model/...
go test ./internal/tools/...
```

**Features**:

- Mock-based isolation
- Business logic validation
- Error handling verification
- Edge case coverage

#### 2. Integration Tests

**Coverage**: Database interactions and external services

```bash
go test -tags=integration ./internal/repository/...
```

**Requirements**:

- Running PostgreSQL instance
- Test database setup
- Migration execution
- Data cleanup

#### 3. Mock Generation

**Tool**: minimock v3.4.0

```bash
# Generate mocks for interfaces
go generate ./...

# Manual mock generation
minimock -i github.com/DACA-Project/daca-api/internal/repository.AuthRepository -o ./mocks/
```

### Test Execution

```bash
# Run all tests with coverage
make test

# Run specific package tests
go test ./internal/app/auth/...

# Run with race detection
go test -race ./...

# Generate detailed coverage
go test -coverprofile=coverage.out ./...
go tool cover -html=coverage.out
```

### Test Configuration

**TEST_EXCLUDE_DIRS**: Configure which directories to exclude from testing in the Makefile:

```makefile
# Current exclusions: protobuf generated code, scripts, configs, and infrastructure code
TEST_EXCLUDE_DIRS := vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks
```

**Customization**:

- Add directories with `|directory_name` format
- Remove directories by editing the pipe-separated list
- Leave empty to test ALL packages
- Commonly excluded: generated code, scripts, configs, infrastructure layers

**Coverage Targets**:

- Service layer: >90%
- Repository layer: >80%
- Model validation: >95%
- Utility functions: >85%

### Performance Testing

**Benchmarks**:

```bash
go test -bench=. ./internal/service/...
go test -benchmem -bench=. ./internal/tools/...
```

**Load Testing**:

- gRPC endpoint testing
- Database query performance
- Concurrent user simulation
- Memory leak detection

---

## 🔒 Security

### Authentication & Authorization

#### JWT Implementation

**Token Structure**:

```json
{
  "sub": "user_id",
  "username": "john_doe",
  "roles": ["USER"],
  "regions": ["01", "02"],
  "exp": 1640995200
}
```

**Token Lifecycle**:

- Access Token: 1 hour expiration
- Refresh Token: 1 week expiration
- Automatic refresh on expiration
- Secure token invalidation

#### Role-Based Access Control (RBAC)

**Roles**:

- **USER**: Regional data access, read operations
- **ADMIN**: Full system access, user management

**Permissions**:

```go
// Regional access enforcement
if !user.HasRegionAccess(requestedRegion) {
    return ErrUnauthorized
}

// Role-based operations
if operation.RequiresAdmin() && !user.IsAdmin() {
    return ErrForbidden
}
```

### Data Protection

#### Input Validation

**Protocol Buffer Validation**:

```protobuf
message LoginRequest {
  string username = 1 [(validate.rules).string.min_len = 3];
  string password = 2 [(validate.rules).string.min_len = 8];
}
```

**Features**:

- Schema-based validation
- Request sanitization
- SQL injection prevention
- XSS protection

#### Database Security

**Connection Security**:

- TLS-encrypted connections
- Connection pooling with limits
- Prepared statement usage
- Parameter binding

**Access Control**:

- Regional data isolation
- Row-level security policies
- Audit trail logging
- Backup encryption

### Infrastructure Security

#### Container Security

**Image Hardening**:

- Minimal base images
- Non-root user execution
- Security scanning
- Dependency vulnerability checks

**Runtime Security**:

- Resource limits
- Network isolation
- Secret management
- Environment variable protection

#### Network Security

**Communication**:

- TLS for external communication
- Internal service mesh
- API rate limiting
- CORS protection

**Monitoring**:

- Security event logging
- Intrusion detection
- Anomaly monitoring
- Access pattern analysis

### Compliance & Auditing

#### Security Standards

- OWASP Top 10 compliance
- Government security requirements
- Data protection regulations
- Regional compliance standards

#### Audit Trail

**Event Logging**:

```go
logger.Info(ctx, "User login",
    logger.WithString("username", username),
    logger.WithString("ip", clientIP),
    logger.WithString("user_agent", userAgent))
```

**Tracked Events**:

- Authentication attempts
- Data access operations
- Administrative actions
- Security violations

---

## 📊 Monitoring

### Application Monitoring

#### Structured Logging

**Log Levels & Context**:

```go
// Standard logging with context
logger.Info(ctx, "Processing export request",
    logger.WithString("export_type", "contract_diff"),
    logger.WithInt("user_id", userID),
    logger.WithString("correlation_id", correlationID))

// Error logging with stack traces
logger.Error(ctx, "Database connection failed",
    logger.WithError(err),
    logger.WithString("operation", "contract_fetch"))
```

**Log Categories**:

- **INFO**: Normal operations, request processing
- **WARN**: Recoverable errors, performance issues
- **ERROR**: Service failures, data corruption
- **DEBUG**: Detailed troubleshooting information

#### Health Monitoring

**Service Status**:

- Application health monitoring through logs
- Database connectivity checks

**Service Dependencies**:

- PostgreSQL database connectivity
- MinIO storage availability
- Vault connectivity status
- Telegram API responsiveness

### Performance Monitoring

#### Key Metrics

**Request Metrics**:

- Request latency (p50, p95, p99)
- Request rate and throughput
- Error rate and status codes
- Concurrent connections

**Database Metrics**:

- Query execution time
- Connection pool usage
- Transaction success rate
- Index utilization

**Background Job Metrics**:

- Job queue length
- Processing time per job type
- Success/failure rates
- Resource consumption

#### Performance Targets

**API Performance**:

- Average response time: <200ms
- 95th percentile: <500ms
- 99th percentile: <1000ms
- Error rate: <0.1%

**Background Jobs**:

- Export processing: <5 minutes
- Contract analysis: <30 seconds
- Telegram notifications: <5 seconds

### Alerting & Notifications

#### Alert Categories

**Critical Alerts** (Immediate Response):

- Service down or unresponsive
- Database connection failures
- Authentication system failures
- High error rates (>5%)

**Warning Alerts** (24h Response):

- Performance degradation
- High resource utilization
- Failed background jobs
- External service timeouts

**Info Alerts** (Monitoring):

- Deployment notifications
- Scheduled maintenance
- Usage pattern changes
- Capacity planning metrics

#### Telegram Admin Notifications

**Automated Alerts**:

```go
// Send admin notification for critical errors
if err := telegram.SendAdminAlert(ctx,
    "Database connection lost",
    telegram.SeverityCritical,
    map[string]string{
        "service": "daca-api",
        "timestamp": time.Now().String(),
    }); err != nil {
    logger.Error(ctx, "Failed to send admin alert", logger.WithError(err))
}
```

**Alert Types**:

- System failures and errors
- Security violations
- Performance threshold breaches
- Deployment status updates

### Troubleshooting

#### Common Issues

**Database Performance**:

```sql
-- Check slow queries
SELECT query, mean_time, calls
FROM pg_stat_statements
ORDER BY mean_time DESC LIMIT 10;

-- Check connection usage
SELECT state, count(*)
FROM pg_stat_activity
GROUP BY state;
```

**Memory Issues**:

```bash
# Check Go memory usage
go tool pprof http://localhost:7000/debug/pprof/heap

# Monitor container resources
docker stats daca-api
```

**Background Job Issues**:

```go
// Check job queue status
jobs := scheduler.Jobs()
for _, job := range jobs {
    logger.Info(ctx, "Job status",
        logger.WithString("name", job.Name()),
        logger.WithString("status", job.Status()),
        logger.WithTime("next_run", job.NextRun()))
}
```

#### Debug Tools

**Development Debugging**:

- VS Code with Go extension
- Delve debugger integration
- Request tracing with correlation IDs
- Database query logging

**Production Debugging**:

- Live profiling with pprof
- Distributed tracing
- Log aggregation and search
- Performance flame graphs

---

## 🤝 Contributing

### Development Guidelines

#### Code Standards

- **Go**: Follow effective Go practices
- **gRPC**: Use protocol buffer best practices
- **Database**: Normalize schema design
- **Testing**: Maintain >80% code coverage
- **Documentation**: Document public APIs

#### Git Workflow

```bash
# Create feature branch
git checkout -b feature/new-analysis-type

# Make changes with descriptive commits
git commit -m "feat: add suspicious payment pattern detection"

# Run validation pipeline
make prepare-release

# Create pull request
gh pr create --title "Add suspicious payment analysis" \
            --body "Implements new fraud detection algorithm"
```

#### Code Review Process

1. **Automated Checks**: All CI pipelines must pass
2. **Code Review**: Require approvals from maintainers
3. **Testing**: Validate functionality and performance
4. **Documentation**: Update relevant documentation
5. **Deployment**: Use Docker Compose deployment strategy

### Release Management

#### Versioning

**Semantic Versioning**: `MAJOR.MINOR.PATCH`

- **MAJOR**: Breaking API changes
- **MINOR**: New features, backward compatible
- **PATCH**: Bug fixes, security patches

#### Release Process

```bash
# Create release tag
make tag

# Automated CI/CD pipeline will:
# 1. Build and test
# 2. Create container images
# 3. Deploy to production
# 4. Create GitHub release
```

#### Deployment Pipeline

**Automated Workflow**:

1. **Lint & Test**: Code quality validation
2. **Build**: Container image creation
3. **Security Scan**: Vulnerability assessment
4. **Deploy**: Docker Compose deployment
5. **Verify**: Health checks and monitoring

### CI/CD Pipeline

#### GitHub Actions Workflows

**Main Pipeline** (`.github/workflows/ci-pipeline.yaml`):

```yaml
# Triggered on: push to main, pull requests
jobs:
  - lint: golangci-lint, buf lint, SQL linting
  - test: Unit tests with coverage
  - build: Multi-platform container images
  - security: Vulnerability scanning
  - deploy: Docker Compose deployment (main branch only)
```

**CI/CD Workflows**:

- `ci-pipeline.yaml`: Main CI/CD pipeline (auto-deploy on main)
- `auto-deploy.yaml`: Automatic deployment workflow
- `manual-deploy.yaml`: Manual deployment with strategy selection
- `deploy-tag.yaml`: Release tag deployment
- `rollback.yaml`: Emergency rollback workflow
- `lint.yaml`: Code quality checks
- `publish.yaml`: Container image building

**Deployment Features**:

- **Automatic Deployment**: Push to main triggers automatic deployment
- **Manual Deployment**: Manual trigger with tag selection
- **Self-hosted Runner**: Deploys to production server (Ninkear)
- **Container Strategy**: Docker Compose with health checks and volume management

#### Quality Gates

**Required Checks**:

- [ ] All linters pass (Go, protobuf, SQL)
- [ ] Test coverage >80%
- [ ] Security scans clean
- [ ] Documentation updated
- [ ] Database migrations validated

**Optional Checks**:

- [ ] Performance benchmarks
- [ ] Integration test suite
- [ ] Load testing validation

---

## 📚 Additional Resources

### API Documentation

- **OpenAPI Spec**: `/swagger/` endpoint when running locally
- **gRPC Reflection**: Available for development tools
- **Protocol Buffers**: Source definitions in `api/` directory

### API Versioning & Deprecation Policy

**Versioning Strategy**: DACA API follows semantic versioning for protocol buffer definitions with backward compatibility guarantees.

#### Version Structure

- **Package Format**: `service_name.v{major}` (e.g., `auth.v1`, `contract_diff.v1`)
- **API Versions**: Each service maintains independent versioning
- **Breaking Changes**: Require new major version (`v1` → `v2`)

#### Backward Compatibility Rules

**Allowed Changes** (Non-breaking):

- ✅ Adding new RPCs to existing services
- ✅ Adding new optional fields to request/response messages
- ✅ Adding new enum values (with proper defaults)
- ✅ Adding new validation rules that are more permissive
- ✅ Extending field documentation and comments

**Breaking Changes** (Require new version):

- ❌ Removing or renaming RPCs
- ❌ Removing or renaming message fields
- ❌ Changing field types or field numbers
- ❌ Making optional fields required
- ❌ Changing enum values or removing enum options
- ❌ Adding required validation rules that reject previously valid inputs

#### Deprecation Process

**Phase 1: Deprecation Notice**

1. Add `[deprecated = true]` option to proto definition
2. Update API documentation with migration guidance
3. Add deprecation headers to HTTP responses
4. Log deprecation warnings for client usage

**Phase 2: Client Migration**

1. Communicate migration timeline to API consumers
2. Provide migration tools and examples
3. Monitor usage metrics for deprecated endpoints
4. Offer support for client migration efforts

**Phase 3: Version Retirement** (After migration period)

1. Remove deprecated version from new deployments
2. Maintain read-only access for data export (if needed)
3. Archive deprecated API documentation
4. Update client libraries and examples

#### Version Support Policy

- **Current Version**: Full support with new features and bug fixes
- **Previous Version**: Security updates and critical bug fixes only
- **Legacy Versions**: Best-effort support, security updates only
- **Deprecated Versions**: No updates, scheduled for removal

#### Breaking Change Guidelines

**API Evolution Process**:

1. **Analyze Impact**: Assess breaking change necessity and client impact
2. **Design New Version**: Create `v{n+1}` package with improved design
3. **Parallel Deployment**: Deploy both versions simultaneously
4. **Client Communication**: Notify consumers with migration timeline
5. **Gradual Migration**: Support both versions during transition period
6. **Version Retirement**: Remove old version after successful migration

**Migration Support**:

- Provide automated migration scripts where possible
- Offer side-by-side comparison documentation
- Create client library wrappers for smooth transitions
- Maintain conversion utilities between versions

#### Validation and Schema Evolution

**protoc-gen-validate Rules**:

- New validation rules must be backward compatible
- Cannot make existing valid inputs invalid in minor updates
- Validation changes require impact assessment
- Breaking validation changes require major version bump

**Example Migration**:

```protobuf
// v1/auth.proto (deprecated)
message LoginRequest {
  option deprecated = true;
  string username = 1;
  string password = 2;
}

// v2/auth.proto (current)
message LoginRequest {
  string username = 1 [(validate.rules).string = {pattern: "^[a-zA-Z0-9_]{3,50}$"}];
  string password = 2 [(validate.rules).string = {min_len: 8, max_len: 128}];
  optional string two_factor_code = 3; // New optional field
}
```

**Tools and Automation**:

- `buf breaking` checks for breaking changes against main branch
- Automated documentation generation for API changes
- Client notification system for deprecation announcements
- Metrics collection for deprecated endpoint usage

### Development Tools

- **buf**: Protocol buffer toolchain ([buf.build](https://buf.build))
- **golangci-lint**: Go code linting ([golangci-lint.run](https://golangci-lint.run))
- **minimock**: Mock generation ([github.com/gojuno/minimock](https://github.com/gojuno/minimock))
- **excelize**: Excel file handling ([github.com/xuri/excelize](https://github.com/xuri/excelize))

### External Services

- **Telegram Bot API**: [core.telegram.org/bots/api](https://core.telegram.org/bots/api)
- **HashiCorp Vault**: [vaultproject.io](https://www.vaultproject.io)
- **MinIO**: [min.io](https://min.io)
- **PostgreSQL**: [postgresql.org](https://www.postgresql.org)

### Support & Community

- **Issues**: [GitHub Issues](https://github.com/DACA-Project/daca-api/issues)
- **Discussions**: [GitHub Discussions](https://github.com/DACA-Project/daca-api/discussions)

---

_Last Updated: August 16, 2025_
_Project Version: Latest_
_Documentation Version: 1.2_
