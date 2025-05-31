# API Reference

This document provides comprehensive documentation for all DACA API endpoints, including both gRPC and REST interfaces.

## 📋 Overview

The DACA API provides dual interface support:

- **gRPC**: High-performance binary protocol for internal services
- **REST**: HTTP/JSON interface for web clients and external integrations

All REST endpoints are automatically generated from gRPC service definitions using gRPC-Gateway.

## 🔐 Authentication

### Authentication Methods

All API endpoints (except login/register) require authentication using JWT Bearer tokens.

```http
Authorization: Bearer <access_token>
```

### Token Management

| Endpoint | Method | Purpose |
|----------|--------|---------|
| `/v1/auth/login` | POST | Obtain access and refresh tokens |
| `/v1/auth/refresh` | POST | Refresh expired access token |
| `/v1/auth/validate` | POST | Validate token and get user info |

## 🔧 Common Parameters

### Pagination Parameters

| Parameter | Type | Description | Default |
|-----------|------|-------------|---------|
| `page` | int32 | Page number (1-based) | 1 |
| `limit` | int32 | Items per page | 20 |

### Sorting Parameters

```json
{
  "sort_criteria": [
    {
      "field_name": "customer_bin",
      "sort_order": "SORT_ORDER_ASC"
    }
  ]
}
```

**Sort Orders:**

- `SORT_ORDER_UNSPECIFIED`
- `SORT_ORDER_ASC`
- `SORT_ORDER_DESC`

### Search Parameters

```json
{
  "search_text": {
    "customer": "search_term",
    "supplier": "search_term",
    "id": "search_term"
  }
}
```

## 🔑 Authentication Service

### Login

Authenticate user and obtain access tokens.

**REST Endpoint:** `POST /v1/auth/login`

**Request:**

```json
{
  "username": "admin",
  "password": "password123"
}
```

**Response:**

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIs...",
  "expires_in": 3600,
  "regions": [1, 2, 3],
  "username": "admin",
  "name": "Administrator",
  "roles": ["USER_ROLE_ADMIN"]
}
```

### Register

Create a new user account.

**REST Endpoint:** `POST /v1/auth/register`

**Request:**

```json
{
  "username": "newuser",
  "password": "password123",
  "name": "New User",
  "regions": [1, 2],
  "roles": ["USER_ROLE_USER"]
}
```

### Refresh Token

Obtain a new access token using refresh token.

**REST Endpoint:** `POST /v1/auth/refresh`

**Request:**

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Validate Token

Validate access token and get user information.

**REST Endpoint:** `POST /v1/auth/validate`

**Request:**

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIs..."
}
```

### Set User Roles (Admin Only)

Update user roles.

**REST Endpoint:** `PUT /v1/auth/users/{username}/roles`

**Request:**

```json
{
  "roles": ["USER_ROLE_ADMIN", "USER_ROLE_USER"]
}
```

## 📊 Contract Diff Service

### Get Contract Diffs

Retrieve contract differences with filtering and pagination.

**REST Endpoint:** `GET /v1/contract-diffs`

**Query Parameters:**

- `page` (int32): Page number
- `limit` (int32): Items per page
- `year` (int32): Filter by year
- `search_text.customer` (string): Customer search
- `search_text.supplier` (string): Supplier search

**Response:**

```json
{
  "diffs": [
    {
      "id": "123",
      "old_contract": {
        "id": "456",
        "contract_sum": 1000000.00,
        "fakt_sum": 950000.00,
        "customer_bin": "123456789012",
        "supplier_bin": "987654321098"
      },
      "new_contract": {
        "id": "789",
        "contract_sum": 1100000.00,
        "fakt_sum": 1050000.00
      },
      "changes": [
        {
          "field": "contract_sum",
          "old_value": "1000000.00",
          "new_value": "1100000.00"
        }
      ]
    }
  ],
  "page": {
    "current_page": 1,
    "total_pages": 5,
    "total_count": 100,
    "current_limit": 20
  }
}
```

### Get Contract Diff by ID

Retrieve a specific contract diff.

**REST Endpoint:** `GET /v1/contract-diffs/{id}`

## 👥 Customer-Supplier Pair Service

### Get Customer-Supplier Pairs

Retrieve customer-supplier relationship data.

**REST Endpoint:** `GET /v1/customer-supplier-pairs`

**Query Parameters:**

- Standard pagination and search parameters
- `year` (int32): Filter by year

**Response:**

```json
{
  "pairs": [
    {
      "id": "123",
      "customer_bin": "123456789012",
      "supplier_bin": "987654321098",
      "count": 15,
      "customer_percentage": 45.5,
      "supplier_percentage": 12.3,
      "customer": {
        "pid": "1",
        "bin": "123456789012",
        "name": "Customer Company",
        "full_name": "Customer Company LLP"
      },
      "supplier": {
        "pid": "2",
        "bin": "987654321098",
        "name": "Supplier Company",
        "full_name": "Supplier Company JSC"
      }
    }
  ],
  "page": {
    "current_page": 1,
    "total_pages": 10,
    "total_count": 200,
    "current_limit": 20
  }
}
```

### Update Customer-Supplier Pair

Update the status of a customer-supplier pair.

**REST Endpoint:** `PUT /v1/customer-supplier-pairs/{id}`

**Request:**

```json
{
  "status": "INDICATOR_STATUS_DONE",
  "reason": "Analysis completed successfully"
}
```

### Get Customer-Supplier Pair by ID

Retrieve a specific pair.

**REST Endpoint:** `GET /v1/customer-supplier-pairs/{id}`

## 🚨 Problematic Contracts Service

### Get Problematic Contracts

Retrieve contracts flagged as problematic.

**REST Endpoint:** `GET /v1/problematic-contracts`

**Query Parameters:**

- Standard pagination and search parameters
- `year` (int32): Filter by year
- `fakt_trade_method` (string): Filter by trade method

**Response:**

```json
{
  "contracts": [
    {
      "id": "123",
      "contract_number_sys": "CNT-2024-001",
      "crdate": "2024-01-15",
      "pay_date": "2024-03-15",
      "act_types": ["payment", "delivery"],
      "pay_sum": 500000.00,
      "customer": {
        "pid": "1",
        "bin": "123456789012",
        "name": "Customer Company"
      },
      "supplier": {
        "pid": "2",
        "bin": "987654321098",
        "name": "Supplier Company"
      },
      "region_id": 1,
      "fakt_trade_method": "electronic"
    }
  ],
  "page": {
    "current_page": 1,
    "total_pages": 8,
    "total_count": 150,
    "current_limit": 20
  }
}
```

### Update Problematic Contract

Update the status of a problematic contract.

**REST Endpoint:** `PUT /v1/problematic-contracts/{id}`

**Request:**

```json
{
  "status": "INDICATOR_STATUS_IN_PROGRESS",
  "reason": "Under investigation"
}
```

### Get Available Years

Get list of years available for problematic contracts.

**REST Endpoint:** `GET /v1/problematic-contracts/years`

**Response:**

```json
{
  "years": [2021, 2022, 2023, 2024]
}
```

### Get Trade Methods

Get list of available trade methods.

**REST Endpoint:** `GET /v1/problematic-contracts/fakt-trade-methods`

**Response:**

```json
{
  "fakt_trade_methods": ["electronic", "paper", "mixed"]
}
```

## 📉 Dumping Contracts Service

### Get Dumping Contracts

Retrieve contracts with dumping analysis.

**REST Endpoint:** `GET /v1/dumping-contracts`

**Query Parameters:**

- Standard pagination and search parameters
- `year` (int32): Filter by year
- `fakt_trade_method` (string): Filter by trade method

**Response:**

```json
{
  "contracts": [
    {
      "id": "123",
      "dumping_percentage": 15.5,
      "total_planned_sum": 1000000.00,
      "total_contract_sum": 1200000.00,
      "fakt_trade_method": "electronic",
      "customer": {
        "pid": "1",
        "bin": "123456789012",
        "name": "Customer Company"
      },
      "supplier": {
        "pid": "2",
        "bin": "987654321098",
        "name": "Supplier Company"
      }
    }
  ],
  "page": {
    "current_page": 1,
    "total_pages": 12,
    "total_count": 240,
    "current_limit": 20
  }
}
```

### Update Dumping Contract

Update the status of a dumping contract.

**REST Endpoint:** `PUT /v1/dumping-contracts/{id}`

### Get Available Years

**REST Endpoint:** `GET /v1/dumping-contracts/years`

### Get Trade Methods

**REST Endpoint:** `GET /v1/dumping-contracts/fakt-trade-methods`

## 📊 Excel Unload Service

### Get Unload List

Retrieve unload requests for a specific user.

**REST Endpoint:** `GET /v1/unload/{login}`

**Response:**

```json
{
  "unloads": [
    {
      "unload_id": "123",
      "author": "admin",
      "priority": "PRIORITY_HIGH",
      "request": {
        "page": 1,
        "limit": 1000,
        "is_fetch_all": true,
        "year": 2024
      },
      "status": "UNLOAD_STATUS_COMPLETED",
      "created_at": "2024-01-15T10:30:00Z",
      "updated_at": "2024-01-15T10:35:00Z",
      "indicator": "INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
    }
  ],
  "page": {
    "current_page": 1,
    "total_pages": 3,
    "total_count": 50,
    "current_limit": 20
  }
}
```

### Get All Unload List (Admin)

Retrieve all unload requests.

**REST Endpoint:** `GET /v1/unload/all`

### Create Unload Request

Create a new data unload request.

**REST Endpoint:** `POST /v1/unload`

**Request:**

```json
{
  "priority": "PRIORITY_NORMAL",
  "request": {
    "page": 1,
    "limit": 1000,
    "is_fetch_all": true,
    "year": 2024,
    "search_text": {
      "customer": "Company"
    },
    "sort_criteria": [
      {
        "field_name": "customer_bin",
        "sort_order": "SORT_ORDER_ASC"
      }
    ]
  },
  "author": "admin",
  "indicator": "INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
}
```

**Response:**

```json
{
  "unload_id": "456"
}
```

### Download Unload

Get download URL for completed unload.

**REST Endpoint:** `GET /v1/unload/{unload_id}/download`

**Response:**

```json
{
  "url": "https://minio.example.com/bucket/file.xlsx?token=..."
}
```

### Cancel Unload

Cancel a pending unload request.

**REST Endpoint:** `DELETE /v1/unload/{unload_id}`

## 📚 Common Data Types

### Indicator Status

```json
{
  "status": "INDICATOR_STATUS_IN_REVIEW" | "INDICATOR_STATUS_IN_PROGRESS" | "INDICATOR_STATUS_DONE" | "INDICATOR_STATUS_CANCELLED"
}
```

### Priority Levels

```json
{
  "priority": "PRIORITY_LOW" | "PRIORITY_NORMAL" | "PRIORITY_HIGH" | "PRIORITY_URGENT"
}
```

### Unload Status

```json
{
  "status": "UNLOAD_STATUS_PENDING" | "UNLOAD_STATUS_PROCESSING" | "UNLOAD_STATUS_COMPLETED" | "UNLOAD_STATUS_FAILED" | "UNLOAD_STATUS_CANCELLED"
}
```

### User Roles

```json
{
  "roles": ["USER_ROLE_ADMIN", "USER_ROLE_USER", "USER_ROLE_VIEWER"]
}
```

### Indicators

```json
{
  "indicator": "INDICATOR_CUSTOMER_SUPPLIER_PAIRS" | "INDICATOR_PROBLEMATIC_CONTRACTS" | "INDICATOR_DUMPING_CONTRACTS" | "INDICATOR_CONTRACT_DIFF"
}
```

## ❌ Error Responses

### Error Format

```json
{
  "error": {
    "code": "UNAUTHENTICATED",
    "message": "Invalid or expired token",
    "details": []
  }
}
```

### Common Error Codes

- `UNAUTHENTICATED`: Authentication required or invalid
- `PERMISSION_DENIED`: Insufficient permissions
- `NOT_FOUND`: Resource not found
- `INVALID_ARGUMENT`: Invalid request parameters
- `INTERNAL`: Internal server error
- `UNAVAILABLE`: Service temporarily unavailable

## 🔧 Client Examples

### cURL Examples

**Login:**

```bash
curl -X POST "https://api.daca.com/v1/auth/login" \
  -H "Content-Type: application/json" \
  -d '{"username": "admin", "password": "password123"}'
```

**Get Customer-Supplier Pairs:**

```bash
curl -X GET "https://api.daca.com/v1/customer-supplier-pairs?page=1&limit=20" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..."
```

**Create Unload Request:**

```bash
curl -X POST "https://api.daca.com/v1/unload" \
  -H "Authorization: Bearer eyJhbGciOiJIUzI1NiIs..." \
  -H "Content-Type: application/json" \
  -d '{
    "priority": "PRIORITY_NORMAL",
    "request": {"is_fetch_all": true, "year": 2024},
    "author": "admin",
    "indicator": "INDICATOR_CUSTOMER_SUPPLIER_PAIRS"
  }'
```

### JavaScript/TypeScript Example

```typescript
class DacaApiClient {
  private baseUrl = 'https://api.daca.com';
  private accessToken: string | null = null;

  async login(username: string, password: string) {
    const response = await fetch(`${this.baseUrl}/v1/auth/login`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ username, password })
    });
    
    const data = await response.json();
    this.accessToken = data.access_token;
    return data;
  }

  async getCustomerSupplierPairs(params: {
    page?: number;
    limit?: number;
    year?: number;
  } = {}) {
    const url = new URL(`${this.baseUrl}/v1/customer-supplier-pairs`);
    Object.entries(params).forEach(([key, value]) => {
      if (value !== undefined) url.searchParams.set(key, value.toString());
    });

    const response = await fetch(url.toString(), {
      headers: { 'Authorization': `Bearer ${this.accessToken}` }
    });
    
    return response.json();
  }
}
```

## 📖 OpenAPI Specification

The complete OpenAPI specification is available at:

- **File**: `api/swagger/openapi.yaml`
- **Swagger UI**: Available when the API server is running (typically at `/swagger/`)

The OpenAPI specification is automatically generated from the Protocol Buffer definitions and provides comprehensive schema documentation for all endpoints, request/response models, and validation rules.
