# DACA API - Project Documentation Index (last updated 23 November 2025)

## 📋 Table of Contents

- [Overview](#overview)
- [Quick Start](#quick-start)
- [Architecture](#architecture)
- [API Services](#api-services)
- [Development](#development)
- [Database](#database)
- [Environment Configuration](#environment-configuration)
- [Deployment](#deployment)
- [Infrastructure](#infrastructure)
- [Testing](#testing)
- [Security](#security)
- [Monitoring](#monitoring)
- [Contributing](#contributing)
- [Troubleshooting](#troubleshooting)
- [Additional Documentation](#additional-documentation)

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

# Configure environment
cp .env.example.prod .env  # For production
# OR
cp .env.example.test .env  # For test environment
# Edit .env with your credentials

# Generate code from protobuf
make generate

# Build binaries
make build

# Run tests with coverage
make test

# Start services (Production)
make deploy-databases  # Start PostgreSQL, MinIO, Vault
make deploy            # Start API and background jobs
make deploy-swagger    # Start Swagger UI (optional)

# OR start services (Test environment)
make deploy-test       # Start all test environment services
```

### Deployment

#### Production Environment

```bash
# Deploy production services (ports: 5432, 9000-9001, 8200, 7000, 7003)
make deploy-databases  # PostgreSQL, MinIO, Vault
make deploy           # API and background jobs
make deploy-swagger   # Swagger UI (optional)
```

#### Test Environment

```bash
# Deploy test environment (ports: 6432, 9100-9101, 8300, 7100, 7103)
make deploy-test                # All test services
# OR deploy selectively
make deploy-test-databases      # Test databases only
make deploy-test-apps          # Test applications only
make deploy-test-swagger       # Test Swagger UI only
```

#### Both Environments Simultaneously

```bash
# Run production and test side-by-side
make deploy-all        # Deploy both environments
make stop-all-envs     # Stop all environments
```

### Essential Commands

#### Core Development

| Command                | Description                     |
| ---------------------- | ------------------------------- |
| `make help`            | Show all available commands     |
| `make setup`           | Complete project setup          |
| `make generate`        | Generate protobuf code          |
| `make build`           | Build all binaries              |
| `make test`            | Run tests with coverage         |
| `make lint`            | Run all linters                 |
| `make format`          | Format code                     |
| `make prepare-release` | Full validation pipeline        |
| `make tag`             | Create git tag + GitHub release |

#### Production Deployment

| Command                 | Description                         |
| ----------------------- | ----------------------------------- |
| `make deploy`           | Deploy production API containers    |
| `make deploy-databases` | Deploy production databases         |
| `make deploy-swagger`   | Deploy production Swagger UI        |
| `make stop-all`         | Stop all production containers      |
| `make stop-apps`        | Stop production app containers      |
| `make stop-databases`   | Stop production database containers |

#### Test Environment

| Command                      | Description                   |
| ---------------------------- | ----------------------------- |
| `make deploy-test`           | Deploy all test services      |
| `make deploy-test-databases` | Deploy test databases only    |
| `make deploy-test-apps`      | Deploy test apps only         |
| `make deploy-test-swagger`   | Deploy test Swagger UI only   |
| `make stop-test`             | Stop all test containers      |
| `make stop-test-apps`        | Stop test app containers      |
| `make stop-test-databases`   | Stop test database containers |

#### Combined Management

| Command              | Description                          |
| -------------------- | ------------------------------------ |
| `make deploy-all`    | Deploy both production and test envs |
| `make stop-all-envs` | Stop all containers (prod + test)    |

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

### Company Indicators Service (`company_indicators/v1`)

**Purpose**: Cross-indicator analysis for companies by BIN

| Endpoint                              | Method | Description                                |
| ------------------------------------- | ------ | ------------------------------------------ |
| `/v1/company_indicators/{bin}`        | GET    | Get all indicator appearances for a company |
| `/v1/company_indicators/{bin}/summary`| GET    | Get summary counts by indicator type        |

**Response Example** (`/v1/company_indicators/{bin}`):

```json
{
  "company": {
    "bin": "161040019460",
    "name": "КГУ \"Управление городской мобильности города Алматы\"",
    "fullName": "Коммунальное государственное учреждение..."
  },
  "appearances": [
    {
      "id": "23315980",
      "indicatorType": "SORT_INDICATOR_DUMPING_CONTRACT",
      "role": "COMPANY_ROLE_CUSTOMER",
      "counterparty": {
        "bin": "170240002155",
        "name": "ТОО \"Дор Строй Сапа\""
      },
      "year": 2025,
      "createdAt": "2025-08-15 16:53:51"
    }
  ],
  "page": {
    "currentPage": 1,
    "totalPages": 8,
    "totalCount": 148,
    "currentLimit": 20
  }
}
```

**Response Example** (`/v1/company_indicators/{bin}/summary`):

```json
{
  "company": {
    "bin": "161040019460",
    "name": "КГУ \"Управление городской мобильности города Алматы\"",
    "fullName": "..."
  },
  "summary": {
    "totalCount": 148,
    "dumpingContractsCount": 2,
    "minimalDumpingContractsCount": 62,
    "contractDiffCount": 30,
    "customerSupplierPairCount": 53,
    "problematicContractsCount": 1
  }
}
```

**Features**:

- Aggregates data from all 5 indicator types
- Shows company role (customer/supplier) in each indicator
- Includes counterparty information
- Supports pagination and year filtering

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

## 🌍 Environment Configuration

The project supports multiple environments (production, test, development) running simultaneously with isolated port configurations to prevent conflicts.

### Port Configuration

#### Production Environment (Default)

| Service       | Port(s) | Description                        |
| ------------- | ------- | ---------------------------------- |
| PostgreSQL    | `5432`  | Database server                    |
| MinIO API     | `9000`  | S3-compatible storage API          |
| MinIO Console | `9001`  | MinIO web console                  |
| Vault         | `8200`  | HashiCorp Vault secrets management |
| API Server    | `7000`  | Main gRPC/REST API endpoint        |
| Swagger UI    | `7003`  | API documentation interface        |
| _Reserved_    | `7002`  | Reserved for future gRPC services  |

**Access URLs**:

- API: `http://localhost:7000`
- Swagger UI: `http://localhost:7003`
- MinIO Console: `http://localhost:9001`
- Vault: `http://localhost:8200`
- PostgreSQL: `localhost:5432`

#### Test Environment

| Service       | Port(s) | Description                            |
| ------------- | ------- | -------------------------------------- |
| PostgreSQL    | `6432`  | Test database server                   |
| MinIO API     | `9100`  | Test S3-compatible storage API         |
| MinIO Console | `9101`  | Test MinIO web console                 |
| Vault         | `8300`  | Test Vault instance                    |
| API Server    | `7100`  | Test gRPC/REST API endpoint            |
| Swagger UI    | `7103`  | Test API documentation                 |
| _Reserved_    | `7102`  | Reserved for future test gRPC services |

**Access URLs**:

- API: `http://localhost:7100`
- Swagger UI: `http://localhost:7103`
- MinIO Console: `http://localhost:9101`
- Vault: `http://localhost:8300`
- PostgreSQL: `localhost:6432`

### Environment Templates

The project provides three environment templates:

1. **`.env.example`** - Development/default configuration with standard ports
2. **`.env.example.prod`** - Production configuration (ports: 5432, 9000-9001, 8200, 7000, 7003)
3. **`.env.example.test`** - Test configuration (ports: 6432, 9100-9101, 8300, 7100, 7103)

#### Setup Instructions

**Production Environment**:

```bash
# Copy production template
cp .env.example.prod .env

# Edit and configure credentials
vim .env

# Start production services
docker-compose -f docker-compose.databases.yaml up -d
docker-compose -f docker-compose.apps.yaml up -d
docker-compose -f docker-compose.swagger.yaml up -d

# Or use Makefile
make deploy-databases
make deploy
make deploy-swagger
```

**Test Environment**:

```bash
# Copy test template
cp .env.example.test .env

# Edit and configure test credentials
vim .env

# Start test services
make deploy-test

# Or selectively
make deploy-test-databases
make deploy-test-apps
make deploy-test-swagger
```

**Running Both Simultaneously**:

```bash
# Production and test can run side-by-side without port conflicts
# Use appropriate .env file for each environment
make deploy-all
```

### Docker Compose Files

#### Production Files

- `docker-compose.databases.yaml` - PostgreSQL, MinIO, Vault (ports: 5432, 9000-9001, 8200)
- `docker-compose.apps.yaml` - API, Jobs, Telegram Bot (port: 7000)
- `docker-compose.swagger.yaml` - Swagger UI (port: 7003)

#### Test Files

- `docker-compose.databases.test.yaml` - Test databases (ports: 6432, 9100-9101, 8300)
- `docker-compose.apps.test.yaml` - Test applications (port: 7100)
- `docker-compose.swagger.test.yaml` - Test Swagger UI (port: 7103)

### Network Isolation

Each environment uses its own Docker network for complete isolation:

- **Production**: `daca-network`
- **Test**: `daca-network-test`

This ensures services don't conflict and can run simultaneously without interference.

---

## 🚀 Deployment

### Docker Compose Deployment

#### Production Deployment

**Standard deployment** (ports: 5432, 9000-9001, 8200, 7000, 7003):

```bash
# Start production databases first
make deploy-databases  # PostgreSQL:5432, MinIO:9000-9001, Vault:8200

# Deploy production applications
make deploy            # API:7000, Jobs, Telegram Bot

# Deploy Swagger UI (optional)
make deploy-swagger    # Swagger:7003
```

#### Test Deployment

**Test environment deployment** (ports: 6432, 9100-9101, 8300, 7100, 7103):

```bash
# Deploy complete test environment
make deploy-test       # All test services

# OR deploy selectively
make deploy-test-databases  # PostgreSQL:6432, MinIO:9100-9101, Vault:8300
make deploy-test-apps      # API:7100, Jobs, Telegram Bot
make deploy-test-swagger   # Swagger:7103
```

#### Simultaneous Deployment

**Run both environments side-by-side**:

```bash
# Deploy both production and test
make deploy-all

# Stop all environments
make stop-all-envs
```

**Services Overview**:

| Service       | Production Port | Test Port | Description                      |
| ------------- | --------------- | --------- | -------------------------------- |
| PostgreSQL    | 5432            | 6432      | Database with persistent volumes |
| MinIO API     | 9000            | 9100      | S3-compatible storage            |
| MinIO Console | 9001            | 9101      | Web UI for storage management    |
| Vault         | 8200            | 8300      | Secrets management               |
| API           | 7000            | 7100      | Main application server          |
| Jobs          | -               | -         | Background job processors        |
| Telegram Bot  | -               | -         | Message handling service         |
| Swagger UI    | 7003            | 7103      | API documentation interface      |

### Environment Variables

**Configuration** - Core configuration fully managed through environment variables:

```bash
# Core Configuration
ENVIRONMENT=production          # production|test|development
MIGRATION_PATH=./migrations     # Database migration path

# Database Configuration (PostgreSQL)
DB_USER=daca-admin
DB_PASSWORD=your_secure_password
DB_NAME=daca
DB_HOST=localhost
DB_PORT=5432                    # 5432 for prod, 6432 for test

# MinIO Configuration (S3-Compatible Storage)
MINIO_BUCKET=dacadb
MINIO_ENDPOINT=minio:9000       # minio:9000 for prod, minio-test:9000 for test
MINIO_ACCESS=your_access_key
MINIO_SECRET=your_secret_key
MINIO_PUBLIC_URL=https://s3.daca.kz

# MinIO Root Credentials (for Docker)
MINIO_ROOT_USER=admin
MINIO_ROOT_PASSWORD=your_minio_root_password

# Authentication
JWT_AUTH_KEY="your_super_secret_jwt_auth_key_here"

# GosZakup API Configuration
GZ_BASE_URL=https://ows.goszakup.gov.kz
GZ_TOKEN=your_goszakup_api_token

# Telegram Bot Configuration
TELEGRAM_BOT_TOKEN=your_bot_token_here
TELEGRAM_CHAT_ID=your_chat_id_here

# HashiCorp Vault Configuration
VAULT_ADDR=http://vault:8200    # http://vault:8200 for prod, http://vault-test:8200 for test
VAULT_TOKEN=root
```

**Environment-Specific Configuration**:

The project provides three environment templates with appropriate port configurations:

- **`.env.example`** - Development/default configuration
  - Standard ports (5432, 9000-9001, 8200, 7000, 7003)
  - Development mode settings
  - Simplified configuration

- **`.env.example.prod`** - Production configuration
  - Standard ports (5432, 9000-9001, 8200, 7000, 7003)
  - `ENVIRONMENT=production`
  - Production-grade security settings
  - Production URLs and endpoints

- **`.env.example.test`** - Test configuration
  - Alternate ports (6432, 9100-9101, 8300, 7100, 7103)
  - `ENVIRONMENT=test`
  - Test data and credentials
  - Can run alongside production

**Configuration Setup**:

```bash
# For production
cp .env.example.prod .env

# For test environment
cp .env.example.test .env

# For development (default)
cp .env.example .env

# Edit with your credentials
vim .env
```

**Configuration Best Practices**:

1. **Never commit `.env` files** - They contain secrets
2. **Use environment-specific templates** - Copy the appropriate `.env.example.*` file
3. **Keep production and test separate** - Use different credentials and databases
4. **Validate configuration** - Check all required variables are set before deployment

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

## 🔧 Troubleshooting

### Common Issues

#### Port Conflicts

**Problem**: `Error: port already in use`

```bash
# Check what's using the port
sudo lsof -i :7000

# Stop conflicting services
make stop-all-envs

# Try deployment again
make deploy-databases
make deploy
```

#### Database Connection Issues

**Problem**: `Failed to connect to PostgreSQL`

```bash
# Check if database container is running
docker ps | grep postgres

# View database logs
docker compose -f docker-compose.databases.yaml logs db
docker compose -f docker-compose.databases.test.yaml logs db-test

# Restart databases
make stop-databases
make deploy-databases
```

#### Environment Configuration Issues

**Problem**: `Missing required environment variable`

```bash
# Verify .env file exists
ls -la .env

# Check for required variables
grep -E "^(DB_USER|DB_PASSWORD|DB_NAME|MINIO_)" .env

# Copy from template if missing
cp .env.example.prod .env
vim .env
```

#### Volume Permission Issues

**Problem**: `Permission denied` when starting containers

```bash
# Remove volumes and restart (WARNING: deletes data)
docker compose -f docker-compose.databases.yaml down -v
docker compose -f docker-compose.databases.yaml up -d

# For test environment
docker compose -f docker-compose.databases.test.yaml down -v
docker compose -f docker-compose.databases.test.yaml up -d
```

#### Container Health Check Failures

**Problem**: Containers restart continuously

```bash
# Check container logs
docker compose -f docker-compose.apps.yaml logs -f api
docker compose -f docker-compose.databases.yaml logs -f db

# Check health status
docker ps --format "table {{.Names}}\t{{.Status}}"

# Verify environment variables
docker exec daca-api env | grep -E "^(DB_|MINIO_|VAULT_)"
```

### Service Management

**Check running services**:

```bash
# View all containers
docker ps

# View specific environment
docker ps | grep daca-

# View logs for specific service
docker compose -f docker-compose.apps.yaml logs -f api
docker compose -f docker-compose.apps.test.yaml logs -f api-test
```

**Restart services**:

```bash
# Restart production
make stop-all
make deploy-databases
make deploy

# Restart test
make stop-test
make deploy-test
```

### Performance Optimization

**Database performance**:

```sql
-- Check slow queries (requires pg_stat_statements extension)
SELECT query, mean_time, calls
FROM pg_stat_statements
ORDER BY mean_time DESC LIMIT 10;

-- Check connection usage
SELECT state, count(*)
FROM pg_stat_activity
GROUP BY state;
```

**Container resource monitoring**:

```bash
# Monitor container resources
docker stats daca-api

# Check disk usage
docker system df

# Clean up unused resources
docker system prune -a --volumes
```

---

## 📚 Additional Documentation

### Project Files

- **[CLAUDE.md](./CLAUDE.md)** - Claude Code development guidance and project guidelines
- **[ENVIRONMENT_SETUP.md](./ENVIRONMENT_SETUP.md)** - Detailed environment configuration guide
- **[Makefile](./Makefile)** - Build automation and deployment commands
- **[.env.example](/.env.example)** - Development environment template
- **[.env.example.prod](/.env.example.prod)** - Production environment template
- **[.env.example.test](/.env.example.test)** - Test environment template

### API Documentation

- **OpenAPI Spec**: `/swagger/` endpoint when running locally
- **gRPC Reflection**: Available for development tools (e.g., grpcurl, Postman)
- **Protocol Buffers**: Source definitions in `api/` directory

### Key Statistics

- **Lines of Code**: ~50,000+ lines of Go code
- **Database Migrations**: 37 migrations (~1,500 lines SQL)
- **API Services**: 10+ gRPC services with dual REST support
- **Test Coverage**: >80% for core business logic
- **Dependencies**: 40+ Go modules managed via go.mod

---

_Last Updated: November 23, 2025_
_Project Version: v1.3.0_
_Documentation Version: 2.0_
_Go Version: 1.24.4_
_Architecture: gRPC + HTTP Gateway_
