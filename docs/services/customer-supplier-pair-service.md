# Customer-Supplier Pair Service

The Customer-Supplier Pair service analyzes business relationships between customers and suppliers to identify patterns, concentration risks, and potential issues in the contract portfolio.

## Overview

This service provides functionality to:

- Detect and analyze customer-supplier relationships
- Identify highly concentrated business relationships
- Track relationship patterns over time
- Generate reports on business partnership risks
- Support compliance and audit requirements

## API Reference

### gRPC Service Definition

```proto
service CustomerSupplierPairService {
  rpc GetCustomerSupplierPairs(GetCustomerSupplierPairsRequest) 
    returns (GetCustomerSupplierPairsResponse);
  rpc GetCustomerSupplierPairsYears(GetCustomerSupplierPairsYearsRequest) 
    returns (GetCustomerSupplierPairsYearsResponse);
  rpc UpdateCustomerSupplierPair(UpdateCustomerSupplierPairRequest) 
    returns (UpdateCustomerSupplierPairResponse);
}
```

### REST Endpoints

| Method | Endpoint | Description |
|--------|----------|-------------|
| POST | `/v1/customer_supplier_pairs` | Get customer-supplier pairs with filtering |
| GET | `/v1/customer_supplier_pair/years` | Get available years for filtering |
| POST | `/v1/customer_supplier_pair/update` | Update pair status and reason |

## Data Models

### CustomerSupplierPair

```go
type CustomerSupplierPair struct {
    ID                    int64     `json:"id"`
    CustomerBIN           string    `json:"customer_bin"`
    SupplierBIN           string    `json:"supplier_bin"`
    ContractCount         int32     `json:"contract_count"`
    TotalContractSum      float64   `json:"total_contract_sum"`
    AverageContractSum    float64   `json:"average_contract_sum"`
    FirstContractDate     time.Time `json:"first_contract_date"`
    LastContractDate      time.Time `json:"last_contract_date"`
    Customer              *Customer `json:"customer"`
    Supplier              *Supplier `json:"supplier"`
    Status                Status    `json:"status"`
    Reason                string    `json:"reason"`
}
```

### Customer/Supplier Information

```go
type Customer struct {
    PID      int64  `json:"pid"`
    BIN      string `json:"bin"`
    Name     string `json:"name"`
    FullName string `json:"full_name"`
}

type Supplier struct {
    PID      int64  `json:"pid"`
    BIN      string `json:"bin"`
    Name     string `json:"name"`
    FullName string `json:"full_name"`
}
```

## Business Logic

### Pair Detection Algorithm

The service identifies customer-supplier pairs using the following criteria:

1. **Contract Analysis**: Examines all contracts in the system
2. **Relationship Mapping**: Groups contracts by customer BIN and supplier BIN
3. **Threshold Evaluation**: Applies business rules to identify significant relationships
4. **Statistical Analysis**: Calculates relationship metrics and patterns

### Key Metrics

#### Contract Count Analysis

- **Total Contracts**: Number of contracts between the pair
- **Contract Frequency**: Contracts per time period
- **Contract Consistency**: Regularity of contract creation

#### Financial Analysis

- **Total Contract Value**: Sum of all contract amounts
- **Average Contract Value**: Mean contract amount
- **Value Concentration**: Percentage of customer's/supplier's total business

#### Temporal Analysis

- **Relationship Duration**: Time span from first to last contract
- **Contract Distribution**: Contract timing patterns
- **Recent Activity**: Contracts in recent periods

### Risk Assessment

The service evaluates relationships for potential risks:

#### Concentration Risk

- High dependency on single supplier/customer
- Significant portion of business with one entity
- Limited diversification in supplier/customer base

#### Compliance Risk

- Unusual contract patterns
- Rapid increase in contract values
- Relationships with flagged entities

#### Business Risk

- Single point of failure in supply chain
- Revenue concentration risk
- Market dominance concerns

## Usage Examples

### Get Customer-Supplier Pairs

#### gRPC Request

```go
client := pb.NewCustomerSupplierPairServiceClient(conn)

request := &pb.GetCustomerSupplierPairsRequest{
    Filter: &pb.Filter{
        Limit:  50,
        Offset: 0,
        Years:  []int32{2024, 2023},
        Regions: []string{"Almaty", "Nur-Sultan"},
    },
    SortOptions: &pb.SortOptions{
        Customer:        pb.SortOrder_SORT_ORDER_ASC,
        Supplier:        pb.SortOrder_SORT_ORDER_ASC,
        ContractCount:   pb.SortOrder_SORT_ORDER_DESC,
    },
}

response, err := client.GetCustomerSupplierPairs(ctx, request)
```

#### REST Request

```bash
curl -X POST http://localhost:8080/v1/customer_supplier_pairs \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "filter": {
      "limit": 50,
      "offset": 0,
      "years": [2024, 2023],
      "regions": ["Almaty", "Nur-Sultan"],
      "minContractSum": 1000000,
      "maxContractSum": 100000000
    },
    "sortOptions": {
      "customer": "SORT_ORDER_ASC",
      "supplier": "SORT_ORDER_ASC",
      "contractCount": "SORT_ORDER_DESC"
    }
  }'
```

#### Response

```json
{
  "customerSupplierPairs": [
    {
      "id": "12345",
      "customerBin": "123456789012",
      "supplierBin": "210987654321",
      "contractCount": 25,
      "totalContractSum": 50000000.0,
      "averageContractSum": 2000000.0,
      "firstContractDate": "2023-01-15T00:00:00Z",
      "lastContractDate": "2024-05-30T00:00:00Z",
      "customer": {
        "pid": "1001",
        "bin": "123456789012",
        "name": "ABC Company",
        "fullName": "ABC Trading Company LLP"
      },
      "supplier": {
        "pid": "2001",
        "bin": "210987654321",
        "name": "XYZ Supplier",
        "fullName": "XYZ Supply Chain Solutions LLP"
      },
      "status": "INDICATOR_STATUS_ACTIVE",
      "reason": ""
    }
  ],
  "totalCount": "156"
}
```

### Update Pair Status

```bash
curl -X POST http://localhost:8080/v1/customer_supplier_pair/update \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer YOUR_TOKEN" \
  -d '{
    "id": "12345",
    "status": "INDICATOR_STATUS_RESOLVED",
    "reason": "Relationship reviewed and approved by compliance team"
  }'
```

### Get Available Years

```bash
curl -X GET http://localhost:8080/v1/customer_supplier_pair/years \
  -H "Authorization: Bearer YOUR_TOKEN"
```

Response:

```json
{
  "years": [2024, 2023, 2022, 2021, 2020]
}
```

## Configuration

### Service Configuration

```yaml
cron:
  process_contracts_for_pairs_enabled: true  # Enable pair processing
  contract_sum_threshold: 1000000.0          # Minimum contract sum for analysis
```

### Processing Parameters

The service uses several configurable parameters:

- **Minimum Contract Sum**: Threshold for including contracts in analysis
- **Minimum Contract Count**: Minimum number of contracts to form a pair
- **Time Window**: Period for analyzing relationships
- **Concentration Threshold**: Percentage threshold for concentration risk

## Background Processing

### Cron Job: Process Customer-Supplier Pairs

The service includes a background job that:

1. **Analyzes New Contracts**: Processes recently added contracts
2. **Updates Existing Pairs**: Recalculates metrics for existing relationships
3. **Identifies New Pairs**: Detects newly formed relationships
4. **Archives Inactive Pairs**: Removes pairs that no longer meet criteria

#### Processing Flow

```
1. Fetch Recent Contracts
   ↓
2. Group by Customer-Supplier BIN
   ↓
3. Calculate Relationship Metrics
   ↓
4. Apply Business Rules
   ↓
5. Update/Create Pair Records
   ↓
6. Update Company Information
   ↓
7. Log Processing Results
```

#### Job Configuration

```go
func (s *Service) ProcessCustomerSupplierPairs(ctx context.Context) error {
    // Processing logic with configurable parameters
    threshold := s.config.ContractSumThreshold
    batchSize := s.config.ProcessBatchSize
    
    // Process in batches for performance
    for offset := 0; ; offset += batchSize {
        pairs, err := s.processBatch(ctx, offset, batchSize, threshold)
        if err != nil {
            return err
        }
        if len(pairs) == 0 {
            break
        }
    }
    
    return nil
}
```

## Integration Points

### Database Tables

#### customer_supplier_pairs

- Primary storage for pair relationships
- Calculated metrics and status
- Audit trail information

#### contracts

- Source data for relationship analysis
- Contract amounts and dates
- Customer and supplier BINs

#### companies

- Company information lookup
- Name and registration details
- Regional information

### External Dependencies

#### Company Information Service

- Validates company BINs
- Provides company details
- Updates company information

#### Contract Service

- Provides contract data
- Filters by date ranges
- Supplies contract metrics

## Performance Considerations

### Optimization Strategies

1. **Indexing Strategy**

   ```sql
   CREATE INDEX idx_contracts_customer_supplier ON contracts(customer_bin, supplier_bin);
   CREATE INDEX idx_contracts_date_range ON contracts(contract_date);
   CREATE INDEX idx_pairs_bins ON customer_supplier_pairs(customer_bin, supplier_bin);
   ```

2. **Query Optimization**
   - Use materialized views for complex aggregations
   - Implement pagination for large result sets
   - Cache frequently accessed company information

3. **Batch Processing**
   - Process pairs in configurable batch sizes
   - Use database transactions for consistency
   - Implement checkpoints for long-running jobs

### Monitoring Metrics

- **Processing Time**: Time to analyze relationships
- **Pair Count**: Number of active pairs
- **Update Frequency**: How often pairs are recalculated
- **Error Rate**: Failed processing attempts

## Security Considerations

### Data Access Control

- **Role-based Access**: Users can only view authorized data
- **Regional Filtering**: Limit access based on user's region
- **Audit Logging**: Track all pair status updates

### Data Privacy

- **Anonymization**: Option to anonymize company names
- **Selective Disclosure**: Hide sensitive relationship details
- **Compliance**: Adhere to data protection regulations

## Error Handling

### Common Error Scenarios

1. **Missing Company Information**

   ```go
   if company == nil {
       return nil, errors.New("company not found for BIN: " + bin)
   }
   ```

2. **Invalid Date Ranges**

   ```go
   if endDate.Before(startDate) {
       return nil, errors.New("end date must be after start date")
   }
   ```

3. **Processing Failures**

   ```go
   if err := s.processChunk(ctx, chunk); err != nil {
       log.Error().Err(err).Msg("Failed to process pair chunk")
       continue // Skip this chunk and continue processing
   }
   ```

### Recovery Strategies

- **Retry Logic**: Automatic retry for transient failures
- **Checkpointing**: Resume processing from last successful point
- **Manual Recovery**: Tools for manual data correction

## Testing

### Unit Tests

```go
func TestService_GetCustomerSupplierPairs(t *testing.T) {
    mockRepo := NewRepositoryMock(t)
    service := NewService(mockRepo)
    
    filter := models.GetIndicatorFilter{
        Limit:  10,
        Offset: 0,
    }
    
    expectedPairs := []models.CustomerSupplierPair{
        {
            ID:               1,
            CustomerBIN:      "123456789012",
            SupplierBIN:      "210987654321",
            ContractCount:    5,
            TotalContractSum: 10000000.0,
        },
    }
    
    mockRepo.GetCustomerSupplierPairsMock.
        Expect(ctx, filter).
        Return(expectedPairs, nil)
    
    pairs, totalCount, err := service.GetCustomerSupplierPairs(ctx, filter)
    
    assert.NoError(t, err)
    assert.Len(t, pairs, 1)
    assert.Equal(t, int64(1), totalCount)
}
```

### Integration Tests

```go
func TestCustomerSupplierPairProcessing(t *testing.T) {
    // Set up test database with contract data
    testDB := setupTestDatabase(t)
    defer cleanupTestDatabase(testDB)
    
    // Insert test contracts
    insertTestContracts(testDB)
    
    // Run pair processing
    service := NewService(NewRepository(testDB))
    err := service.ProcessCustomerSupplierPairs(context.Background())
    
    assert.NoError(t, err)
    
    // Verify pairs were created
    pairs, err := service.GetCustomerSupplierPairs(context.Background(), filter)
    assert.NoError(t, err)
    assert.NotEmpty(t, pairs)
}
```
