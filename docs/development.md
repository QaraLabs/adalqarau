# Development Guide

This guide provides comprehensive instructions for setting up your development environment and contributing to the DACA API project.

## 🚀 Quick Start

### Prerequisites

Before you begin, ensure you have the following installed:

- **Go 1.24+**: [Download Go](https://golang.org/doc/install)
- **Docker & Docker Compose**: [Install Docker](https://docs.docker.com/get-docker/)
- **Task Runner**: [Install Task](https://taskfile.dev/installation/)
- **Git**: Version control system

### Initial Setup

1. **Clone the repository:**

   ```bash
   git clone https://github.com/DACA-Project/daca-api.git
   cd daca-api
   ```

2. **Install dependencies and tools:**

   ```bash
   task setup
   ```

   This command will:
   - Install Go dependencies
   - Vendor Protocol Buffer dependencies
   - Install development tools (buf, golangci-lint, etc.)

3. **Copy configuration:**

   ```bash
   cp config/config_local.yaml config/config.yaml
   ```

4. **Start development environment:**

   ```bash
   docker-compose up -d db minio  # Start dependencies
   task run:api                   # Start API server
   ```

## 🛠️ Development Environment

### Directory Structure

```
daca-api/
├── api/                    # Protocol Buffer definitions
│   ├── auth/v1/           # Authentication service
│   ├── contract_diff/v1/  # Contract comparison
│   ├── customer_supplier_pair/v1/  # Business relationships
│   ├── dumping_contracts/v1/       # Dumping detection
│   ├── problematic_contracts/v1/   # Issue identification
│   ├── unload_excel/v1/           # Data export
│   ├── shared/v1/                 # Common types
│   └── swagger/                   # Generated OpenAPI specs
├── cmd/
│   ├── api/               # Main API server
│   └── cronjobs/          # Background job processors
├── internal/              # Internal application code
│   ├── app/              # Application services
│   ├── repository/       # Data access layer
│   ├── model/           # Data models
│   ├── pb/              # Generated protobuf code
│   ├── middleware/      # HTTP/gRPC middleware
│   └── tools/           # Utility functions
├── config/               # Configuration files
├── migrations/           # Database migrations
├── vendor.protogen/      # Vendored protobuf dependencies
├── docs/                # Documentation
└── taskfile.yaml        # Task definitions
```

### Task Commands

The project uses [Task](https://taskfile.dev/) for build automation. Here are the most common commands:

| Command | Description |
|---------|-------------|
| `task setup` | Complete project setup |
| `task generate` | Generate code from protobuf files |
| `task test` | Run tests with coverage |
| `task lint` | Run all linting checks |
| `task format` | Format code and organize imports |
| `task build` | Build all binaries |
| `task run:api` | Run API server locally |
| `task run:jobs` | Run cron jobs locally |
| `task clean` | Clean generated files |

### Environment Variables

Key environment variables for development:

```bash
# Database Configuration
DATABASE_URL="postgres://daca:password@localhost:5432/daca_db?sslmode=disable"

# MinIO Configuration
MINIO_ENDPOINT="localhost:9000"
MINIO_ACCESS_KEY="minioadmin"
MINIO_SECRET_KEY="minioadmin"
MINIO_BUCKET="daca-files"

# Application Configuration
HTTP_PORT=7000
GRPC_PORT=7002
JWT_SECRET="your-jwt-secret-key"

# Migration Configuration
MIGRATION_PATH="./migrations"
```

## 🔄 Development Workflow

### 1. Protocol Buffer Development

When modifying API definitions:

1. **Edit .proto files** in the `api/` directory
2. **Generate code** with `task generate`
3. **Update implementations** in the service layers
4. **Test your changes** with `task test`

**Example workflow:**

```bash
# Edit api/auth/v1/auth.proto
vim api/auth/v1/auth.proto

# Generate code
task generate

# Implement service methods
vim internal/app/auth/service.go

# Test changes
task test
```

### 2. Adding New Services

To add a new service:

1. **Create proto definition:**

   ```bash
   mkdir -p api/new_service/v1
   # Create new_service.proto with service definition
   ```

2. **Generate code:**

   ```bash
   task generate
   ```

3. **Implement service:**

   ```bash
   mkdir -p internal/app/new_service
   # Implement service interface
   ```

4. **Register service:**
   - Add to `cmd/api/internal/grpc.go`
   - Add to `cmd/api/internal/http.go`

### 3. Database Changes

For database schema changes:

1. **Create migration:**

   ```bash
   # Create new migration file
   touch migrations/$(date +%Y%m%d%H%M%S)_description.sql
   ```

2. **Write migration:**

   ```sql
   -- migrations/20240115120000_add_new_table.sql
   CREATE TABLE new_table (
       id BIGSERIAL PRIMARY KEY,
       name VARCHAR(255) NOT NULL,
       created_at TIMESTAMP DEFAULT NOW()
   );
   ```

3. **Test migration:**

   ```bash
   # Migrations run automatically on startup
   task run:api
   ```

### 4. Testing Strategy

#### Unit Tests

```bash
# Run all tests
task test

# Run specific package tests
go test ./internal/app/auth/...

# Run tests with verbose output
go test -v ./...
```

#### Integration Tests

```bash
# Start test environment
docker-compose up -d db

# Run integration tests
go test -tags=integration ./...
```

#### Test Coverage

```bash
# Generate coverage report
task test

# View coverage in browser
open coverage/coverage.html
```

### 5. Code Quality

#### Linting

```bash
# Run all linting checks
task lint

# Run specific linters
task lint:go        # Go code
task lint:protobuf  # Protocol buffers
task lint:migrations # Database migrations
```

#### Formatting

```bash
# Format all code
task format

# Format specific files
gofmt -w internal/app/auth/
```

## 🐛 Debugging

### Local Debugging

1. **Using Delve debugger:**

   ```bash
   # Install delve
   go install github.com/go-delve/delve/cmd/dlv@latest

   # Debug API server
   dlv debug ./cmd/api
   ```

2. **Using VS Code:**
   - Install Go extension
   - Set breakpoints in code
   - Use "Debug" configuration

### Logging

The application uses structured logging with zerolog:

```go
import "github.com/rs/zerolog/log"

// Add logging to your code
log.Info().
    Str("user_id", userID).
    Int("count", count).
    Msg("Processing user data")

log.Error().
    Err(err).
    Str("operation", "database_query").
    Msg("Database operation failed")
```

### Common Issues

1. **Port conflicts:**

   ```bash
   # Check what's using ports
   lsof -i :7000  # HTTP port
   lsof -i :7002  # gRPC port
   ```

2. **Database connection issues:**

   ```bash
   # Check PostgreSQL status
   docker-compose ps db
   
   # View database logs
   docker-compose logs db
   ```

3. **Generation issues:**

   ```bash
   # Clean and regenerate
   task clean
   task generate
   ```

## 🧪 Testing Guidelines

### Test Structure

```go
func TestServiceMethod(t *testing.T) {
    // Arrange
    service := NewService(mockRepo)
    input := &pb.Request{Field: "value"}
    
    // Act
    result, err := service.Method(context.Background(), input)
    
    // Assert
    assert.NoError(t, err)
    assert.Equal(t, expected, result.Field)
}
```

### Mock Generation

The project uses minimock for generating mocks:

```bash
# Generate mocks
go generate ./...

# Example mock usage
//go:generate minimock -i Repository -o ./mocks/
```

### Test Data

Create test fixtures in `testdata/` directories:

```
internal/app/auth/
├── service.go
├── service_test.go
└── testdata/
    ├── users.json
    └── tokens.json
```

## 📦 Build and Deployment

### Local Build

```bash
# Build all binaries
task build

# Build specific binary
go build -o bin/api ./cmd/api

# Build with optimizations
go build -ldflags="-w -s" -o bin/api ./cmd/api
```

### Docker Build

```bash
# Build Docker image
docker build -t daca-api:latest .

# Run with Docker Compose
docker-compose up --build
```

### Binary Distribution

```bash
# Build for multiple platforms
GOOS=linux GOARCH=amd64 go build -o bin/api-linux-amd64 ./cmd/api
GOOS=darwin GOARCH=amd64 go build -o bin/api-darwin-amd64 ./cmd/api
GOOS=windows GOARCH=amd64 go build -o bin/api-windows-amd64.exe ./cmd/api
```

## 🔧 Configuration

### Development Configuration

Edit `config/config.yaml`:

```yaml
database:
  url: "postgres://daca:password@localhost:5432/daca_db?sslmode=disable"
  max_connections: 25

minio:
  endpoint: "localhost:9000"
  access_key: "minioadmin"
  secret_key: "minioadmin"
  bucket: "daca-files"

api:
  base_url: "http://localhost:7000"
  token: "dev-api-token"

jwt:
  secret: "your-jwt-secret-for-development"
  expiry: "1h"

log:
  level: "debug"
  format: "json"
```

### Environment-Specific Configs

```bash
# Development
cp config/config_local.yaml config/config.yaml

# Testing
cp config/config_test.yaml config/config.yaml

# Production
# Use environment variables or secure config management
```

## 🔍 Code Style Guidelines

### Go Code Style

1. **Follow standard Go conventions:**
   - Use `gofmt` for formatting
   - Follow naming conventions
   - Add package comments

2. **Error handling:**

   ```go
   if err != nil {
       log.Error().Err(err).Msg("Operation failed")
       return nil, fmt.Errorf("operation failed: %w", err)
   }
   ```

3. **Context usage:**

   ```go
   func (s *Service) Method(ctx context.Context, req *pb.Request) (*pb.Response, error) {
       // Always pass context to downstream calls
       result, err := s.repo.GetData(ctx, req.ID)
       // ...
   }
   ```

### Protocol Buffer Style

1. **Use semantic versioning in package names:**

   ```protobuf
   package auth.v1;
   option go_package = "github.com/DACA-Project/daca-api/internal/pb/auth/v1";
   ```

2. **Add comprehensive field documentation:**

   ```protobuf
   message User {
     // Unique identifier for the user
     int64 id = 1 [(google.api.field_behavior) = REQUIRED];
     
     // User's login name (must be unique)
     string username = 2 [(google.api.field_behavior) = REQUIRED];
   }
   ```

3. **Use appropriate field behaviors:**
   - `REQUIRED`: Field must be provided
   - `OPTIONAL`: Field is optional
   - `OUTPUT_ONLY`: Field is read-only

## 🚀 Performance Optimization

### Database Optimization

1. **Use connection pooling:**

   ```go
   config, _ := pgxpool.ParseConfig(databaseURL)
   config.MaxConns = 25
   config.MinConns = 5
   ```

2. **Optimize queries:**

   ```sql
   -- Use indexes
   CREATE INDEX idx_contracts_customer_bin ON contracts(customer_bin);
   
   -- Use LIMIT for pagination
   SELECT * FROM contracts ORDER BY id LIMIT 20 OFFSET 40;
   ```

### API Performance

1. **Use streaming for large datasets:**

   ```protobuf
   rpc StreamContracts(StreamRequest) returns (stream Contract);
   ```

2. **Implement pagination:**

   ```go
   func (s *Service) GetContracts(ctx context.Context, req *pb.GetContractsRequest) (*pb.GetContractsResponse, error) {
       offset := (req.Page - 1) * req.Limit
       contracts, err := s.repo.GetContracts(ctx, req.Limit, offset)
       // ...
   }
   ```

## 📚 Additional Resources

### Documentation

- [Protocol Buffers Guide](https://developers.google.com/protocol-buffers)
- [gRPC Go Documentation](https://grpc.io/docs/languages/go/)
- [PostgreSQL Documentation](https://www.postgresql.org/docs/)

### Tools

- [Evans](https://github.com/ktr0731/evans) - gRPC client
- [Postman](https://www.postman.com/) - API testing
- [pgAdmin](https://www.pgadmin.org/) - PostgreSQL administration

### Best Practices

- [Effective Go](https://golang.org/doc/effective_go.html)
- [Go Code Review Comments](https://github.com/golang/go/wiki/CodeReviewComments)
- [gRPC Best Practices](https://grpc.io/docs/guides/best-practices/)

This development guide should provide you with everything you need to get started contributing to the DACA API project. If you encounter any issues or have questions, refer to the troubleshooting section or contact the development team.
