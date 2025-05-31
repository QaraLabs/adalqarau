# DACA API

## Overview

DACA API is a comprehensive backend system designed for managing and analyzing contract-related data. The system provides advanced capabilities for detecting contract anomalies, analyzing dumping practices, managing customer-supplier relationships, and generating detailed reports. Built with Go and Protocol Buffers, it offers both gRPC and REST APIs with robust background processing capabilities.

## Prerequisites

Before you begin, ensure you have the following installed:

- **[Go](https://golang.org/doc/install)** (version 1.24.3 or later as specified in `go.mod`)
- **[Docker](https://docs.docker.com/get-docker/)** and **[Docker Compose](https://docs.docker.com/compose/install/)**
- **[Task](https://taskfile.dev/installation/)** - Modern task runner for build automation
- **Git** - For version control and dependency management

## Key Features

- **Contract Analysis**: Advanced algorithms for detecting contract anomalies and dumping practices
- **Data Export**: Flexible Excel export functionality with customizable filters and background processing
- **User Management**: JWT-based authentication with role-based access control and regional permissions
- **Real-time Processing**: Background jobs for continuous data processing and analysis
- **Dual API Support**: Both gRPC and REST APIs via gRPC-Gateway for flexible integration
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
   task setup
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

The project uses Protocol Buffers for API definitions and Task for build automation. The build system supports both incremental and full code generation workflows.

### Code Generation

1. **Generate protobuf code and RPC stubs:**

   ```bash
   task generate
   ```

   This command will:
   - Generate Go code from `.proto` files using buf
   - Generate gRPC gateway code for REST API support
   - Generate OpenAPI (Swagger) specifications
   - Create RPC implementation stubs for new methods

2. **Full generation with dependencies and formatting:**

   ```bash
   task generate-full
   ```

   This command performs a complete generation workflow:
   - Updates all dependencies (`task deps`)
   - Formats code (`task format`)
   - Runs full code generation (`task generate`)

### Building Binaries

Build the main application binaries:

```bash
task build
```

This creates:

- `bin/daca-api` - Main API server
- `bin/daca-cronjobs` - Background job processor

### Cleaning Generated Files

Remove all generated files, binaries, and coverage reports:

```bash
task clean
```

## Testing

The project includes comprehensive testing with coverage reporting and quality assurance.

1. **Run tests with coverage:**

   ```bash
   task test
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

1. **Run all linting checks:**

   ```bash
   task lint
   ```

   This runs comprehensive quality checks:
   - **Go code linting** - Uses golangci-lint with diff-only checking (new changes from main branch)
   - **Database migration linting** - SQL migration validation using Squawk
   - **Protocol Buffer linting** - Protobuf file validation using buf

   Each linter targets specific aspects:
   - Go linter checks code style, potential bugs, and performance issues
   - Migration linter ensures safe database schema changes
   - Protobuf linter validates API definitions and compatibility

### Code Formatting

2. **Format code:**

   ```bash
   task format
   ```

   This command applies consistent formatting:
   - Format Go code using `gofmt` with simplification (`-s`)
   - Organize imports using `goimports`
   - Apply line length formatting using `golines`
   - Tidy Go module dependencies with `go mod tidy`

## Deployment

For production deployment, the project supports Docker-based environments with Docker Compose orchestration.

### Docker Deployment

The recommended deployment method uses Docker Compose:

```bash
docker-compose up -d
```

This will start:

- **API Server** - Main DACA API service
- **Cron Jobs** - Background processing workers
- **PostgreSQL Database** - Primary data storage
- **MinIO** - S3-compatible object storage for file uploads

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

Refer to the [configuration documentation](./docs/configuration.md) for detailed setup instructions.

## Development Workflow

### Quick Start for Development

1. **Initial setup:**

   ```bash
   task setup
   ```

2. **Generate code after changing .proto files:**

   ```bash
   task generate
   ```

3. **Run tests:**

   ```bash
   task test
   ```

4. **Check code quality:**

   ```bash
   task lint
   task format
   ```

5. **Build binaries:**

   ```bash
   task build
   ```

### Available Task Commands

Run `task --list` to see all available commands. Here are the main tasks:

| Task | Description |
|------|-------------|
| `task setup` | Install all dependencies (Go, Protocol Buffer tools, linters) |
| `task generate` | Generate Protocol Buffer code and RPC stubs |
| `task generate-full` | Full generation with dependencies and formatting |
| `task build` | Build daca-api and daca-cronjobs binaries |
| `task test` | Run all Go tests with coverage reporting |
| `task lint` | Run all linters (Go, migrations, Protocol Buffers) |
| `task format` | Format Go code and organize imports |
| `task clean` | Clean binaries, proto vendor, and coverage files |

### Protocol Buffer Workflow

When working with API definitions:

1. **Edit `.proto` files** in the `api/` directory
2. **Generate code** with `task generate`
3. **Implement service methods** in the corresponding Go files
4. **Test changes** with `task test`
5. **Validate quality** with `task lint`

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

### Additional Documentation

- **[Architecture Overview](./docs/architecture.md)** - System design and components
- **[API Reference](./docs/api-reference.md)** - Complete gRPC and REST API documentation
- **[Development Guide](./docs/development.md)** - Development environment setup
- **[Database Schema](./docs/database.md)** - Database design and migrations

## Database Migrations

Database schema changes are managed through SQL migration files using the Goose migration tool.

### Migration Management

- **Migration Files:** Located in the `migrations/` directory
- **Migration Tool:** Goose (automatically installed via `task setup`)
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
- **[Task](https://taskfile.dev/)** - Modern task runner for build automation
- **[golangci-lint](https://golangci-lint.run/)** - Fast Go linters runner
- **[Squawk](https://squawkhq.com/)** - SQL migration linting (requires Python3)

### Authentication & Security

- **[JWT](https://jwt.io/)** - JSON Web Tokens for stateless authentication
- **Role-Based Access Control** - Granular permissions and regional access
- **TLS/SSL** - Secure communication protocols

## Contributing

When contributing to the DACA API project:

### Development Standards

1. **Read the documentation:** Start with [Development Guide](./docs/development.md)
2. **Follow coding standards:** Use `task format` and `task lint` before commits
3. **Write tests:** Maintain test coverage for new functionality
4. **Update documentation:** Keep API and service documentation current
5. **Protocol Buffer changes:** Use `task generate` after modifying `.proto` files

### Quality Assurance

- **Code Quality:** All code must pass `task lint` checks
- **Test Coverage:** Maintain comprehensive test coverage with `task test`
- **Documentation:** Update relevant documentation for any changes
- **Migration Safety:** Use safe SQL practices for database changes

### Workflow

1. **Setup development environment:** `task setup`
2. **Create feature branch:** From the main branch
3. **Implement changes:** Follow coding standards and patterns
4. **Test thoroughly:** `task test` and manual testing
5. **Generate code:** `task generate` for Protocol Buffer changes
6. **Quality checks:** `task lint` and `task format`
7. **Update documentation:** As needed for changes
8. **Submit pull request:** With clear description and testing notes

---

*This README provides a comprehensive guide for working with the DACA API project. For detailed technical documentation, refer to the `docs/` directory. The Task-based workflow ensures consistent development practices and automated quality assurance.*
