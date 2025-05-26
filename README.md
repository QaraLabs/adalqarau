# DACA API

## Overview

DACA API is a backend service likely designed for managing and analyzing contract-related data. Based on the project structure, it seems to handle various aspects of contracts, including differences, customer-supplier relationships, dumping contracts, monitoring, and identifying problematic contracts. The API is built using Go and utilizes Protocol Buffers for defining service contracts. It also includes cron jobs for background processing tasks.

## Prerequisites

Before you begin, ensure you have the following installed:

- [Go](https://golang.org/doc/install) (version specified in `go.mod`, e.g., 1.24 or later)
- [Docker](https://docs.docker.com/get-docker/) and [Docker Compose](https://docs.docker.com/compose/install/)
- [Protocol Buffer Compiler (protoc)](https://grpc.io/docs/protoc-installation/)
- `goimports`, `golines`, `golangci-lint` (can be installed via `go get`)

## Getting Started

1. **Clone the repository:**

   ```bash
   git clone <repository-url>
   cd daca-api
   ```

2. **Configuration:**

   Copy the sample configuration file and customize it if needed:

   ```bash
   cp config/config_local.yaml config/config.yaml
   ```

   Update `config/config.yaml` with your local settings (database credentials, S3-compatible storage details, etc.).

3. **Install Go dependencies:**

   ```bash
   go mod tidy
   ```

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

1. **Run Database Migrations:**

   You'll need a migration tool compatible with Go. The project uses SQL migrations located in the `migrations/` directory. (The Makefile doesn't explicitly show a migration command, so you might need to run them manually or integrate a tool like `golang-migrate/migrate`).

2. **Run the API server:**

   ```bash
   make run
   ```

   Alternatively:

   ```bash
   CONFIG_PATH=$(pwd)/config/config.yaml MIGRATION_PATH=./migrations go run ./cmd/api/main.go
   ```

3. **Run Cronjob:**

   ```bash
   make run-cronjobs
   ```

   Alternatively:

   ```bash
   CONFIG_PATH=$(pwd)/config/config.yaml MIGRATION_PATH=./migrations go run ./cmd/cronjobs/main.go
   ```

## Building / Code Generation

The project uses Protocol Buffers for API definitions. If you modify any `.proto` files in the `api/` directory, you need to regenerate the Go code, gRPC gateway, and OpenAPI specifications.

1. **Generate code:**

   ```bash
   make generate
   ```

   This command will:
   - Clean previous generated files.
   - Generate Go code from `.proto` files.
   - Generate gRPC gateway code.
   - Generate OpenAPI (Swagger) specifications.
   - Format the code using `gofmt`, `goimports`, `golines`.
   - Tidy Go modules.
   - Run `golangci-lint`.

2. **Clean generated files:**

   ```bash
   make clean
   ```

## Deployment

The Makefile includes a `deploy` target. This target seems designed for a specific deployment environment.

```bash
make deploy
```

This command performs the following steps:

1. Stops existing Docker containers (`docker compose down`).
2. Pulls the latest changes from the Git repository (`git pull`).
3. Removes and recreates Docker volumes (be cautious with `docker volume rm daca-api_app_data`).
4. Starts MinIO and the database services (`docker compose up -d minio db`).
5. Starts all other services defined in `docker-compose.yaml` (`docker compose up -d`).

**Note:** Review and adapt the `deploy` target in the `Makefile` to suit your specific deployment infrastructure and practices. Removing volumes can lead to data loss if not handled carefully.

## API Documentation

The API is defined using Protocol Buffers and gRPC. An OpenAPI (Swagger) specification is generated from these definitions.

- **OpenAPI Specification:** `api/swagger/openapi.yaml`
- **Swagger UI:** Once the API server is running, you can typically access Swagger UI at an endpoint like `/swagger/` (this depends on the gRPC gateway setup). The `api/swagger/ui/` directory suggests that a Swagger UI might be served by the application.

## Database Migrations

Database schema changes are managed through SQL migration files located in the `migrations/` directory. These migrations are applied sequentially to update the database schema. Ensure you have a mechanism to run these migrations before starting the application, especially in new environments or after pulling changes that include new migrations. The `MIGRATION_PATH` variable in the Makefile suggests that the application might apply migrations on startup if configured to do so.

## Linting and Formatting

The project uses `golangci-lint` for linting and `gofmt`, `goimports`, `golines` for code formatting. These are included in the `make generate` command.

To run linters manually:

```bash
golangci-lint run
```

To format code:

```bash
gofmt -s -w .
goimports -w .
golines -w .
```

---

This README provides a comprehensive starting point. You can further customize it with more specific details about the project's domain, architecture choices, contribution guidelines, and more.
