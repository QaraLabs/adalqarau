# DACA API Services Documentation

This directory contains comprehensive documentation for all services in the DACA API system. Each service provides specific functionality for contract analysis, data processing, and user management.

## Available Services

### Core Business Services

#### [Authentication Service](./auth-service.md)

User authentication and authorization management.

**Key Features:**

- JWT-based authentication
- Role-based access control (RBAC)
- Regional permissions
- User session management

**Endpoints:** `/v1/auth/login`, `/v1/auth/refresh`, `/v1/auth/validate`

---

#### [Contract Diff Service](./contract-diff-service.md)

Contract comparison and difference analysis.

**Key Features:**

- Contract change detection
- Version comparison
- Difference reporting
- Status management

**Endpoints:** `/v1/contract_diff/*`

---

#### [Customer-Supplier Pair Service](./customer-supplier-pair-service.md)

Business relationship mapping and analysis.

**Key Features:**

- Customer-supplier relationship tracking
- Transaction analysis
- Business partner management
- Regional filtering

**Endpoints:** `/v1/customer_supplier_pairs/*`

---

#### [Dumping Contracts Service](./dumping-contracts-service.md)

Anti-dumping detection and contract analysis.

**Key Features:**

- Anti-dumping detection algorithms
- Threshold-based analysis
- Contract pricing validation
- Trade method analysis

**Endpoints:** `/v1/dumping_contracts/*`

---

#### [Problematic Contracts Service](./problematic-contracts-service.md)

Contract issue identification and management.

**Key Features:**

- Automated problem detection
- Issue classification
- Resolution tracking
- Risk assessment

**Endpoints:** `/v1/problematic_contracts/*`

---

#### [Unload Excel Service](./unload-excel-service.md)

Data export and Excel file generation.

**Key Features:**

- Asynchronous Excel generation
- Multiple data indicators support
- Priority queue processing
- S3 storage integration
- Background processing

**Endpoints:** `/v1/unload/*`

## Service Integration Map

```
┌─────────────────┐
│   Auth Service  │ ──── Provides authentication for all services
└─────────────────┘
         │
         ▼
┌─────────────────┐    ┌─────────────────┐    ┌─────────────────┐
│ Contract Diff   │◄───┤ Unload Excel    │────► Customer-Pair  │
└─────────────────┘    │    Service      │    └─────────────────┘
         │              └─────────────────┘             │
         ▼                       │                      ▼
┌─────────────────┐              ▼              ┌─────────────────┐
│ Problematic     │◄─────────────────────────────┤ Dumping         │
│ Contracts       │                              │ Contracts       │
└─────────────────┘                              └─────────────────┘
```

## Common Patterns

### Authentication

All services (except authentication endpoints) require JWT Bearer tokens:

```
Authorization: Bearer <access_token>
```

### Pagination

Most list endpoints support pagination:

```json
{
  "page": 1,
  "limit": 20
}
```

### Filtering

Services support various filtering options:

```json
{
  "year": 2024,
  "search_text": {
    "text": "search term",
    "columns": ["field1", "field2"]
  },
  "sort_criteria": [
    {
      "field": "field_name",
      "direction": "ASC"
    }
  ]
}
```

### Status Management

Most services use indicator status for workflow management:

- `INDICATOR_STATUS_PENDING`: Awaiting review
- `INDICATOR_STATUS_APPROVED`: Approved after review
- `INDICATOR_STATUS_REJECTED`: Rejected with reason

## Technology Stack

### Core Technologies

- **Language**: Go (Golang)
- **API Protocols**: gRPC + HTTP/REST (via gRPC-Gateway)
- **Database**: PostgreSQL
- **Storage**: S3-compatible (MinIO)
- **Authentication**: JWT tokens

### Data Formats

- **Request/Response**: Protocol Buffers (protobuf) for gRPC, JSON for REST
- **File Generation**: Excel (XLSX) files
- **Configuration**: YAML

## Development Guidelines

### Adding a New Service

1. **Define Protocol Buffers**

   ```bash
   # Create proto file in api/{service}/v1/
   touch api/my_service/v1/my_service.proto
   ```

2. **Generate Code**

   ```bash
   make generate
   ```

3. **Implement Service**

   ```bash
   # Create service implementation
   mkdir -p internal/service/my_service
   mkdir -p internal/app/my_service
   ```

4. **Add Documentation**

   ```bash
   # Create service documentation
   touch docs/services/my-service-service.md
   ```

5. **Update Navigation**
   - Add service to `docs/README.md`
   - Update `docs/api-reference.md`
   - Update `docs/architecture.md`

### Documentation Standards

Each service documentation should include:

- **Overview**: Purpose and key features
- **API Reference**: Complete endpoint documentation
- **Data Models**: Request/response structures
- **Business Logic**: Core algorithms and workflows
- **Configuration**: Environment variables and settings
- **Integration**: Dependencies and interfaces
- **Usage Examples**: Code samples for gRPC and REST
- **Testing**: Test strategies and examples
- **Performance**: Optimization and scaling considerations

## Support

For questions about specific services:

1. **Check Service Documentation**: Detailed information for each service
2. **API Reference**: Complete endpoint documentation at `docs/api-reference.md`
3. **Architecture Overview**: System design at `docs/architecture.md`
4. **Troubleshooting Guide**: Common issues at `docs/troubleshooting.md`
5. **Development Guide**: Setup instructions at `docs/development.md`

---

**Last Updated**: May 31, 2025  
**Maintainer**: DACA Development Team
