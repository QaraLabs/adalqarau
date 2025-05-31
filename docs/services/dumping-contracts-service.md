# Dumping Contracts Service

The Dumping Contracts Service is responsible for detecting and managing anti-dumping contract violations in the DACA system. It analyzes contracts to identify instances where goods are sold below their normal value, potentially indicating unfair trade practices.

## Table of Contents

- [Overview](#overview)
- [API Reference](#api-reference)
- [Business Logic](#business-logic)
- [Data Models](#data-models)
- [Configuration](#configuration)
- [Background Processing](#background-processing)
- [Integration Points](#integration-points)
- [Usage Examples](#usage-examples)
- [Testing](#testing)
- [Performance Considerations](#performance-considerations)

## Overview

### Purpose

The Dumping Contracts Service provides functionality to:

- Detect potentially dumped contracts based on pricing thresholds
- Retrieve paginated lists of dumping contracts with filtering and sorting
- Update dumping contract statuses and reasons
- Provide metadata like available years and trade methods
- Process dumping contracts via background jobs

### Key Features

- **Anti-dumping Detection**: Automatic identification of contracts with suspicious pricing
- **Threshold-based Analysis**: Configurable dumping percentage thresholds
- **Status Management**: Track contract review status and reasons for decisions
- **Filtering & Search**: Comprehensive filtering by year, trade method, and text search
- **Pagination**: Efficient handling of large datasets
- **Background Processing**: Automated contract analysis via cron jobs

## API Reference

### gRPC Service Definition

```protobuf
service DumpingContractsService {
  rpc GetDumpingContracts(GetDumpingContractsRequest) returns (GetDumpingContractsResponse);
  rpc GetDumpingContractsYears(GetDumpingContractsYearsRequest) returns (GetDumpingContractsYearsResponse);
  rpc GetDumpingContractsFaktTradeMethods(GetDumpingContractsFaktTradeMethodsRequest) returns (GetDumpingContractsFaktTradeMethodsResponse);
  rpc UpdateDumpingContract(UpdateDumpingContractRequest) returns (UpdateDumpingContractResponse);
}
```

### REST Endpoints

#### Get Dumping Contracts

**POST** `/v1/dumping_contracts`

Retrieves a paginated list of dumping contracts with filtering and sorting options.

**Request Body:**

```json
{
  "page": 1,
  "limit": 50,
  "search_text": {
    "text": "search term",
    "columns": ["customer_name", "supplier_name"]
  },
  "year": 2024,
  "sort_criteria": [
    {
      "field": "dumping_percentage",
      "direction": "DESC"
    }
  ],
  "fakt_trade_method": "IMPORT"
}
```

**Response:**

```json
{
  "contracts": [
    {
      "id": 123,
      "dumping_percentage": 25.5,
      "total_planned_sum": 1000000.0,
      "total_contract_sum": 745000.0,
      "fakt_trade_method": "IMPORT",
      "customer": {
        "id": 456,
        "name": "Customer Corp",
        "bin": "123456789012"
      },
      "supplier": {
        "id": 789,
        "name": "Supplier LLC", 
        "bin": "987654321098"
      }
    }
  ],
  "page": {
    "page": 1,
    "limit": 50,
    "total": 150,
    "has_next": true,
    "has_prev": false
  }
}
```

#### Get Available Years

**GET** `/v1/dumping_contract/years`

Returns the list of years for which dumping contract data is available.

**Response:**

```json
{
  "years": [2024, 2023, 2022, 2021, 2020]
}
```

#### Get Trade Methods

**GET** `/v1/dumping_contract/fakt_trade_methods`

Returns the list of available fact trade methods.

**Response:**

```json
{
  "fakt_trade_methods": ["IMPORT", "EXPORT", "DOMESTIC"]
}
```

#### Update Dumping Contract

**POST** `/v1/dumping_contract/update`

Updates the status and reason for a specific dumping contract.

**Request Body:**

```json
{
  "id": 123,
  "status": "APPROVED",
  "reason": "Manual review completed - legitimate pricing structure"
}
```

**Response:**

```json
{}
```

### Request/Response Models

#### DumpingContract

```protobuf
message DumpingContract {
  int64 id = 1;
  double dumping_percentage = 2;
  double total_planned_sum = 3;
  double total_contract_sum = 4;
  string fakt_trade_method = 5;
  shared.v1.Customer customer = 6;
  shared.v1.Supplier supplier = 7;
}
```

#### GetDumpingContractsRequest

```protobuf
message GetDumpingContractsRequest {
  int32 page = 1;
  int32 limit = 2;
  shared.v1.SortOptions search_text = 3;
  int32 year = 4;
  repeated shared.v1.SortCriteria sort_criteria = 5;
  string fakt_trade_method = 6;
}
```

#### UpdateDumpingContractRequest

```protobuf
message UpdateDumpingContractRequest {
  int64 id = 1;
  shared.v1.IndicatorStatus status = 2;
  optional string reason = 3;
}
```

## Business Logic

### Dumping Detection Algorithm

The service identifies potential dumping using the following logic:

1. **Price Comparison**: Compare actual contract sum vs. planned sum
2. **Percentage Calculation**: Calculate dumping percentage: `((planned_sum - contract_sum) / planned_sum) * 100`
3. **Threshold Check**: Flag contracts exceeding the configured dumping threshold
4. **Trade Method Filtering**: Apply different thresholds based on trade method if configured

### Threshold Configuration

The dumping threshold is configurable and represents the minimum percentage difference that triggers dumping detection:

```go
// Example: 20% threshold means contracts with 20% or higher discount are flagged
dumpingThreshold := 20.0 // Configurable via environment
```

### Status Workflow

Dumping contracts go through the following status workflow:

1. **DETECTED** - Initially flagged by the algorithm
2. **UNDER_REVIEW** - Manual review in progress
3. **APPROVED** - Confirmed as legitimate dumping
4. **REJECTED** - False positive, not actually dumping
5. **PENDING** - Awaiting additional information

## Data Models

### Core Models

#### DumpingContract

```go
type DumpingContract struct {
    ID                  int64   `json:"id"`
    DumpingPercentage   float64 `json:"dumping_percentage"`
    TotalPlannedSum     float64 `json:"total_planned_sum"`
    TotalContractSum    float64 `json:"total_contract_sum"`
    FaktTradeMethod     string  `json:"fakt_trade_method"`
    CustomerBIN         string  `json:"customer_bin"`
    SupplierBIN         string  `json:"supplier_bin"`
    Status              string  `json:"status"`
    Reason              string  `json:"reason,omitempty"`
    CreatedAt           time.Time `json:"created_at"`
    UpdatedAt           time.Time `json:"updated_at"`
}
```

#### GetIndicatorFilter

```go
type GetIndicatorFilter struct {
    Page         int32           `json:"page"`
    Limit        int32           `json:"limit"`
    SearchText   *SortOptions    `json:"search_text,omitempty"`
    Year         *int32          `json:"year,omitempty"`
    SortCriteria []*SortCriteria `json:"sort_criteria,omitempty"`
    TradeMethod  string          `json:"trade_method,omitempty"`
}
```

### Database Schema

The service typically works with these database tables:

- `dumping_contracts` - Main dumping contract records
- `companies` - Customer and supplier information
- `contracts` - Base contract data for analysis

## Configuration

### Environment Variables

```env
# Dumping detection threshold (percentage)
DUMPING_THRESHOLD=20.0

# Database connection
DATABASE_URL=postgresql://user:pass@localhost/daca

# Service port
DUMPING_CONTRACTS_PORT=8083
```

### Service Configuration

```yaml
dumping_contracts:
  threshold: 20.0
  batch_size: 1000
  processing_interval: "1h"
  enable_auto_processing: true
```

## Background Processing

### Cron Job Processing

The service includes background processing capabilities:

```go
func (s *Service) ProcessDumpingContracts(ctx context.Context) error {
    return s.repo.ProcessDumpingContracts(ctx, s.threshold)
}
```

### Processing Schedule

- **Frequency**: Configurable (default: hourly)
- **Batch Size**: Configurable number of contracts per batch
- **Timeout**: Configurable processing timeout
- **Error Handling**: Automatic retry with exponential backoff

### Processing Logic

1. Retrieve unprocessed contracts
2. Apply dumping detection algorithm
3. Calculate dumping percentages
4. Store results with appropriate status
5. Update processing timestamps

## Integration Points

### Service Dependencies

The Dumping Contracts Service integrates with:

1. **Customer Supplier Pair Service**
   - Retrieves company information by BIN
   - Validates customer-supplier relationships

2. **Database Layer**
   - PostgreSQL for persistent storage
   - Repository pattern for data access

3. **Contract Service** (indirectly)
   - Source of contract data for analysis

### Repository Interface

```go
type Repository interface {
    ProcessDumpingContracts(ctx context.Context, threshold float64) error
    GetDumpingContracts(ctx context.Context, filter models.GetIndicatorFilter) ([]models.DumpingContract, error)
    GetTotalDumpingContractsCount(ctx context.Context, filter models.GetIndicatorFilter) (int64, error)
    GetAvailableYears(ctx context.Context) ([]int32, error)
    GetAvailableFaktTradeMethods(ctx context.Context) ([]string, error)
    UpdateDumpingContract(ctx context.Context, updateRequest models.UpdateRequest) error
}
```

## Usage Examples

### gRPC Client Example

```go
package main

import (
    "context"
    "log"
    
    pb "github.com/DACA-Project/daca-api/internal/pb/dumping_contracts/v1"
    "google.golang.org/grpc"
)

func main() {
    conn, err := grpc.Dial("localhost:8083", grpc.WithInsecure())
    if err != nil {
        log.Fatal(err)
    }
    defer conn.Close()
    
    client := pb.NewDumpingContractsServiceClient(conn)
    
    // Get dumping contracts
    req := &pb.GetDumpingContractsRequest{
        Page:  1,
        Limit: 10,
        Year:  2024,
    }
    
    resp, err := client.GetDumpingContracts(context.Background(), req)
    if err != nil {
        log.Fatal(err)
    }
    
    log.Printf("Found %d contracts", len(resp.Contracts))
    
    // Update contract status
    updateReq := &pb.UpdateDumpingContractRequest{
        Id:     resp.Contracts[0].Id,
        Status: pb.IndicatorStatus_INDICATOR_STATUS_APPROVED,
        Reason: "Legitimate pricing verified",
    }
    
    _, err = client.UpdateDumpingContract(context.Background(), updateReq)
    if err != nil {
        log.Fatal(err)
    }
}
```

### REST API Example

```bash
# Get dumping contracts with filtering
curl -X POST http://localhost:8080/v1/dumping_contracts \
  -H "Content-Type: application/json" \
  -d '{
    "page": 1,
    "limit": 20,
    "year": 2024,
    "fakt_trade_method": "IMPORT",
    "sort_criteria": [
      {
        "field": "dumping_percentage",
        "direction": "DESC"
      }
    ]
  }'

# Update contract status
curl -X POST http://localhost:8080/v1/dumping_contract/update \
  -H "Content-Type: application/json" \
  -d '{
    "id": 123,
    "status": "APPROVED",
    "reason": "Manual review completed"
  }'

# Get available years
curl -X GET http://localhost:8080/v1/dumping_contract/years

# Get trade methods
curl -X GET http://localhost:8080/v1/dumping_contract/fakt_trade_methods
```

## Testing

### Unit Tests

```go
func TestGetDumpingContracts(t *testing.T) {
    repo := mocks.NewRepositoryMock(t)
    csRepo := mocks.NewCustomerSupplierRepositoryMock(t)
    
    service := NewDumpingContractsService(repo, csRepo, 20.0)
    
    filter := models.GetIndicatorFilter{
        Page:  1,
        Limit: 10,
    }
    
    expectedContracts := []models.DumpingContract{
        {
            ID: 1,
            DumpingPercentage: 25.0,
            TotalPlannedSum: 1000000,
            TotalContractSum: 750000,
        },
    }
    
    repo.GetDumpingContractsMock.Expect(filter).Return(expectedContracts, nil)
    repo.GetTotalDumpingContractsCountMock.Expect(filter).Return(int64(1), nil)
    
    contracts, count, err := service.GetDumpingContracts(context.Background(), filter)
    
    assert.NoError(t, err)
    assert.Equal(t, expectedContracts, contracts)
    assert.Equal(t, int64(1), count)
}
```

### Integration Tests

```go
func TestDumpingContractsIntegration(t *testing.T) {
    // Setup test database
    db := setupTestDB(t)
    defer db.Close()
    
    // Setup service
    repo := repository.NewDumpingContractsRepository(db)
    service := NewDumpingContractsService(repo, nil, 20.0)
    
    // Insert test data
    insertTestContracts(t, db)
    
    // Test processing
    err := service.ProcessDumpingContracts(context.Background())
    assert.NoError(t, err)
    
    // Verify results
    contracts, _, err := service.GetDumpingContracts(context.Background(), models.GetIndicatorFilter{
        Page:  1,
        Limit: 10,
    })
    
    assert.NoError(t, err)
    assert.NotEmpty(t, contracts)
}
```

### API Tests

```bash
# Test script for API endpoints
#!/bin/bash

BASE_URL="http://localhost:8080"

# Test get contracts
echo "Testing GET dumping contracts..."
curl -s -X POST "${BASE_URL}/v1/dumping_contracts" \
  -H "Content-Type: application/json" \
  -d '{"page": 1, "limit": 5}' | jq .

# Test get years
echo "Testing GET years..."
curl -s -X GET "${BASE_URL}/v1/dumping_contract/years" | jq .

# Test update contract
echo "Testing UPDATE contract..."
curl -s -X POST "${BASE_URL}/v1/dumping_contract/update" \
  -H "Content-Type: application/json" \
  -d '{"id": 1, "status": "APPROVED", "reason": "Test reason"}' | jq .
```

## Performance Considerations

### Optimization Strategies

1. **Database Indexing**

   ```sql
   CREATE INDEX idx_dumping_contracts_year ON dumping_contracts(year);
   CREATE INDEX idx_dumping_contracts_trade_method ON dumping_contracts(fakt_trade_method);
   CREATE INDEX idx_dumping_contracts_percentage ON dumping_contracts(dumping_percentage);
   CREATE INDEX idx_dumping_contracts_status ON dumping_contracts(status);
   ```

2. **Pagination Best Practices**
   - Use cursor-based pagination for large datasets
   - Implement proper LIMIT/OFFSET handling
   - Cache total counts for frequently accessed queries

3. **Filtering Optimization**
   - Pre-filter at database level
   - Use prepared statements
   - Implement query result caching

4. **Background Processing**
   - Process contracts in configurable batches
   - Implement proper timeout handling
   - Use connection pooling

### Monitoring Metrics

- **Request Latency**: Average response time for API calls
- **Processing Time**: Time to process contract batches
- **Error Rate**: Percentage of failed requests
- **Database Performance**: Query execution times
- **Memory Usage**: Service memory consumption
- **Contract Volume**: Number of contracts processed per time period

### Scaling Considerations

1. **Horizontal Scaling**
   - Service is stateless and can be scaled horizontally
   - Use load balancer for multiple instances
   - Consider database read replicas for query load

2. **Vertical Scaling**
   - Increase memory for larger batch processing
   - Scale CPU for intensive calculations
   - Optimize database connections

3. **Caching Strategy**
   - Cache frequently accessed metadata (years, trade methods)
   - Implement Redis for session caching
   - Use database query result caching

## Conclusion

The Dumping Contracts Service provides essential functionality for detecting and managing anti-dumping contract violations in the DACA system. With its threshold-based analysis, comprehensive filtering capabilities, and robust background processing, it enables effective monitoring of potentially unfair trade practices.

Key strengths of the service include:

- Automated detection of suspicious pricing patterns
- Flexible filtering and search capabilities
- Comprehensive status management workflow
- Scalable background processing architecture
- Well-documented API interfaces

For questions or issues with the Dumping Contracts Service, refer to the troubleshooting guide or contact the development team.

---

**Last Updated**: May 31, 2025  
**Version**: 1.0  
**Maintainer**: DACA Development Team
