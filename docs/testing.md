# Testing Guide

This document outlines testing strategies, practices, and tools used in the DACA API project.

## Testing Strategy

The DACA API follows a comprehensive testing approach with multiple layers:

1. **Unit Tests** - Individual component testing
2. **Integration Tests** - Service and database integration
3. **API Tests** - End-to-end API testing
4. **Contract Tests** - gRPC service contract validation
5. **Performance Tests** - Load and stress testing

## Test Structure

### Directory Organization

```
├── internal/
│   ├── service/
│   │   └── auth/
│   │       ├── service.go
│   │       ├── service_test.go
│   │       └── mocks/
│   │           └── repository_mock.go
│   └── repository/
│       └── auth/
│           ├── repository.go
│           └── repository_test.go
├── tests/
│   ├── integration/
│   ├── api/
│   └── performance/
└── testdata/
    ├── fixtures/
    └── migrations/
```

## Unit Testing

### Test Framework

The project uses Go's built-in testing framework with additional libraries:

- **testify** - Assertions and test suites
- **minimock** - Mock generation
- **sqlmock** - Database mocking

### Writing Unit Tests

#### Service Layer Tests

```go
package auth

import (
    "context"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestService_Authenticate(t *testing.T) {
    ctx := context.Background()
    
    t.Run("successful authentication", func(t *testing.T) {
        // Arrange
        mockRepo := NewRepositoryMock(t)
        mockRepo.GetUserByCredentialsMock.
            Expect(ctx, "user@example.com", "password").
            Return(&models.User{ID: 1, Email: "user@example.com"}, nil)
        
        service := NewService(mockRepo)
        
        // Act
        user, token, err := service.Authenticate(ctx, "user@example.com", "password")
        
        // Assert
        require.NoError(t, err)
        assert.NotEmpty(t, token)
        assert.Equal(t, "user@example.com", user.Email)
    })
    
    t.Run("invalid credentials", func(t *testing.T) {
        // Arrange
        mockRepo := NewRepositoryMock(t)
        mockRepo.GetUserByCredentialsMock.
            Expect(ctx, "user@example.com", "wrong-password").
            Return(nil, ErrInvalidCredentials)
        
        service := NewService(mockRepo)
        
        // Act
        user, token, err := service.Authenticate(ctx, "user@example.com", "wrong-password")
        
        // Assert
        assert.Error(t, err)
        assert.Nil(t, user)
        assert.Empty(t, token)
        assert.Equal(t, ErrInvalidCredentials, err)
    })
}
```

#### Repository Layer Tests

```go
package auth

import (
    "context"
    "database/sql"
    "testing"
    "github.com/DATA-DOG/go-sqlmock"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestRepository_GetUserByCredentials(t *testing.T) {
    db, mock, err := sqlmock.New()
    require.NoError(t, err)
    defer db.Close()
    
    ctx := context.Background()
    repo := NewRepository(db)
    
    t.Run("user found", func(t *testing.T) {
        // Arrange
        rows := sqlmock.NewRows([]string{"id", "email", "password_hash"}).
            AddRow(1, "user@example.com", "hash")
        
        mock.ExpectQuery(`SELECT id, email, password_hash FROM users`).
            WithArgs("user@example.com").
            WillReturnRows(rows)
        
        // Act
        user, err := repo.GetUserByEmail(ctx, "user@example.com")
        
        // Assert
        require.NoError(t, err)
        assert.Equal(t, int64(1), user.ID)
        assert.Equal(t, "user@example.com", user.Email)
        assert.NoError(t, mock.ExpectationsWereMet())
    })
    
    t.Run("user not found", func(t *testing.T) {
        // Arrange
        mock.ExpectQuery(`SELECT id, email, password_hash FROM users`).
            WithArgs("nonexistent@example.com").
            WillReturnError(sql.ErrNoRows)
        
        // Act
        user, err := repo.GetUserByEmail(ctx, "nonexistent@example.com")
        
        // Assert
        assert.Error(t, err)
        assert.Nil(t, user)
        assert.Equal(t, ErrUserNotFound, err)
        assert.NoError(t, mock.ExpectationsWereMet())
    })
}
```

### Mock Generation

The project uses `minimock` for generating mocks:

```go
//go:generate minimock -i Repository -o ./mocks -s "_mock.go"
type Repository interface {
    GetUserByEmail(ctx context.Context, email string) (*models.User, error)
    CreateUser(ctx context.Context, user models.User) error
}
```

Generate mocks:

```bash
go generate ./...
```

## Integration Testing

### Database Integration Tests

```go
package integration

import (
    "context"
    "testing"
    "github.com/stretchr/testify/suite"
    "github.com/testcontainers/testcontainers-go"
    "github.com/testcontainers/testcontainers-go/modules/postgres"
)

type AuthServiceIntegrationSuite struct {
    suite.Suite
    ctx       context.Context
    db        *sql.DB
    container *postgres.PostgreSQLContainer
    service   *auth.Service
}

func (s *AuthServiceIntegrationSuite) SetupSuite() {
    s.ctx = context.Background()
    
    // Start PostgreSQL container
    container, err := postgres.RunContainer(s.ctx,
        testcontainers.WithImage("postgres:15"),
        postgres.WithDatabase("testdb"),
        postgres.WithUsername("test"),
        postgres.WithPassword("test"),
    )
    s.Require().NoError(err)
    s.container = container
    
    // Connect to database
    connStr, err := container.ConnectionString(s.ctx)
    s.Require().NoError(err)
    
    s.db, err = sql.Open("postgres", connStr)
    s.Require().NoError(err)
    
    // Run migrations
    err = runMigrations(s.db)
    s.Require().NoError(err)
    
    // Initialize service
    repo := auth.NewRepository(s.db)
    s.service = auth.NewService(repo)
}

func (s *AuthServiceIntegrationSuite) TearDownSuite() {
    if s.db != nil {
        s.db.Close()
    }
    if s.container != nil {
        s.container.Terminate(s.ctx)
    }
}

func (s *AuthServiceIntegrationSuite) TestCreateAndAuthenticateUser() {
    // Create user
    user := models.User{
        Email:    "test@example.com",
        Password: "password123",
    }
    
    err := s.service.CreateUser(s.ctx, user)
    s.Require().NoError(err)
    
    // Authenticate user
    authUser, token, err := s.service.Authenticate(s.ctx, "test@example.com", "password123")
    s.Require().NoError(err)
    s.NotEmpty(token)
    s.Equal("test@example.com", authUser.Email)
}

func TestAuthServiceIntegration(t *testing.T) {
    suite.Run(t, new(AuthServiceIntegrationSuite))
}
```

## API Testing

### gRPC API Tests

```go
package api

import (
    "context"
    "testing"
    "google.golang.org/grpc"
    "google.golang.org/grpc/credentials/insecure"
    pb "github.com/DACA-Project/daca-api/internal/pb/auth/v1"
)

func TestAuthAPI(t *testing.T) {
    // Connect to test server
    conn, err := grpc.Dial("localhost:9090", 
        grpc.WithTransportCredentials(insecure.NewCredentials()))
    require.NoError(t, err)
    defer conn.Close()
    
    client := pb.NewAuthServiceClient(conn)
    ctx := context.Background()
    
    t.Run("login success", func(t *testing.T) {
        req := &pb.LoginRequest{
            Email:    "test@example.com",
            Password: "password123",
        }
        
        resp, err := client.Login(ctx, req)
        require.NoError(t, err)
        assert.NotEmpty(t, resp.Token)
        assert.NotNil(t, resp.User)
    })
    
    t.Run("login failure", func(t *testing.T) {
        req := &pb.LoginRequest{
            Email:    "test@example.com",
            Password: "wrong-password",
        }
        
        resp, err := client.Login(ctx, req)
        assert.Error(t, err)
        assert.Nil(t, resp)
    })
}
```

### REST API Tests

```go
package api

import (
    "bytes"
    "encoding/json"
    "net/http"
    "net/http/httptest"
    "testing"
    "github.com/stretchr/testify/assert"
    "github.com/stretchr/testify/require"
)

func TestContractDiffAPI(t *testing.T) {
    server := setupTestServer()
    
    t.Run("get contract diffs", func(t *testing.T) {
        reqBody := map[string]interface{}{
            "limit":  10,
            "offset": 0,
        }
        
        body, _ := json.Marshal(reqBody)
        req := httptest.NewRequest("POST", "/v1/contract_diffs", bytes.NewReader(body))
        req.Header.Set("Content-Type", "application/json")
        req.Header.Set("Authorization", "Bearer "+getTestToken())
        
        recorder := httptest.NewRecorder()
        server.ServeHTTP(recorder, req)
        
        assert.Equal(t, http.StatusOK, recorder.Code)
        
        var response map[string]interface{}
        err := json.Unmarshal(recorder.Body.Bytes(), &response)
        require.NoError(t, err)
        
        assert.Contains(t, response, "contractDiffs")
        assert.Contains(t, response, "totalCount")
    })
}
```

## Test Data Management

### Test Fixtures

```go
// testdata/fixtures/users.go
package fixtures

import "github.com/DACA-Project/daca-api/internal/models"

var TestUsers = []models.User{
    {
        ID:       1,
        Email:    "admin@example.com",
        Password: "admin123",
        Role:     models.RoleAdmin,
    },
    {
        ID:       2,
        Email:    "user@example.com",
        Password: "user123",
        Role:     models.RoleUser,
    },
}

func CreateTestUser() models.User {
    return models.User{
        Email:    "test@example.com",
        Password: "test123",
        Role:     models.RoleUser,
    }
}
```

### Database Seeding

```go
package testutil

func SeedDatabase(db *sql.DB) error {
    for _, user := range fixtures.TestUsers {
        _, err := db.Exec(`
            INSERT INTO users (email, password_hash, role) 
            VALUES ($1, $2, $3)`,
            user.Email, hashPassword(user.Password), user.Role)
        if err != nil {
            return err
        }
    }
    return nil
}

func CleanDatabase(db *sql.DB) error {
    tables := []string{"users", "contracts", "contract_diffs"}
    for _, table := range tables {
        _, err := db.Exec("TRUNCATE TABLE " + table + " CASCADE")
        if err != nil {
            return err
        }
    }
    return nil
}
```

## Performance Testing

### Load Testing with Artillery

```yaml
# tests/performance/load-test.yml
config:
  target: http://localhost:8080
  phases:
    - duration: 60
      arrivalRate: 10
    - duration: 120
      arrivalRate: 50
  processor: "./processor.js"

scenarios:
  - name: "Contract API Load Test"
    weight: 70
    flow:
      - post:
          url: "/v1/auth/login"
          json:
            email: "test@example.com"
            password: "password123"
          capture:
            - json: "$.token"
              as: "token"
      - post:
          url: "/v1/contract_diffs"
          headers:
            Authorization: "Bearer {{ token }}"
          json:
            limit: 50
            offset: 0
```

### Benchmark Tests

```go
package service

import (
    "context"
    "testing"
)

func BenchmarkContractDiffService_GetContractDiffs(b *testing.B) {
    service := setupBenchmarkService()
    ctx := context.Background()
    filter := models.GetIndicatorFilter{
        Limit:  100,
        Offset: 0,
    }
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, _, err := service.GetContractDiffs(ctx, filter)
        if err != nil {
            b.Fatal(err)
        }
    }
}

func BenchmarkRepository_GetContracts(b *testing.B) {
    repo := setupBenchmarkRepository()
    ctx := context.Background()
    
    b.ResetTimer()
    for i := 0; i < b.N; i++ {
        _, err := repo.GetContracts(ctx, 100, 0)
        if err != nil {
            b.Fatal(err)
        }
    }
}
```

## Test Configuration

### Test Environment Variables

```bash
# Test database configuration
export TEST_DB_HOST=localhost
export TEST_DB_PORT=5432
export TEST_DB_USER=test_user
export TEST_DB_PASSWORD=test_password
export TEST_DB_NAME=test_dacadb

# Test MinIO configuration
export TEST_MINIO_ENDPOINT=localhost:9000
export TEST_MINIO_ACCESS_KEY=testkey
export TEST_MINIO_SECRET_KEY=testsecret

# Test API configuration
export TEST_API_PORT=8081
export TEST_AUTH_SECRET=test_secret_key
```

### Test Configuration File

```yaml
# config/test_config.yaml
database:
  user: test_user
  password: test_password
  host: localhost
  port: 5432
  dbname: test_dacadb

api:
  base_url: http://localhost:8081
  token: test_token

auth_secret_key: test_secret_key

minio:
  endpoint: localhost:9000
  access_key: testkey
  secret_key: testsecret
  bucket: test-bucket
  public_url: http://localhost:9000

cron:
  sync_contracts_enabled: false
  process_contracts_diff_enabled: false
  fetch_contracts_batch_size: 10
  save_contracts_batch_size: 5
```

## Running Tests

### Task Commands

```bash
# Run all tests with coverage
make test

# Run tests in watch mode
make test:watch

# Run specific test package
go test ./internal/service/auth/...

# Run tests with verbose output
go test -v ./...

# Run benchmarks
go test -bench=. ./...

# Run integration tests only
go test -tags=integration ./tests/integration/...

# Generate coverage report
make test:coverage
```

### Test Tags

Use build tags to separate different types of tests:

```go
//go:build integration
// +build integration

package integration

// Integration tests here
```

```go
//go:build unit
// +build unit

package service

// Unit tests here
```

## Continuous Integration

### GitHub Actions Workflow

```yaml
# .github/workflows/test.yml
name: Tests

on: [push, pull_request]

jobs:
  test:
    runs-on: ubuntu-latest
    
    services:
      postgres:
        image: postgres:15
        env:
          POSTGRES_PASSWORD: test
          POSTGRES_USER: test
          POSTGRES_DB: test_dacadb
        options: >-
          --health-cmd pg_isready
          --health-interval 10s
          --health-timeout 5s
          --health-retries 5
    
    steps:
      - uses: actions/checkout@v3
      
      - name: Set up Go
        uses: actions/setup-go@v3
        with:
          go-version: 1.21
      
      - name: Cache dependencies
        uses: actions/cache@v3
        with:
          path: ~/go/pkg/mod
          key: ${{ runner.os }}-go-${{ hashFiles('**/go.sum') }}
      
      - name: Install dependencies
        run: go mod download
      
      - name: Run tests
        run: make test
        env:
          TEST_DB_HOST: localhost
          TEST_DB_PORT: 5432
          TEST_DB_USER: test
          TEST_DB_PASSWORD: test
          TEST_DB_NAME: test_dacadb
      
      - name: Upload coverage
        uses: codecov/codecov-action@v3
        with:
          files: ./coverage/coverage.out
```

## Best Practices

### Testing Best Practices

1. **Write tests first** (TDD approach when possible)
2. **Use descriptive test names** that explain the scenario
3. **Follow the AAA pattern** (Arrange, Act, Assert)
4. **Test edge cases** and error conditions
5. **Keep tests independent** and isolated
6. **Use table-driven tests** for multiple scenarios
7. **Mock external dependencies** appropriately
8. **Test both success and failure paths**

### Code Coverage

- Aim for **80%+ code coverage**
- Focus on **critical business logic**
- Don't chase 100% coverage at expense of quality
- Use coverage reports to identify untested code paths

### Test Maintenance

1. **Keep tests up to date** with code changes
2. **Refactor tests** when refactoring code
3. **Remove obsolete tests** promptly
4. **Document complex test scenarios**
5. **Review test failures** in CI promptly
