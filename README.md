# DACA API

## Overview

DACA API is a backend service likely designed for managing and analyzing contract-related data. Based on the project structure, it seems to handle various aspects of contracts, including differences, customer-supplier relationships, dumping contracts, monitoring, and identifying problematic contracts. The API is built using Go and utilizes Protocol Buffers for defining service contracts. It also includes cron jobs for background processing tasks.

## Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://golang.org/doc/install) (version specified in `go.mod`, e.g., 1.24 or later)
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Task](https://taskfile.dev/installation/) - Task runner for executing build commands
- Python3 (for database migration linting with Squawk)

## Getting Started

1. **Clone the repository:**

   ```bash
   git clone <repository-url>
   cd daca-api
   ```

2. **Initial Setup:**

   Install all project dependencies and development tools:

   ```bash
   task setup
   ```

   This command will:
   - Install and update Go dependencies
   - Vendor Protocol Buffer dependencies  
   - Install required development tools (buf, protoc generators, golangci-lint, etc.)

3. **Configuration:**

   Copy the sample configuration file and customize it if needed:

   ```bash
   cp config/config_local.yaml config/config.yaml
   ```

   Update `config/config.yaml` with your local settings (database credentials, S3-compatible storage details, etc.).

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

### Running Locally (Without Docker)

Ensure you have a running PostgreSQL instance and an S3-compatible object storage service accessible. Update `config/config.yaml` accordingly.

1. **Run the API server:**

   ```bash
   task run:api
   ```

2. **Run Cronjobs:**

   ```bash
   task run:jobs
   ```

3. **Build binaries:**

   ```bash
   task build
   ```

   This creates optimized binaries in the `bin/` directory.

## Building / Code Generation

The project uses Protocol Buffers for API definitions and Task for build automation. If you modify any `.proto` files in the `api/` directory, you need to regenerate the Go code, gRPC gateway, and OpenAPI specifications.

1. **Generate code:**

   ```bash
   task generate
   ```

   This command will:
   - Generate Go code from `.proto` files using buf
   - Generate gRPC gateway code
   - Generate OpenAPI (Swagger) specifications
   - Create RPC implementation stubs for new methods

2. **Generate only protobuf code:**

   ```bash
   task generate:proto
   ```

3. **Generate RPC stubs:**

   ```bash
   task generate:stubs
   ```

4. **Clean generated files:**

   ```bash
   task clean
   ```

## Testing

The project includes comprehensive testing capabilities with coverage reporting.

1. **Run tests with coverage:**

   ```bash
   task test
   ```

   This command will:
   - Run all tests with race detection
   - Generate coverage reports in `coverage/` directory
   - Display coverage summary
   - Create HTML coverage report

2. **Run tests in watch mode:**

   ```bash
   task test:watch
   ```

   Automatically re-runs tests when files change (requires `fswatch`).

## Linting and Formatting

The project uses multiple linting tools for code quality assurance.

1. **Run all linting checks:**

   ```bash
   task lint
   ```

   This runs:
   - Go code linting (changed files only)
   - Database migration linting
   - Protocol Buffer linting

2. **Lint all Go code:**

   ```bash
   task lint:go-all
   ```

3. **Lint database migrations:**

   ```bash
   task lint:migrations
   ```

4. **Lint Protocol Buffer files:**

   ```bash
   task lint:protobuf
   ```

5. **Format code:**

   ```bash
   task format
   ```

   This command will:
   - Format Go code using `gofmt`
   - Organize imports using `goimports`
   - Apply line length formatting using `golines`
   - Tidy Go modules

## Deployment

The project includes a deployment task for Docker-based environments:

```bash
task deploy
```

This command performs the following steps:

1. Stops existing Docker containers (`docker compose down`)
2. Pulls the latest changes from the Git repository (`git pull`)
3. Removes and recreates Docker volumes (be cautious with `docker volume rm daca-api_app_data`)
4. Starts MinIO and database services (`docker compose up -d minio db`)
5. Starts all other services defined in `docker-compose.yaml` (`docker compose up -d`)

**Note:** Review and adapt the `deploy` task to suit your specific deployment infrastructure and practices. Removing volumes can lead to data loss if not handled carefully.

## Development Workflow

### Common Development Tasks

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

5. **Run the application locally:**

   ```bash
   task run:api    # API server
   task run:jobs   # Cron jobs
   ```

### Available Task Commands

Run `task --list` to see all available commands:

- `task setup` - Complete project setup
- `task generate` - Generate code from protobuf files
- `task test` - Run tests with coverage
- `task lint` - Run all linting checks
- `task format` - Format code and organize imports
- `task run:api` - Run API server locally
- `task run:jobs` - Run cron jobs locally
- `task build` - Build all binaries
- `task deploy` - Deploy using Docker Compose
- `task clean` - Clean all generated files

## API Documentation

The API is defined using Protocol Buffers and gRPC. An OpenAPI (Swagger) specification is generated from these definitions.

- **OpenAPI Specification:** `api/swagger/openapi.yaml`
- **Swagger UI:** Once the API server is running, you can typically access Swagger UI at an endpoint like `/swagger/` (this depends on the gRPC gateway setup). The `api/swagger/ui/` directory suggests that a Swagger UI might be served by the application.

## Database Migrations

Database schema changes are managed through SQL migration files located in the `migrations/` directory. These migrations are applied sequentially to update the database schema. The project includes Goose for migration management, which is automatically installed via `task setup`.

The application applies migrations automatically on startup when the `MIGRATION_PATH` environment variable is set. This is configured in the Task runner for local development.

---

This README provides a comprehensive guide for working with the DACA API project using Task runner. The Task-based workflow provides better organization, parallel execution capabilities, and more detailed task descriptions compared to traditional Makefiles.
