# Problematic Contracts Service

The Problematic Contracts Service is responsible for detecting, managing, and monitoring contracts that exhibit irregular patterns or characteristics that may indicate potential fraud, abuse, or other problematic behaviors.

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

The Problematic Contracts Service analyzes contract data to identify anomalies that may indicate:

- Fraudulent activities
- Unusual trading patterns
- Compliance violations
- Price manipulations
- Suspicious transaction behaviors

The service provides both gRPC and REST APIs for retrieving problematic contracts with filtering capabilities, updating contract statuses, and accessing metadata like available years and trade methods.

### Key Features

- **Contract Analysis**: Automated detection of problematic contract patterns
- **Status Management**: Track investigation and resolution status of flagged contracts
- **Filtering & Search**: Advanced filtering by year, trade method, customer/supplier
- **Audit Trail**: Complete history of status changes with reasons
- **Regional Access Control**: User permissions based on geographical regions
- **Export Support**: Excel export functionality for reports

## API Reference

### gRPC Service Definition

```proto
service ProblematicContractsService {
  rpc GetProblematicContracts (GetProblematicContractsRequest) returns (GetProblematicContractsResponse);
  rpc GetProblematicContractsYears (GetProblematicContractsYearsRequest) returns (GetProblematicContractsYearsResponse);
  rpc GetProblematicContractsFaktTradeMethods (GetProblematicContractsFaktTradeMethodsRequest) returns (GetProblematicContractsFaktTradeMethodsResponse);
  rpc UpdateProblematicContract (UpdateProblematicContractRequest) returns (UpdateProblematicContractResponse);
}
```

### REST API Endpoints

#### 1. Get Problematic Contracts

Retrieve a paginated list of problematic contracts with filtering options.

**Endpoint**: `POST /v1/problematic_contracts`

**Request Body**:

```json
{
  "page": 1,
  "limit": 50,
  "year": 2024,
  "faktTradeMethod": "electronic",
  "searchText": {
    "customer": "123",
    "supplier": "456", 
    "id": "789"
  },
  "sortCriteria": [
    {
      "field": "pay_sum",
      "order": "SORT_ORDER_DESC"
    }
  ]
}
```

**Response**:

```json
{
  "contracts": [
    {
      "id": "123456",
      "contractNumberSys": "CNT-2024-001",
      "crdate": "2024-01-15",
      "payDate": "2024-03-15",
      "actTypes": ["payment", "delivery"],
      "paySum": 500000.00,
      "customer": {
        "pid": "1",
        "bin": "123456789012",
        "name": "Customer Company",
        "fullName": "Customer Company Ltd."
      },
      "supplier": {
        "pid": "2", 
        "bin": "987654321098",
        "name": "Supplier Company",
        "fullName": "Supplier Company Ltd."
      },
      "regionId": 1,
      "faktTradeMethod": "electronic"
    }
  ],
  "page": {
    "currentPage": 1,
    "totalPages": 10,
    "totalCount": 500,
    "currentLimit": 50
  }
}
```

#### 2. Get Available Years

Retrieve years that have problematic contracts data.

**Endpoint**: `GET /v1/problematic_contract/years`

**Response**:

```json
{
  "years": [2021, 2022, 2023, 2024]
}
```

#### 3. Get Trade Methods

Retrieve available fact trade methods for filtering.

**Endpoint**: `GET /v1/problematic_contract/fakt_trade_methods`

**Response**:

```json
{
  "faktTradeMethods": ["electronic", "paper", "mixed"]
}
```

#### 4. Update Contract Status

Update the investigation status and reason for a problematic contract.

**Endpoint**: `POST /v1/problematic_contract/update`

**Request Body**:

```json
{
  "id": "123456",
  "status": "INDICATOR_STATUS_IN_PROGRESS",
  "reason": "Contract under investigation for unusual payment patterns"
}
```

**Response**:

```json
{}
```

### Status Values

Problematic contracts can have the following statuses:

- `INDICATOR_STATUS_UNSPECIFIED` (0): Default status
- `INDICATOR_STATUS_NOT_REVIEWED` (1): Awaiting review
- `INDICATOR_STATUS_IN_PROGRESS` (2): Under investigation
- `INDICATOR_STATUS_CLOSED_VALID` (3): Reviewed and deemed valid
- `INDICATOR_STATUS_CLOSED_INVALID` (4): Confirmed as problematic

## Business Logic

### Contract Detection Algorithm

The service implements sophisticated algorithms to detect problematic contracts:

1. **Statistical Analysis**: Identifies contracts with unusual payment amounts or patterns
2. **Relationship Analysis**: Flags suspicious customer-supplier relationships
3. **Time-based Analysis**: Detects unusual timing patterns in contract execution
4. **Trade Method Analysis**: Analyzes irregularities in trade documentation methods

### Contract Enrichment

When retrieving contracts, the service enriches the data by:

1. **Company Information**: Fetches detailed customer and supplier information from the customer-supplier repository
2. **Regional Context**: Applies regional filtering based on user permissions
3. **Status History**: Includes current status and last modification reason

### Filtering Logic

The service supports advanced filtering:

```go
// Search text filtering
if !filter.SearchText.IsEmpty() {
    queryBuilder = queryBuilder.Where(squirrel.And{
        squirrel.ILike{"customer_bin": filter.SearchText.Customer + "%"},
        squirrel.ILike{"supplier_bin": filter.SearchText.Supplier + "%"},
        squirrel.ILike{"CAST(id AS TEXT)": filter.SearchText.ID + "%"},
    })
}

// Year filtering
if filter.Year != 0 {
    queryBuilder = queryBuilder.Where(squirrel.Eq{"year": filter.Year})
}

// Trade method filtering
if filter.FaktTradeMethod != "" {
    queryBuilder = queryBuilder.Where(squirrel.Eq{"fakt_trade_name": filter.FaktTradeMethod})
}
```

## Data Models

### ProblematicContract Model

```go
type ProblematicContract struct {
    ID                int64     `json:"id"`
    ContractNumberSys string    `json:"contract_number_sys"`
    CrDate           string    `json:"crdate"`
    PayDate          string    `json:"pay_date"`
    ActTypes         []string  `json:"act_types"`
    PaySum           float64   `json:"pay_sum"`
    CustomerBIN      string    `json:"customer_bin"`
    SupplierBIN      string    `json:"supplier_bin"`
    Year             int32     `json:"year"`
    RegionID         int32     `json:"region_id"`
    FaktTradeName    string    `json:"fakt_trade_name"`
    Customer         Company   `json:"customer"`
    Supplier         Company   `json:"supplier"`
    Status           IndicatorStatus `json:"status"`
    Reason           string    `json:"reason"`
}
```

### Database Schema

```sql
CREATE TABLE problematic_contracts (
    id BIGINT PRIMARY KEY,
    contract_number_sys VARCHAR(255) NOT NULL UNIQUE,
    crdate DATE NOT NULL,
    pay_date DATE,
    act_types TEXT[],
    pay_sum DECIMAL(15,2),
    customer_bin VARCHAR(12) NOT NULL,
    supplier_bin VARCHAR(12) NOT NULL,
    year INTEGER NOT NULL,
    region_id INTEGER NOT NULL,
    fakt_trade_name VARCHAR(100),
    status INTEGER DEFAULT 1,
    reason TEXT,
    created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
    updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

CREATE INDEX idx_problematic_contracts_year ON problematic_contracts(year);
CREATE INDEX idx_problematic_contracts_customer_bin ON problematic_contracts(customer_bin);
CREATE INDEX idx_problematic_contracts_supplier_bin ON problematic_contracts(supplier_bin);
CREATE INDEX idx_problematic_contracts_status ON problematic_contracts(status);
CREATE INDEX idx_problematic_contracts_region_id ON problematic_contracts(region_id);
```

## Configuration

The service behavior can be configured through environment variables:

```yaml
# Database Configuration
DATABASE_URL: "postgres://user:password@localhost:5432/daca"

# Cron Job Configuration
CRON_PROCESS_PROBLEMATIC_CONTRACTS_ENABLED: true
CRON_SCHEDULE_PROCESS_PROBLEMATIC_CONTRACTS: "0 2 * * *"  # Daily at 2 AM

# Regional Access Control
DEFAULT_REGION_ACCESS: "1,2,3,4,5"

# Pagination Limits
MAX_PROBLEMATIC_CONTRACTS_PER_PAGE: 1000
DEFAULT_PROBLEMATIC_CONTRACTS_PAGE_SIZE: 50
```

## Background Processing

### Cron Job for Contract Processing

The service includes a background job that processes and identifies problematic contracts:

```go
func RunProblematicContractsCron(cfg *config.Config, pool *pgxpool.Pool) {
    ctx, cancel := context.WithTimeout(context.Background(), config.DefaultCronTimeout)
    defer cancel()

    contractRepo := problematic_repo.NewProblematicContractRepository(pool)
    contractService := problematic_service.NewProblematicContractService(contractRepo, nil)

    if !cfg.Cron.ProcessProblematicContractsEnabled {
        log.Error().Msg("Cron job disabled: processing problematic contracts")
        return
    }

    log.Info().Msg("Cron job started: processing problematic contracts")

    if err := contractService.ProcessProblematicContracts(ctx); err != nil {
        log.Error().Err(err).Msg("Error processing problematic contracts")
    }

    log.Info().Msg("Cron job completed: Processing problematic contracts")
}
```

### Processing Logic

The background processor:

1. **Fetches Raw Contracts**: Retrieves contracts from source systems
2. **Applies Detection Rules**: Runs analysis algorithms to identify problematic patterns
3. **Updates Database**: Inserts or updates problematic contract records
4. **Maintains History**: Preserves audit trail of changes

## Integration Points

### Customer-Supplier Repository

The service integrates with the customer-supplier repository to enrich contract data:

```go
func (s *Service) EnrichProblematicContracts(
    ctx context.Context,
    contracts []models.ProblematicContract,
) ([]models.ProblematicContract, error) {
    suppliers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, supplierBINList)
    if err != nil {
        return nil, err
    }

    customers, err := s.customerSupplierRepo.GetCompaniesByBINs(ctx, customerBINList)
    if err != nil {
        return nil, err
    }

    for i, contract := range contracts {
        if supplier, exists := suppliers[contract.SupplierBIN]; exists {
            contracts[i].Supplier = *supplier
        }
        if customer, exists := customers[contract.CustomerBIN]; exists {
            contracts[i].Customer = *customer
        }
    }

    return contracts, nil
}
```

### Excel Export Integration

The service integrates with the Excel export system:

```go
func buildProblematicContractRow(contract models.ProblematicContract) []interface{} {
    var statusText string
    if contract.Status >= 0 && int(contract.Status) <= 4 {
        statusText = contract.Status.String()
    } else {
        statusText = "Не определен"
    }

    return []interface{}{
        contract.ID,
        contract.ContractNumberSys,
        contract.CrDate,
        contract.PayDate,
        contract.PaySum,
        fmt.Sprintf("%v", contract.ActTypes),
        contract.FaktTradeName,
        contract.CustomerBIN,
        contract.SupplierBIN,
        statusText,
        tools.StringValueOrDash(contract.Reason),
        tools.StringValueOrDash(contract.LastContractDate),
    }
}
```

## Usage Examples

### Client Implementation

```go
// Create client
client := pb.NewProblematicContractsServiceClient(conn)

// Get problematic contracts
req := &pb.GetProblematicContractsRequest{
    Page:  1,
    Limit: 50,
    Year:  2024,
    SearchText: &pb_shared.SortOptions{
        Customer: "123",
        Supplier: "456",
    },
}

resp, err := client.GetProblematicContracts(ctx, req)
if err != nil {
    log.Fatal(err)
}

for _, contract := range resp.Contracts {
    fmt.Printf("Contract %s: %f\n", contract.ContractNumberSys, contract.PaySum)
}

// Update contract status
updateReq := &pb.UpdateProblematicContractRequest{
    Id:     123456,
    Status: pb_shared.IndicatorStatus_INDICATOR_STATUS_IN_PROGRESS,
    Reason: "Under investigation",
}

_, err = client.UpdateProblematicContract(ctx, updateReq)
if err != nil {
    log.Fatal(err)
}
```

### REST API Usage

```bash
# Get problematic contracts
curl -X POST "http://localhost:8080/v1/problematic_contracts" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "page": 1,
    "limit": 50,
    "year": 2024,
    "faktTradeMethod": "electronic"
  }'

# Update contract status
curl -X POST "http://localhost:8080/v1/problematic_contract/update" \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer $TOKEN" \
  -d '{
    "id": "123456",
    "status": "INDICATOR_STATUS_IN_PROGRESS",
    "reason": "Contract under investigation"
  }'

# Get available years
curl -X GET "http://localhost:8080/v1/problematic_contract/years" \
  -H "Authorization: Bearer $TOKEN"
```

## Testing

### Unit Tests

Test the service business logic:

```go
func TestGetProblematicContracts(t *testing.T) {
    // Setup test data
    mockRepo := &MockRepository{}
    mockCustomerRepo := &MockCustomerSupplierRepository{}
    service := NewProblematicContractService(mockRepo, mockCustomerRepo)

    // Test filtering
    filter := models.GetIndicatorFilter{
        Page:  1,
        Limit: 10,
        Year:  2024,
    }

    contracts, count, err := service.GetProblematicContracts(ctx, filter)
    assert.NoError(t, err)
    assert.NotEmpty(t, contracts)
    assert.Greater(t, count, 0)
}

func TestUpdateProblematicContract(t *testing.T) {
    mockRepo := &MockRepository{}
    service := NewProblematicContractService(mockRepo, nil)

    updateReq := models.UpdateRequest{
        IndicatorID: 123,
        Status:      2,
        Reason:      "Test reason",
    }

    err := service.UpdateProblematicContract(ctx, updateReq)
    assert.NoError(t, err)
}
```

### Integration Tests

Test the complete service flow:

```go
func TestProblematicContractsAPI(t *testing.T) {
    // Setup test server
    server := setupTestServer()
    defer server.Close()

    client := pb.NewProblematicContractsServiceClient(conn)

    // Test GetProblematicContracts
    req := &pb.GetProblematicContractsRequest{
        Page:  1,
        Limit: 10,
    }

    resp, err := client.GetProblematicContracts(ctx, req)
    assert.NoError(t, err)
    assert.NotNil(t, resp.Page)
}
```

### Load Testing

```bash
# Test pagination performance
ab -n 1000 -c 10 -H "Authorization: Bearer $TOKEN" \
  -p contracts_request.json \
  -T application/json \
  http://localhost:8080/v1/problematic_contracts

# Test status updates
ab -n 500 -c 5 -H "Authorization: Bearer $TOKEN" \
  -p update_request.json \
  -T application/json \
  http://localhost:8080/v1/problematic_contract/update
```

## Performance Considerations

### Database Optimization

1. **Indexing Strategy**:
   - Primary key on `id`
   - Index on `year` for year-based filtering
   - Composite index on `(customer_bin, supplier_bin)` for search optimization
   - Index on `status` for status filtering

2. **Query Optimization**:
   - Use pagination with LIMIT/OFFSET
   - Apply filters early in query execution
   - Use prepared statements for common queries

3. **Connection Pooling**:

   ```go
   pool, err := pgxpool.New(ctx, databaseURL)
   if err != nil {
       log.Fatal("Failed to create connection pool:", err)
   }
   ```

### Caching Strategy

1. **Metadata Caching**: Cache available years and trade methods
2. **Regional Data**: Cache user region permissions
3. **Company Information**: Cache frequently accessed company details

### Monitoring

Monitor key metrics:

- Query execution times
- Contract processing rates
- API response times
- Error rates by endpoint
- Database connection pool usage

### Scaling Considerations

1. **Read Replicas**: Use read replicas for heavy query workloads
2. **Partitioning**: Consider table partitioning by year for large datasets
3. **Horizontal Scaling**: Design for stateless service instances
4. **Background Processing**: Scale cron job processing for large contract volumes

---

*Last updated: January 2025*
