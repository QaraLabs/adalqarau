# Monitoring & Logging

This document covers monitoring, logging, and observability practices for the DACA API system.

## Logging Framework

The DACA API uses [Zerolog](https://github.com/rs/zerolog) for structured logging, providing high-performance, JSON-formatted logs.

### Log Levels

The application supports the following log levels:

- **DEBUG** - Detailed debugging information
- **INFO** - General operational messages
- **WARN** - Warning messages for potential issues
- **ERROR** - Error messages for failures
- **FATAL** - Critical errors that cause application termination

### Log Configuration

Logging is configured through environment variables:

```bash
# Set log level (debug, info, warn, error, fatal)
export LOG_LEVEL=info

# Enable/disable colored output (for development)
export LOG_COLOR=true

# Set log format (json, console)
export LOG_FORMAT=json
```

### Log Structure

All logs follow a consistent JSON structure:

```json
{
  "level": "info",
  "time": "2025-05-31T10:30:00Z",
  "caller": "service/auth.go:45",
  "message": "User authenticated successfully",
  "user_id": "12345",
  "request_id": "req-abc-123",
  "duration_ms": 150
}
```

## Application Metrics

### Built-in Metrics

The application exposes metrics for monitoring system health and performance:

#### HTTP Metrics

- Request duration
- Request count by endpoint
- Response status codes
- Request size and response size

#### Database Metrics

- Connection pool status
- Query duration
- Active connections
- Failed queries

#### Business Metrics

- Contracts processed
- Contract differences detected
- Problematic contracts identified
- Excel exports generated
- Background job execution times

### Metrics Endpoint

Metrics are exposed via Prometheus-compatible endpoint:

```
GET /metrics
```

Example metrics:

```
# HELP http_requests_total Total number of HTTP requests
# TYPE http_requests_total counter
http_requests_total{method="GET",endpoint="/v1/contracts",status="200"} 1542

# HELP http_request_duration_seconds HTTP request duration in seconds
# TYPE http_request_duration_seconds histogram
http_request_duration_seconds_bucket{method="GET",endpoint="/v1/contracts",le="0.1"} 1205
http_request_duration_seconds_bucket{method="GET",endpoint="/v1/contracts",le="0.5"} 1510
```

## Health Checks

### Health Endpoint

The application provides health check endpoints for monitoring service status:

```
GET /health
```

Response:

```json
{
  "status": "healthy",
  "timestamp": "2025-05-31T10:30:00Z",
  "version": "1.0.0",
  "checks": {
    "database": "healthy",
    "minio": "healthy",
    "external_api": "healthy"
  }
}
```

### Readiness Check

For Kubernetes deployments:

```
GET /ready
```

This endpoint checks if the service is ready to accept traffic.

## Structured Logging Examples

### Service Operation Logging

```go
log.Info().
    Str("service", "contract_diff").
    Int64("contract_id", contractID).
    Float64("difference_percentage", diffPercent).
    Msg("Contract difference detected")
```

### Error Logging

```go
log.Error().
    Err(err).
    Str("service", "auth").
    Str("user_id", userID).
    Msg("Authentication failed")
```

### Performance Logging

```go
start := time.Now()
// ... operation ...
log.Info().
    Str("operation", "export_excel").
    Int64("record_count", recordCount).
    Dur("duration", time.Since(start)).
    Msg("Excel export completed")
```

## Request Tracing

### Request ID

Each HTTP request is assigned a unique request ID for tracing:

```go
requestID := middleware.GetRequestID(ctx)
log.Info().
    Str("request_id", requestID).
    Msg("Processing request")
```

### Context Propagation

Request context is propagated through all service layers:

```go
func (s *Service) ProcessContract(ctx context.Context, contractID int64) error {
    logger := log.Ctx(ctx).With().
        Str("service", "contract").
        Int64("contract_id", contractID).
        Logger()
    
    logger.Info().Msg("Starting contract processing")
    // ... processing logic ...
    logger.Info().Msg("Contract processing completed")
    
    return nil
}
```

## Background Job Monitoring

### Cron Job Logging

Each cron job logs its execution:

```go
log.Info().
    Str("job", "sync_contracts").
    Time("started_at", startTime).
    Msg("Cron job started")

// ... job execution ...

log.Info().
    Str("job", "sync_contracts").
    Dur("duration", time.Since(startTime)).
    Int("contracts_processed", count).
    Msg("Cron job completed")
```

### Job Status Tracking

Job execution status is tracked in the database:

```sql
CREATE TABLE cron_info (
    job_name VARCHAR(255) PRIMARY KEY,
    last_run TIMESTAMP,
    next_run TIMESTAMP,
    status VARCHAR(50),
    error_message TEXT
);
```

## Monitoring Setup

### Prometheus Configuration

Example Prometheus configuration for scraping metrics:

```yaml
# prometheus.yml
scrape_configs:
  - job_name: 'daca-api'
    static_configs:
      - targets: ['localhost:8080']
    metrics_path: '/metrics'
    scrape_interval: 15s
```

### Grafana Dashboards

Key metrics to monitor in Grafana:

#### System Metrics

- CPU and memory usage
- HTTP request rate and latency
- Database connection pool status
- Error rates by endpoint

#### Business Metrics

- Contract processing rate
- Contract difference detection rate
- Excel export queue length
- Background job success/failure rates

### Alert Rules

Example Prometheus alert rules:

```yaml
groups:
  - name: daca-api
    rules:
      - alert: HighErrorRate
        expr: rate(http_requests_total{status=~"5.."}[5m]) > 0.1
        for: 2m
        labels:
          severity: warning
        annotations:
          summary: "High error rate detected"
          
      - alert: DatabaseConnectionsFull
        expr: db_connections_active / db_connections_max > 0.9
        for: 1m
        labels:
          severity: critical
        annotations:
          summary: "Database connection pool nearly exhausted"
```

## Log Analysis

### Common Log Queries

#### Find Authentication Failures

```bash
grep '"level":"error"' app.log | grep '"service":"auth"'
```

#### Monitor Contract Processing

```bash
grep '"service":"contract_diff"' app.log | jq '.message,.contract_id,.difference_percentage'
```

#### Track Request Performance

```bash
grep '"request_id":"req-123"' app.log | jq '.time,.message,.duration_ms'
```

### Log Aggregation

For production deployments, consider using:

- **ELK Stack** (Elasticsearch, Logstash, Kibana)
- **Fluentd** for log collection
- **Loki** with Grafana for log aggregation

## Debugging

### Debug Mode

Enable debug logging:

```bash
export LOG_LEVEL=debug
```

Debug logs include:

- Detailed SQL queries
- Request/response payloads
- Internal state changes
- Performance timings

### Request Debugging

To debug specific requests:

1. Enable debug logging
2. Find the request ID in logs
3. Filter logs by request ID
4. Trace the request flow through services

### Performance Profiling

The application supports Go's built-in profiling:

```bash
# Enable profiling
go tool pprof http://localhost:8080/debug/pprof/profile

# Memory profiling
go tool pprof http://localhost:8080/debug/pprof/heap

# Goroutine profiling
go tool pprof http://localhost:8080/debug/pprof/goroutine
```

## Best Practices

### Logging Best Practices

1. **Use structured logging** with consistent field names
2. **Include context** (user ID, request ID, operation ID)
3. **Log at appropriate levels** (avoid excessive debug logs in production)
4. **Include timing information** for performance monitoring
5. **Log business events** for audit trails

### Monitoring Best Practices

1. **Monitor both technical and business metrics**
2. **Set up alerts for critical issues**
3. **Use dashboards for visual monitoring**
4. **Track trends over time**
5. **Monitor external dependencies**

### Security Considerations

1. **Never log sensitive data** (passwords, tokens, personal information)
2. **Sanitize user input** in logs
3. **Use secure log transport** in production
4. **Implement log retention policies**
5. **Control access** to logs and monitoring systems
