# DACA API

## Overview

DACA API is a comprehensive backend system designed for managing and analyzing contract-related data. The system provides advanced capabilities for detecting contract anomalies, analyzing dumping practices, managing customer-supplier relationships, and generating detailed reports. Built with Go and Protocol Buffers, it offers both gRPC and REST APIs with robust background processing capabilities.

## Prerequisites

Before you begin, ensure you have the following installed:

- **[Go](https://golang.org/doc/install)** (version 1.24.3 or later as specified in `go.mod`)
- **[Docker](https://docs.docker.com/get-docker/)** and **[Docker Compose](https://docs.docker.com/compose/install/)**
- **[Make](https://www.gnu.org/software/make/)** - Build automation tool (usually pre-installed on Unix systems)
- **Git** - For version control and dependency management

## Key Features

- **Contract Analysis**: Advanced algorithms for detecting contract anomalies and dumping practices
- **Data Export**: Flexible Excel export functionality with customizable filters, background processing, and comprehensive date information including last contract dates
- **User Management**: JWT-based authentication with role-based access control and regional permissions
- **Real-time Processing**: Background jobs for continuous data processing and analysis
- **Dual API Support**: Both gRPC and REST APIs via gRPC-Gateway for flexible integration
- **Telegram Integration**: Real-time notifications and user account linking via Telegram bot
- **Secure Secrets Management**: HashiCorp Vault integration for secure storage of temporary data
- **Comprehensive Documentation**: Full API reference and service documentation

## Getting Started

1. **Clone the repository:**

   ```bash
   git clone https://github.com/DACA-Project/daca-api.git
   cd daca-api
   ```

2. **Initial Setup:**

   Install all project dependencies and development tools:

   ```bash
   make setup
   ```

   This command will:
   - Install and update Go dependencies (`go mod tidy` and `go mod download`)
   - Vendor Protocol Buffer dependencies from Google APIs, gRPC Gateway, and validation libraries
   - Install required development tools:
     - **buf** (v1.4.0) - Protocol Buffer build tool
     - **protoc generators** - Go, gRPC, and gateway code generators
     - **golangci-lint** (v2.1.6) - Go linting tool
     - **goose** - Database migration tool
     - Additional protobuf and validation tools

3. **Configuration:**

   Copy the sample configuration file and customize it if needed:

   ```bash
   cp config/config.yaml config/config_local.yaml
   ```

   Update `config/config_local.yaml` with your local settings (database credentials, S3-compatible storage details, etc.).

## Running the Application

### Using Docker (Recommended for Development/Production)

The project includes a `docker-compose.yaml` file for easy setup of the application and its dependencies (like a database and MinIO for S3-compatible storage).

1. **Build and start the services:**

   ```bash
   docker-compose up -d
   ```

   This will start the API server, cron jobs, database, and MinIO.

2. **To stop the services:**

   ```bash
   docker-compose down
   ```

## Building and Code Generation

The project uses Protocol Buffers for API definitions and Make for build automation. The build system supports both incremental and full code generation workflows.

### Code Generation

1. **Generate protobuf code and RPC stubs:**

   ```bash
   make generate
   ```

   This command will:
   - Generate Go code from `.proto` files using buf
   - Generate gRPC gateway code for REST API support
   - Generate OpenAPI (Swagger) specifications
   - Create RPC implementation stubs for new methods

2. **Full generation with dependencies and formatting:**

   ```bash
   make generate-full
   ```

   This command performs a complete generation workflow:
   - Updates all dependencies (`make deps`)
   - Runs full code generation (`make generate`)

### Building Binaries

Build the main application binaries:

```bash
make build
```

This creates:

- `bin/daca-api` - Main API server
- `bin/daca-cronjobs` - Background job processor

### Cleaning Generated Files

Remove all generated files, binaries, and coverage reports:

```bash
make clean
```

## Testing

The project includes comprehensive testing with coverage reporting and quality assurance.

1. **Run tests with coverage:**

   ```bash
   make test
   ```

   This command will:
   - Run all tests with race detection enabled
   - Generate coverage reports in the `coverage/` directory
   - Display coverage summary in the terminal
   - Create an HTML coverage report at `coverage/coverage.html`

   The test suite covers:
   - Unit tests for all service layers
   - Integration tests for database operations
   - gRPC service endpoint testing
   - Business logic validation

## Code Quality and Formatting

The project enforces code quality through automated linting and formatting.

### Linting

**Run all linting checks:**

   ```bash
   make lint
   ```

   This runs comprehensive quality checks:

- **Go code linting** - Uses golangci-lint with diff-only checking (new changes from main branch)
- **Database migration linting** - SQL migration validation using Squawk
- **Protocol Buffer linting** - Protobuf file validation using buf

   Each linter targets specific aspects:

- Go linter checks code style, potential bugs, and performance issues
- Migration linter ensures safe database schema changes
- Protobuf linter validates API definitions and compatibility

## Deployment

For production deployment, the project supports Docker-based environments with Docker Compose orchestration.

### Docker Deployment

The recommended deployment method uses Docker Compose:

```bash
docker-compose up -d
```

This will start:

- **API Server** - Main DACA API service with gRPC and REST endpoints
- **Background Jobs** - Cronjob processors for data analysis and export generation
- **Telegram Bot** - Real-time notification and user account linking service
- **PostgreSQL Database** - Primary data storage with advanced indexing
- **MinIO** - S3-compatible object storage for file uploads and exports
- **HashiCorp Vault** - Secure secrets management and temporary data storage

To stop all services:

```bash
docker-compose down
```

### Configuration

Ensure your production configuration is properly set up:

1. **Database Configuration** - PostgreSQL connection settings
2. **Storage Configuration** - MinIO/S3 credentials and bucket settings  
3. **Authentication** - JWT signing keys and session management
4. **Regional Settings** - Access control and data filtering by region
5. **Telegram Configuration** - Bot token and notification settings
6. **Vault Configuration** - HashiCorp Vault connection and security settings

Refer to the [configuration documentation](./docs/configuration.md) for detailed setup instructions.

## Development Workflow

### Quick Start for Development

1. **Initial setup:**

   ```bash
   make setup
   ```

2. **Generate code after changing .proto files:**

   ```bash
   make generate
   ```

3. **Run tests:**

   ```bash
   make test
   ```

4. **Check code quality:**

   ```bash
   make lint
   ```

5. **Build binaries:**

   ```bash
   make build
   ```

### Available Make Commands

Run `make help` to see all available commands. Here are the main tasks:

| Task | Description |
|------|-------------|
| `make setup` | Install all dependencies (Go, Protocol Buffer tools, linters) |
| `make generate` | Generate Protocol Buffer code and RPC stubs |
| `make generate-full` | Full generation with dependencies and formatting |
| `make build` | Build daca-api and daca-cronjobs binaries |
| `make test` | Run all Go tests with coverage reporting |
| `make lint` | Run all linters (Go, migrations, Protocol Buffers) |
| `make clean` | Clean binaries, proto vendor, and coverage files |

### Protocol Buffer Workflow

When working with API definitions:

1. **Edit `.proto` files** in the `api/` directory
2. **Generate code** with `make generate`
3. **Implement service methods** in the corresponding Go files
4. **Test changes** with `make test`
5. **Validate quality** with `make lint`

## API Documentation

The DACA API provides comprehensive documentation for developers and integrators.

### OpenAPI Specification

- **OpenAPI Specification:** `api/swagger/openapi.yaml`
- **Swagger UI:** Available at `/swagger/` when the API server is running
- **Interactive Documentation:** The `api/swagger/ui/` directory contains the Swagger UI interface

### Service Documentation

Detailed documentation for each service is available in the `docs/services/` directory:

- **[Authentication Service](./docs/services/auth-service.md)** - User authentication and authorization
- **[Contract Diff Service](./docs/services/contract-diff-service.md)** - Contract comparison and analysis  
- **[Customer-Supplier Pairs](./docs/services/customer-supplier-pair-service.md)** - Business relationship management
- **[Dumping Contracts Service](./docs/services/dumping-contracts-service.md)** - Anti-dumping detection and analysis
- **[Problematic Contracts Service](./docs/services/problematic-contracts-service.md)** - Contract issue identification
- **[Unload Excel Service](./docs/services/unload-excel-service.md)** - Data export and Excel generation
- **[Telegram Service](./docs/services/telegram-service.md)** - Bot integration and notification system

### Additional Documentation

- **[Architecture Overview](./docs/architecture.md)** - System design and components
- **[API Reference](./docs/api-reference.md)** - Complete gRPC and REST API documentation
- **[Development Guide](./docs/development.md)** - Development environment setup
- **[Database Schema](./docs/database.md)** - Database design and migrations
- **[Telegram Integration](./docs/telegram-integration.md)** - Bot setup and notification configuration
- **[Vault Integration](./docs/vault-integration.md)** - HashiCorp Vault setup and security

## Database Migrations

Database schema changes are managed through SQL migration files using the Goose migration tool.

### Migration Management

- **Migration Files:** Located in the `migrations/` directory
- **Migration Tool:** Goose (automatically installed via `make setup`)
- **Auto-Application:** Migrations are applied automatically on application startup
- **Version Control:** Sequential migration files ensure consistent schema evolution

### Migration Files Structure

The project includes migrations for all core tables:

- `20241126184232_create_contracts_table.sql` - Core contract data
- `20241126184340_create_acts_table.sql` - Contract acts and modifications
- `20241126184448_create_customer_supplier_pairs_table.sql` - Business relationships
- `20241206094134_create_company.sql` - Company information
- `20241208102123_add_users_table.sql` - User management
- `20241227151507_add_unload_requests_table.sql` - Excel export requests
- `20250415041152_add_dumping_contracts.sql` - Anti-dumping detection
- `20250530000000_add_user_roles.sql` - Role-based access control
- `20250705145340_add_telegram_id_to_users.sql` - Telegram integration
- And more...

### Configuration

Database migration path is configured via the `MIGRATION_PATH` environment variable. For local development, this is automatically set in the task runner configuration.

## Technology Stack

### Backend Technologies

- **[Go 1.24.3+](https://golang.org/)** - Primary programming language
- **[gRPC](https://grpc.io/)** - High-performance RPC framework
- **[Protocol Buffers](https://protobuf.dev/)** - Interface definition language
- **[gRPC-Gateway](https://github.com/grpc-ecosystem/grpc-gateway)** - gRPC to REST proxy

### Database & Storage

- **[PostgreSQL](https://www.postgresql.org/)** - Primary database with advanced SQL features
- **[Goose](https://pressly.github.io/goose/)** - Database migration management
- **[MinIO](https://min.io/)** - S3-compatible object storage for file uploads

### Development Tools

- **[Buf](https://buf.build/)** - Protocol Buffer build system and linting
- **[Make](https://www.gnu.org/software/make/)** - Build automation tool
- **[golangci-lint](https://golangci-lint.run/)** - Fast Go linters runner
- **[Squawk](https://squawkhq.com/)** - SQL migration linting (requires Python3)

### Authentication & Security

- **[JWT](https://jwt.io/)** - JSON Web Tokens for stateless authentication
- **Role-Based Access Control** - Granular permissions and regional access
- **[HashiCorp Vault](https://www.vaultproject.io/)** - Secure secrets management and temporary data storage
- **TLS/SSL** - Secure communication protocols

### External Integrations

- **[Telegram Bot API](https://core.telegram.org/bots/api)** - Real-time notifications and user account linking
- **Secure Code Generation** - Temporary authentication codes with automatic expiration

## Contributing

When contributing to the DACA API project:

### Development Standards

1. **Read the documentation:** Start with [Development Guide](./docs/development.md)
2. **Write tests:** Maintain test coverage for new functionality
3. **Update documentation:** Keep API and service documentation current
4. **Protocol Buffer changes:** Use `make generate` after modifying `.proto` files

### Quality Assurance

- **Code Quality:** All code must pass `make lint` checks
- **Test Coverage:** Maintain comprehensive test coverage with `make test`
- **Documentation:** Update relevant documentation for any changes
- **Migration Safety:** Use safe SQL practices for database changes

### Workflow

1. **Setup development environment:** `make setup`
2. **Create feature branch:** From the main branch
3. **Implement changes:** Follow coding standards and patterns
4. **Test thoroughly:** `make test` and manual testing
5. **Generate code:** `make generate` for Protocol Buffer changes
6. **Quality checks:** `make lint`
7. **Update documentation:** As needed for changes
8. **Submit pull request:** With clear description and testing notes

---

*This README provides a comprehensive guide for working with the DACA API project. For detailed technical documentation, refer to the `docs/` directory. The Make-based workflow ensures consistent development practices and automated quality assurance.*
