# DACA API Architecture Overview

## 🏗️ System Architecture

The DACA API follows a microservices-inspired modular architecture built with Go, using gRPC for internal communication and providing both gRPC and REST endpoints for external clients.

### High-Level Architecture

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│   Client Apps   │    │   Web Frontend  │    │  External APIs  │
└─────────┬───────┘    └─────────┬───────┘    └─────────┬───────┘
          │                      │                      │
          └──────────────────────┼──────────────────────┘
                                 │
                    ┌─────────────────────────┐
                    │    API Gateway/Proxy    │
                    │  (HTTP + gRPC Gateway)  │
                    └─────────────┬───────────┘
                                  │
                    ┌─────────────────────────┐
                    │     DACA API Server     │
                    │                         │
                    │  ┌─────────────────┐   │
                    │  │  Auth Service   │   │
                    │  ├─────────────────┤   │
                    │  │ Contract Diff   │   │
                    │  ├─────────────────┤   │
                    │  │ Customer-Pair   │   │
                    │  ├─────────────────┤   │
                    │  │ Dumping Contracts│   │
                    │  ├─────────────────┤   │
                    │  │ Problematic     │   │
                    │  ├─────────────────┤   │
                    │  │ Unload Excel    │   │
                    │  ├─────────────────┤   │
                    │  │ Telegram Bot    │   │
                    │  └─────────────────┘   │
                    └─────────────┬───────────┘
                                  │
          ┌───────────────────────┼───────────────────────┐
          │                       │                       │
    ┌─────────────┐     ┌─────────────┐        ┌─────────────┐
    │ PostgreSQL  │     │ Background  │        │   MinIO     │
    │  Database   │     │ Services    │        │ S3 Storage  │
    │             │     │ + Telegram  │        │             │
    └─────────────┘     │   Bot       │        └─────────────┘
                        └─────────────┘
                               │
                        ┌─────────────┐
                        │ HashiCorp   │
                        │   Vault     │
                        │ (Secrets)   │
                        └─────────────┘
```

## 🔧 Technology Stack

### Core Technologies

| Component | Technology | Purpose |
|-----------|-----------|---------|
| **Runtime** | Go 1.24+ | High-performance backend services |
| **API Framework** | gRPC + gRPC-Gateway | Dual API support (gRPC/REST) |
| **Database** | PostgreSQL | Primary data storage |
| **Storage** | MinIO (S3-compatible) | File storage for exports |
| **Authentication** | JWT | Stateless authentication |
| **Secrets** | HashiCorp Vault | Secure storage for temporary data |
| **Notifications** | Telegram Bot API | Real-time user notifications |
| **Migration** | Goose | Database schema management |
| **Documentation** | OpenAPI/Swagger | API documentation |

### Key Libraries

| Library | Purpose | Version |
|---------|---------|---------|
| `grpc-ecosystem/grpc-gateway/v2` | HTTP/gRPC translation | v2.23.0 |
| `jackc/pgx/v5` | PostgreSQL driver | v5.7.1 |
| `golang-jwt/jwt/v5` | JWT authentication | v5.2.1 |
| `minio/minio-go/v7` | S3-compatible storage | v7.0.77 |
| `xuri/excelize/v2` | Excel file generation | v2.8.1 |
| `rs/zerolog` | Structured logging | v1.33.0 |
| `rs/cors` | CORS handling | v1.11.1 |
| `hashicorp/vault/api` | Vault client | v1.14.0 |

## 📊 Data Flow Architecture

### Request Processing Flow

```
1. Client Request → HTTP/gRPC Gateway
2. Authentication Middleware → JWT Validation
3. Authorization Check → Role/Region Permissions
4. Service Layer → Business Logic Processing
5. Repository Layer → Database Operations
6. Response Serialization → JSON/Protobuf
7. Client Response ← Formatted Response
```

### Background Processing Flow

```
1. Cron Scheduler → Job Triggers
2. Job Execution → Data Processing
3. Database Updates → Batch Operations
4. File Generation → Excel/Reports
5. S3 Upload → Persistent Storage
6. Status Updates → Job Completion
```

## 🏛️ Service Architecture

### Core Services

#### 1. Authentication Service (`auth/v1`)

- **Purpose**: User authentication, authorization, and session management
- **Key Features**:
  - JWT-based authentication
  - Role-based access control (RBAC)
  - Regional permissions
  - User registration and management
- **Endpoints**: Login, Register, Token validation, Role management

#### 2. Contract Diff Service (`contract_diff/v1`)

- **Purpose**: Contract comparison and difference analysis
- **Key Features**:
  - Contract version comparison
  - Change detection algorithms
  - Historical tracking
  - Detailed diff reporting
- **Data Sources**: Contract database, historical records

#### 3. Customer-Supplier Pair Service (`customer_supplier_pair/v1`)

- **Purpose**: Business relationship analysis and monitoring
- **Key Features**:
  - Relationship mapping
  - Performance metrics
  - Risk assessment
  - Status tracking
- **Analytics**: Percentage calculations, count metrics

#### 4. Dumping Contracts Service (`dumping_contracts/v1`)

- **Purpose**: Detection and analysis of contract dumping practices
- **Key Features**:
  - Dumping percentage calculations
  - Contract sum analysis
  - Trade method categorization
  - Compliance monitoring
- **Algorithms**: Statistical analysis, pattern detection

#### 5. Problematic Contracts Service (`problematic_contracts/v1`)

- **Purpose**: Identification and management of contract issues
- **Key Features**:
  - Issue detection algorithms
  - Risk scoring
  - Status management
  - Resolution tracking
- **Monitoring**: Payment analysis, contract validation

#### 6. Excel Unload Service (`unload_excel/v1`)

- **Purpose**: Data export and report generation
- **Key Features**:
  - Customizable data exports
  - Background processing
  - Priority queuing
  - Download management
- **Formats**: Excel (XLSX), CSV support
- **Notifications**: Telegram integration for status updates

#### 7. Telegram Service (`telegram/v1`)

- **Purpose**: Real-time notifications and user account linking
- **Key Features**:
  - Secure account linking with temporary codes
  - Automated status notifications
  - Multi-language bot interface
  - Integration with all major workflows
- **Security**: Vault-based temporary code storage

### Shared Components

#### Shared Models (`shared/v1`)

- Common data structures
- Pagination helpers
- Sorting and filtering
- Status enumerations
- Regional data types

## 🗄️ Database Design

### Database Schema Overview

```
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│    contracts    │    │   companies     │    │     users       │
├─────────────────┤    ├─────────────────┤    ├─────────────────┤
│ id (PK)         │    │ id (PK)         │    │ id (PK)         │
│ contract_number │    │ bin             │    │ username        │
│ customer_bin    │    │ name            │    │ password_hash   │
│ supplier_bin    │    │ full_name       │    │ name            │
│ contract_sum    │    │ region_id       │    │ regions[]       │
│ fakt_sum        │    └─────────────────┘    │ roles[]         │
│ crdate          │                           │ created_at      │
│ ...             │                           └─────────────────┘
└─────────────────┘
         │
         ├─── contract_payments
         ├─── contract_plans
         ├─── acts
         └─── indicator_events
```

### Key Tables

| Table | Purpose | Key Fields |
|-------|---------|------------|
| `contracts` | Core contract data | id, contract_number, bins, sums |
| `companies` | Customer/supplier info | bin, name, region_id |
| `users` | Authentication data | username, roles, regions |
| `customer_supplier_pairs` | Relationship mapping | customer_bin, supplier_bin |
| `problematic_contracts` | Issue tracking | contract_id, status, reason |
| `dumping_contracts` | Dumping analysis | contract_id, percentage |
| `unload_requests` | Export jobs | status, priority, author |

## 🔐 Security Architecture

### Authentication Flow

```
1. User Login → Credentials Validation
2. JWT Generation → Access + Refresh Tokens
3. Token Storage → Client-side secure storage
4. Request Authentication → Bearer token validation
5. Authorization Check → Role/region permissions
6. Resource Access → Scoped data access
```

### Authorization Levels

| Role | Permissions | Data Access |
|------|-------------|-------------|
| **Admin** | Full system access | All regions, all data |
| **User** | Standard operations | Assigned regions only |
| **Viewer** | Read-only access | Limited data scope |

### Security Features

- **JWT Authentication**: Stateless token-based auth
- **Role-Based Access**: Granular permission control
- **Regional Restrictions**: Geographic data isolation
- **CORS Protection**: Cross-origin request filtering
- **Input Validation**: Protobuf schema validation
- **SQL Injection Prevention**: Parameterized queries

## 🚀 Deployment Architecture

### Container Strategy

```
┌─────────────────────────────────────────────────────────────┐
│                      Docker Compose                        │
├─────────────────┬─────────────────┬─────────────────────────┤
│   API Service   │   Cron Jobs     │      Dependencies       │
│                 │                 │                         │
│ ┌─────────────┐ │ ┌─────────────┐ │ ┌─────────────────────┐ │
│ │ HTTP Server │ │ │ Background  │ │ │ PostgreSQL Database │ │
│ │ :7000       │ │ │ Processing  │ │ │ :5432               │ │
│ └─────────────┘ │ └─────────────┘ │ └─────────────────────┘ │
│ ┌─────────────┐ │                 │ ┌─────────────────────┐ │
│ │ gRPC Server │ │                 │ │ MinIO S3 Storage    │ │
│ │ :7002       │ │                 │ │ :9000/:9001         │ │
│ └─────────────┘ │                 │ └─────────────────────┘ │
└─────────────────┴─────────────────┴─────────────────────────┘
```

### Environment Configuration

| Environment | Purpose | Configuration |
|-------------|---------|---------------|
| **Development** | Local development | Docker Compose, hot-reload |
| **Testing** | CI/CD pipeline | Isolated database, mocks |
| **Staging** | Pre-production | Production-like config |
| **Production** | Live system | High availability, monitoring |

## 📈 Performance Considerations

### Optimization Strategies

1. **Database Optimization**
   - Connection pooling with pgx
   - Query optimization with proper indexing
   - Batch operations for bulk data processing

2. **Caching Strategy**
   - In-memory caching for frequently accessed data
   - Redis integration for distributed caching (future)

3. **API Performance**
   - gRPC for high-performance internal communication
   - Protocol Buffers for efficient serialization
   - Streaming support for large datasets

4. **Background Processing**
   - Asynchronous job processing
   - Priority queuing for exports
   - Graceful shutdown handling

### Monitoring & Observability

- **Structured Logging**: zerolog for JSON-formatted logs
- **Health Checks**: Built-in health endpoints
- **Metrics Collection**: Ready for Prometheus integration
- **Error Tracking**: Comprehensive error handling
- **Request Tracing**: Request ID tracking

## 🔄 Development Workflow

### Code Generation

```
Protocol Buffers → Go Code Generation → gRPC Services + HTTP Gateway
     ↓                    ↓                        ↓
  .proto files     →   .pb.go files     →    API Endpoints
```

### Build Process

1. **Code Generation**: `make generate`
2. **Testing**: `make test`
3. **Linting**: `make lint`
4. **Building**: `make build`
5. **Deployment**: `make deploy`

### Project Structure

```
daca-api/
├── api/                    # Protocol Buffer definitions
├── cmd/api/               # Main application entry point
├── cmd/cronjobs/          # Background job processors
├── internal/              # Internal application code
│   ├── app/              # Application services
│   ├── repository/       # Data access layer
│   ├── model/           # Data models
│   └── pb/              # Generated protobuf code
├── config/               # Configuration files
├── migrations/           # Database migrations
├── vendor.protogen/      # Vendored protobuf dependencies
└── docs/                # Documentation
```

This architecture provides a solid foundation for scalable, maintainable, and secure contract analysis system with clear separation of concerns and robust data processing capabilities.
