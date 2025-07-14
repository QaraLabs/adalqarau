# Unload Excel Service Documentation

## Overview

The Unload Excel Service is a sophisticated background processing system that handles the generation and delivery of Excel reports for various data indicators in the DACA API system. This service manages asynchronous Excel file generation requests, providing users with the ability to export large datasets without blocking the main application workflow.

## Key Features

- **Asynchronous Processing**: Background Excel generation to handle large datasets
- **Multiple Data Indicators**: Support for various data types (contract diffs, customer-supplier pairs, problematic contracts, dumping contracts)
- **Priority Queue System**: Prioritized processing of unload requests
- **File Storage Integration**: S3-compatible storage for generated Excel files
- **Real-time Status Tracking**: Monitor unload request progress and completion
- **User-based Access Control**: Filtered access to unload requests by user
- **Flexible Filtering**: Advanced search and filtering capabilities for data export
- **Comprehensive Date Information**: All Excel exports include last contract dates for enhanced analysis

## Service Architecture

```
┌─────────────────┐    ┌──────────────────┐    ┌─────────────────┐
│   gRPC Client   │────│  Unload Excel    │────│   Repository    │
└─────────────────┘    │     Service      │    │   (PostgreSQL)  │
                       └──────────────────┘    └─────────────────┘
                               │
                               ├─── Contract Diff Service
                               ├─── Customer Supplier Pair Service  
                               ├─── Problematic Contracts Service
                               ├─── Contract Service
                               └─── S3 Storage Interface
```

## API Reference

### gRPC Endpoints

#### GetUnloadList

Retrieves unload requests for a specific user.

**Request:**

```protobuf
message GetUnloadListRequest {
  string login = 1; // Required: User login identifier
}
```

**Response:**

```protobuf
message GetUnloadListResponse {
  repeated UnloadInfo unloads = 1;
}
```

#### GetAllUnloadList

Retrieves all unload requests (admin operation).

**Request:**

```protobuf
message GetAllUnloadListRequest {}
```

**Response:**

```protobuf
message GetAllUnloadListResponse {
  repeated UnloadInfo unloads = 1;
}
```

#### CreateUnload

Creates a new Excel generation request.

**Request:**

```protobuf
message CreateUnloadRequest {
  Priority priority = 1;      // Required: Request priority level
  Request request = 2;        // Required: Data filtering parameters
  string author = 3;          // Required: Request author
  Indicator indicator = 4;    // Required: Data type indicator
}
```

**Response:**

```protobuf
message CreateUnloadResponse {
  int64 unload_id = 1; // Generated unload request ID
}
```

#### DownloadUnload

Retrieves the download URL for a completed unload request.

**Request:**

```protobuf
message DownloadUnloadRequest {
  int64 unload_id = 1; // Required: Unload request ID
}
```

**Response:**

```protobuf
message DownloadUnloadResponse {
  string url = 1; // Download URL for the generated Excel file
}
```

#### CancelUnload

Cancels an existing unload request.

**Request:**

```protobuf
message CancelUnloadRequest {
  int64 unload_id = 1; // Required: Unload request ID to cancel
}
```

**Response:**

```protobuf
message CancelUnloadResponse {}
```

### REST API Mappings

| Method | Endpoint | gRPC Method | Description |
|--------|----------|-------------|-------------|
| GET | `/v1/unload/{login}` | GetUnloadList | Get unload requests for user |
| GET | `/v1/unload/all` | GetAllUnloadList | Get all unload requests (admin) |
| POST | `/v1/unload` | CreateUnload | Create new unload request |
| GET | `/v1/unload/download/{unload_id}` | DownloadUnload | Get download URL |
| POST | `/v1/unload/{unload_id}/cancel` | CancelUnload | Cancel unload request |

## Data Models

### UnloadInfo

Complete information about an unload request.

```protobuf
message UnloadInfo {
  int64 unload_id = 1;                    // Unique identifier
  string author = 2;                      // Request author
  Priority priority = 3;                  // Processing priority
  Request request = 4;                    // Data filtering parameters
  UnloadStatus status = 5;                // Current processing status
  google.protobuf.Timestamp created_at = 6; // Creation timestamp
  google.protobuf.Timestamp updated_at = 7; // Last update timestamp
  Indicator indicator = 8;                // Data type indicator
}
```

### Request

Data filtering and pagination parameters.

```protobuf
message Request {
  int32 page = 1;                          // Page number (optional)
  int32 limit = 2;                         // Records per page (optional)
  bool is_fetch_all = 3;                   // Fetch all records flag (optional)
  shared.v1.SortOptions search_text = 4;   // Text search criteria (optional)
  repeated shared.v1.SortCriteria sort_criteria = 5; // Sorting parameters (optional)
  int32 year = 6;                          // Year filter (optional)
}
```

### Enumerations

#### UnloadStatus

Processing status of unload requests.

```protobuf
enum UnloadStatus {
  UNLOAD_STATUS_UNSPECIFIED = 0; // Default/unknown status
  UNLOAD_STATUS_PENDING = 1;     // Queued for processing
  UNLOAD_STATUS_PROCESSING = 2;  // Currently being processed
  UNLOAD_STATUS_COMPLETED = 3;   // Successfully completed
  UNLOAD_STATUS_FAILED = 4;      // Processing failed
  UNLOAD_STATUS_CANCELLED = 5;   // Cancelled by user or system
}
```

#### Priority

Processing priority levels.

```protobuf
enum Priority {
  PRIORITY_UNSPECIFIED = 0; // Default priority
  PRIORITY_LOW = 1;         // Low priority processing
  PRIORITY_MEDIUM = 2;      // Medium priority processing
  PRIORITY_HIGH = 3;        // High priority processing
}
```

#### Indicator

Data types available for export.

```protobuf
enum Indicator {
  INDICATOR_UNSPECIFIED = 0;            // Default/unknown indicator
  INDICATOR_CONTRACT_DIFF = 1;          // Contract differences data
  INDICATOR_CUSTOMER_SUPPLIER_PAIR = 2; // Customer-supplier relationships
  INDICATOR_PROBLEMATIC_CONTRACT = 3;   // Problematic contracts data
  INDICATOR_ALL = 4;                    // All indicators combined
  INDICATOR_DUMPING_CONTRACT = 5;       // Anti-dumping contracts data
}
```

## Business Logic

### Excel Generation Process

The service supports multiple data indicators, each with specialized Excel generation logic:

#### 1. Contract Diff Indicator

- Exports contract difference analysis data
- Includes comparison metrics and variance calculations
- **NEW**: Includes last contract date showing the creation date of the final contract in the chain
- Generated using `excel.GenerateContractDiffExcelStream()`

#### 2. Customer-Supplier Pair Indicator

- Exports relationship mapping between customers and suppliers
- Includes transaction summaries and relationship metrics
- Generated using `excel.GenerateCustomerSupplierPairsExcelStream()`

#### 3. Problematic Contracts Indicator

- Exports contracts flagged as problematic
- Includes issue classifications and resolution status
- **NEW**: Includes last contract date showing the creation date of the contract
- Generated using `excel.GenerateProblematicContractsExcelStream()`

#### 4. All Indicators

- Comprehensive export combining all data types
- Multi-sheet Excel workbook with separate tabs for each indicator
- Includes contracts, contract payments, and all analysis data
- Generated using `excel.GenerateAllIndicatorsExcelStream()`

#### 5. Dumping Contracts Indicator

- Exports anti-dumping analysis data
- **NEW**: Includes last contract date showing the creation date of the contract
- Generated using `excel.GenerateDumpingContractsExcelStream()`

### Priority Processing

The system processes unload requests based on priority:

1. **HIGH Priority**: Processed first
2. **MEDIUM Priority**: Processed after high priority requests
3. **LOW Priority**: Processed last

Within the same priority level, requests are processed in FIFO order (First In, First Out).

### Status Lifecycle

```
PENDING → PROCESSING → COMPLETED
    ↓         ↓           ↑
CANCELLED  FAILED -------+
```

1. **PENDING**: Request created and queued for processing
2. **PROCESSING**: Background worker is generating the Excel file
3. **COMPLETED**: Excel file generated and uploaded to storage
4. **FAILED**: Error occurred during processing
5. **CANCELLED**: Request cancelled by user or system

## Background Processing

### Cron Job Integration

The service includes a background worker (`cmd/cronjobs/process_unload_requests/main.go`) that:

1. **Polls for Pending Requests**: Continuously checks for new unload requests
2. **Priority-based Processing**: Processes requests by priority and creation time
3. **Excel Generation**: Generates Excel files based on the specified indicator
4. **File Upload**: Uploads completed files to S3-compatible storage
5. **Status Updates**: Updates request status throughout the process
6. **Error Handling**: Manages failures and retries

### Processing Algorithm

```go
func (s *Service) ProcessUnloadRequests(ctx context.Context) error {
    for {
        // Get next pending request (priority-based)
        unload, err := s.repo.GetNextUnloadRequest(ctx)
        if err != nil {
            // No more requests or error
            return handleError(err)
        }

        // Generate Excel file based on indicator
        reader, fileName, err := s.generateExcelFile(ctx, unload)
        if err != nil {
            s.repo.UpdateUnloadStatus(ctx, unload.ID, models.UnloadStatusFailed)
            continue
        }

        // Upload to storage and complete
        err = s.uploadAndCompleteUnload(ctx, unload, reader, fileName)
        if err != nil {
            // Handle upload failure
            continue
        }
    }
}
```

## Configuration

### Environment Variables

| Variable | Description | Default |
|----------|-------------|---------|
| `CRON_PROCESS_UNLOAD_REQUESTS_ENABLED` | Enable/disable background processing | `true` |
| `MINIO_ENDPOINT` | S3-compatible storage endpoint | Required |
| `MINIO_ACCESS_KEY` | Storage access key | Required |
| `MINIO_SECRET_KEY` | Storage secret key | Required |
| `MINIO_BUCKET` | Storage bucket name | Required |
| `MINIO_USE_SSL` | Use SSL for storage connections | `true` |

### Database Schema

The service uses the `unload_requests` table:

```sql
CREATE TABLE unload_requests (
    id BIGSERIAL PRIMARY KEY,
    priority INTEGER NOT NULL,
    request JSONB NOT NULL,
    status INTEGER NOT NULL,
    url TEXT,
    author VARCHAR(255) NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW(),
    indicator INTEGER NOT NULL
);
```

## Integration Points

### Service Dependencies

The Unload Excel Service integrates with multiple other services:

1. **Contract Diff Service**: For contract difference data
2. **Customer Supplier Pair Service**: For relationship data
3. **Problematic Contracts Service**: For problematic contract data
4. **Contract Service**: For base contract and payment data
5. **S3 Interface**: For file storage operations

### Repository Interface

```go
type Repository interface {
    CreateUnload(ctx context.Context, unload models.Unload) (int64, error)
    GetUnloadList(ctx context.Context) ([]models.Unload, error)
    GetUnloadListByLogin(ctx context.Context, login string) ([]models.Unload, error)
    GetDownloadURL(ctx context.Context, unloadID int64) (string, error)
    CancelUnload(ctx context.Context, unloadID int64) error
    GetNextUnloadRequest(ctx context.Context) (models.Unload, error)
    UpdateUnloadStatus(ctx context.Context, unloadID int64, status models.Status) error
    CompleteUnload(ctx context.Context, unloadID int64, url string) error
}
```

### S3 Interface

```go
type S3 interface {
    UploadFile(ctx context.Context, bucket, key string, data []byte, contentType string) (string, error)
    GetFile(ctx context.Context, bucket, key string) ([]byte, error)
    GetPermanentFileURL(bucket, key string) (string, error)
}
```

## Usage Examples

### Creating an Unload Request (gRPC)

```go
client := pb.NewUnloadExcelServiceClient(conn)

request := &pb.CreateUnloadRequest{
    Priority: pb.Priority_PRIORITY_HIGH,
    Author: "admin@example.com",
    Indicator: pb.Indicator_INDICATOR_CUSTOMER_SUPPLIER_PAIR,
    Request: &pb.Request{
        Page: 1,
        Limit: 1000,
        IsFetchAll: true,
        Year: 2024,
        SearchText: &shared.SortOptions{
            Customer: "ACME Corp",
        },
    },
}

response, err := client.CreateUnload(ctx, request)
if err != nil {
    log.Fatal(err)
}
fmt.Printf("Unload ID: %d\n", response.UnloadId)
```

### Creating an Unload Request (REST API)

```bash
curl -X POST http://localhost:8080/v1/unload \
  -H "Content-Type: application/json" \
  -d '{
    "priority": "PRIORITY_HIGH",
    "author": "admin@example.com",
    "indicator": "INDICATOR_CUSTOMER_SUPPLIER_PAIR",
    "request": {
      "page": 1,
      "limit": 1000,
      "is_fetch_all": true,
      "year": 2024,
      "search_text": {
        "customer": "ACME Corp"
      }
    }
  }'
```

### Checking Request Status

```bash
# Get user's unload requests
curl http://localhost:8080/v1/unload/admin@example.com

# Get download URL for completed request
curl http://localhost:8080/v1/unload/download/123
```

### Cancelling a Request

```bash
curl -X POST http://localhost:8080/v1/unload/123/cancel
```

## Error Handling

### Common Error Scenarios

1. **Invalid Parameters**: Missing required fields or invalid data types
2. **Authorization Errors**: User attempting to access unauthorized resources
3. **Processing Failures**: Excel generation or file upload failures
4. **Storage Errors**: S3 connectivity or permissions issues
5. **Database Errors**: Connection issues or constraint violations

### Error Response Format

```json
{
  "error": {
    "code": "INVALID_ARGUMENT",
    "message": "Author must be provided",
    "details": []
  }
}
```

### Retry Strategy

The background processor implements automatic retry logic:

1. **Failed Requests**: Marked as FAILED status for manual investigation
2. **Transient Failures**: Automatic retry with exponential backoff
3. **Storage Failures**: Retry upload operations with different endpoints

## Performance Considerations

### Scalability

- **Horizontal Scaling**: Multiple background workers can process requests concurrently
- **Database Optimization**: Indexed queries for efficient request retrieval
- **Memory Management**: Streaming Excel generation to handle large datasets
- **Storage Efficiency**: Compression and optimal file formats

### Optimization Strategies

1. **Pagination**: Use pagination for large datasets to reduce memory usage
2. **Streaming**: Excel files are generated as streams to handle large data volumes
3. **Caching**: Consider caching frequently requested data combinations
4. **Batch Processing**: Group similar requests for more efficient processing

### Resource Usage

- **Memory**: Streaming approach minimizes memory footprint
- **CPU**: Excel generation is CPU-intensive during processing
- **Storage**: Generated files consume storage space in S3
- **Network**: File uploads require adequate bandwidth

## Monitoring and Observability

### Key Metrics

- **Request Volume**: Number of unload requests created per time period
- **Processing Time**: Average time from creation to completion
- **Success Rate**: Percentage of successfully completed requests
- **Queue Depth**: Number of pending requests waiting for processing
- **Error Rate**: Frequency of failed requests and error types

### Logging

The service provides comprehensive logging:

```go
// Request creation
log.Info().Msgf("Created unload request ID: %d for user: %s", unloadID, author)

// Processing start
log.Info().Msgf("Processing unload request ID: %d", unload.ID)

// Success completion
log.Info().Msgf("Successfully processed unload request ID: %d", unload.ID)

// Error scenarios
log.Error().Err(err).Msg("Excel file generation failed")
log.Error().Err(err).Msg("Failed to complete unload process")
```

### Health Checks

Monitor service health through:

1. **Database Connectivity**: Verify repository operations
2. **Storage Connectivity**: Test S3 operations
3. **Service Dependencies**: Check dependent service availability
4. **Queue Status**: Monitor processing queue health

## Testing Strategy

### Unit Tests

Test individual components:

```go
func TestCreateUnload(t *testing.T) {
    // Test unload creation with valid parameters
    // Test validation of required fields
    // Test error handling scenarios
}

func TestProcessUnloadRequests(t *testing.T) {
    // Test background processing logic
    // Test priority-based queue processing
    // Test error handling and status updates
}
```

### Integration Tests

Test service interactions:

```go
func TestUnloadExcelServiceIntegration(t *testing.T) {
    // Test complete unload workflow
    // Test with real database and storage
    // Test service dependency interactions
}
```

### API Tests

Test gRPC and REST endpoints:

```bash
# Test endpoint availability
grpcurl -plaintext localhost:9090 list unload_excel.v1.UnloadExcelService

# Test request creation
grpcurl -plaintext -d '{"author":"test","priority":"PRIORITY_HIGH","indicator":"INDICATOR_CONTRACT_DIFF","request":{}}' \
  localhost:9090 unload_excel.v1.UnloadExcelService/CreateUnload
```

### Load Testing

Performance testing scenarios:

1. **Concurrent Request Creation**: Multiple users creating requests simultaneously
2. **Large Dataset Processing**: Testing with maximum data volumes
3. **Queue Saturation**: Testing system behavior under high load
4. **Storage Performance**: Testing file upload/download performance

## Security Considerations

### Authentication and Authorization

- **User Validation**: Verify user identity and permissions
- **Resource Access**: Users can only access their own unload requests
- **Admin Operations**: Admin-only access to all unload requests

### Data Protection

- **Sensitive Data**: Ensure Excel files don't contain unauthorized sensitive information
- **File Access**: Secure file URLs with appropriate expiration times
- **Storage Security**: Use encrypted storage for generated files

### Input Validation

- **Parameter Validation**: Validate all request parameters
- **SQL Injection Prevention**: Use parameterized queries
- **XSS Prevention**: Sanitize user inputs

## Future Enhancements

### Planned Features

1. **Dumping Contracts Support**: Complete implementation of anti-dumping data export
2. **Advanced Filtering**: Additional search and filter capabilities
3. **Scheduled Exports**: Recurring automated exports
4. **Email Notifications**: Notify users when exports are complete
5. **Export Templates**: Customizable Excel templates
6. **Data Compression**: Optimize file sizes for large exports

### Technical Improvements

1. **Caching Layer**: Cache frequently requested data combinations
2. **Parallel Processing**: Process multiple requests concurrently
3. **Progressive Downloads**: Support for partial file downloads
4. **Real-time Updates**: WebSocket notifications for status changes
5. **Audit Trail**: Comprehensive logging of all operations

---

**Last Updated**: July 14, 2025  
**Version**: 1.1  
**Maintainer**: DACA Development Team
