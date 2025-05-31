# Troubleshooting Guide

This document provides solutions for common issues encountered when working with the DACA API system.

## Common Issues

### 1. Application Startup Issues

#### Issue: "Database connection failed"

**Symptoms:**

```
ERROR Failed to connect to database error="dial tcp [::1]:5432: connect: connection refused"
```

**Solutions:**

1. Verify PostgreSQL is running:

   ```bash
   # Check if PostgreSQL is running
   pg_isready -h localhost -p 5432
   
   # Start PostgreSQL (macOS with Homebrew)
   brew services start postgresql
   
   # Start PostgreSQL (Linux with systemd)
   sudo systemctl start postgresql
   ```

2. Check database configuration:

   ```yaml
   # config/config_local.yaml
   database:
     host: localhost
     port: 5432
     user: your_username
     password: your_password
     dbname: dacadb
   ```

3. Verify database exists:

   ```bash
   psql -h localhost -U your_username -l
   ```

4. Create database if missing:

   ```bash
   createdb -h localhost -U your_username dacadb
   ```

#### Issue: "Migration failed"

**Symptoms:**

```
ERROR Migration failed error="pq: relation \"contracts\" already exists"
```

**Solutions:**

1. Check migration status:

   ```bash
   goose -dir migrations postgres "user=username dbname=dacadb sslmode=disable" status
   ```

2. Reset migrations (⚠️ This will delete all data):

   ```bash
   goose -dir migrations postgres "user=username dbname=dacadb sslmode=disable" reset
   ```

3. Fix migration conflicts manually:

   ```bash
   # Mark specific migration as applied without running it
   goose -dir migrations postgres "user=username dbname=dacadb sslmode=disable" fix
   ```

#### Issue: "MinIO connection failed"

**Symptoms:**

```
ERROR Failed to connect to MinIO error="dial tcp 127.0.0.1:9000: connect: connection refused"
```

**Solutions:**

1. Start MinIO server:

   ```bash
   # Using Docker
   docker run -p 9000:9000 -p 9001:9001 \
     -e "MINIO_ROOT_USER=minioadmin" \
     -e "MINIO_ROOT_PASSWORD=minioadmin" \
     minio/minio server /data --console-address ":9001"
   
   # Using binary
   minio server /path/to/data
   ```

2. Verify MinIO configuration:

   ```yaml
   # config/config_local.yaml
   minio:
     endpoint: localhost:9000
     access_key: minioadmin
     secret_key: minioadmin
     bucket: dacadb
     public_url: http://localhost:9000
   ```

3. Create bucket if missing:

   ```bash
   # Using mc (MinIO client)
   mc alias set local http://localhost:9000 minioadmin minioadmin
   mc mb local/dacadb
   ```

### 2. API Issues

#### Issue: "Authentication failed"

**Symptoms:**

```
HTTP 401 Unauthorized
{
  "error": "invalid token"
}
```

**Solutions:**

1. Check JWT secret key configuration:

   ```yaml
   # config/config_local.yaml
   auth_secret_key: your_secret_key_here
   ```

2. Verify token format:

   ```bash
   # Token should be in format: Bearer <jwt_token>
   curl -H "Authorization: Bearer your_jwt_token" http://localhost:8080/v1/contracts
   ```

3. Generate new token:

   ```bash
   # Login to get new token
   curl -X POST http://localhost:8080/v1/auth/login \
     -H "Content-Type: application/json" \
     -d '{"email":"user@example.com","password":"password"}'
   ```

#### Issue: "gRPC service unavailable"

**Symptoms:**

```
rpc error: code = Unavailable desc = connection error
```

**Solutions:**

1. Check if gRPC server is running:

   ```bash
   netstat -ln | grep 9090
   ```

2. Verify gRPC reflection is enabled:

   ```bash
   grpcurl -plaintext localhost:9090 list
   ```

3. Test gRPC connection:

   ```bash
   grpcurl -plaintext localhost:9090 grpc.health.v1.Health/Check
   ```

### 3. Performance Issues

#### Issue: "Slow API responses"

**Symptoms:**

- API responses taking >5 seconds
- High CPU usage
- Database connection timeouts

**Solutions:**

1. Check database query performance:

   ```sql
   -- Enable query logging
   SET log_statement = 'all';
   SET log_duration = on;
   SET log_min_duration_statement = 1000; -- Log queries > 1s
   ```

2. Analyze slow queries:

   ```sql
   -- Check running queries
   SELECT query, state, query_start 
   FROM pg_stat_activity 
   WHERE state != 'idle';
   
   -- Check query statistics
   SELECT query, total_time, calls, mean_time 
   FROM pg_stat_statements 
   ORDER BY total_time DESC;
   ```

3. Add database indexes:

   ```sql
   -- Example indexes for common queries
   CREATE INDEX idx_contracts_customer_bin ON contracts(customer_bin);
   CREATE INDEX idx_contracts_supplier_bin ON contracts(supplier_bin);
   CREATE INDEX idx_contracts_date ON contracts(contract_date);
   ```

4. Monitor resource usage:

   ```bash
   # Check CPU and memory usage
   top -p $(pgrep daca-api)
   
   # Check database connections
   psql -c "SELECT count(*) FROM pg_stat_activity;"
   ```

#### Issue: "Memory leaks"

**Symptoms:**

- Gradually increasing memory usage
- Out of memory errors
- Application crashes

**Solutions:**

1. Profile memory usage:

   ```bash
   # Generate memory profile
   go tool pprof http://localhost:8080/debug/pprof/heap
   
   # Analyze memory allocations
   go tool pprof http://localhost:8080/debug/pprof/allocs
   ```

2. Check for goroutine leaks:

   ```bash
   # Check goroutine count
   go tool pprof http://localhost:8080/debug/pprof/goroutine
   ```

3. Monitor garbage collection:

   ```bash
   # Enable GC logging
   export GODEBUG=gctrace=1
   ```

### 4. Cron Job Issues

#### Issue: "Cron jobs not running"

**Symptoms:**

```
INFO No cron jobs executed in the last hour
```

**Solutions:**

1. Check cron job configuration:

   ```yaml
   # config/config_local.yaml
   cron:
     sync_contracts_enabled: true
     process_contracts_diff_enabled: true
     # ... other job flags
   ```

2. Check cron job status in database:

   ```sql
   SELECT job_name, last_run, next_run, status, error_message 
   FROM cron_info;
   ```

3. Manual cron job execution:

   ```bash
   # Run specific cron job manually
   task run:jobs
   ```

4. Check logs for cron job errors:

   ```bash
   grep "cron" app.log | grep "ERROR"
   ```

#### Issue: "Cron job hanging"

**Symptoms:**

- Cron job starts but never completes
- Database locks
- High resource usage

**Solutions:**

1. Check for database locks:

   ```sql
   SELECT blocked_locks.pid AS blocked_pid,
          blocking_locks.pid AS blocking_pid,
          blocked_activity.query AS blocked_statement
   FROM pg_catalog.pg_locks blocked_locks
   JOIN pg_catalog.pg_stat_activity blocked_activity 
     ON blocked_activity.pid = blocked_locks.pid
   JOIN pg_catalog.pg_locks blocking_locks 
     ON blocking_locks.locktype = blocked_locks.locktype;
   ```

2. Kill hanging processes:

   ```sql
   -- Kill specific query
   SELECT pg_cancel_backend(pid) FROM pg_stat_activity WHERE pid = <blocked_pid>;
   
   -- Terminate connection
   SELECT pg_terminate_backend(pid) FROM pg_stat_activity WHERE pid = <blocked_pid>;
   ```

3. Add timeouts to cron jobs:

   ```go
   ctx, cancel := context.WithTimeout(context.Background(), 10*time.Minute)
   defer cancel()
   ```

### 5. Data Issues

#### Issue: "Contract data inconsistencies"

**Symptoms:**

- Missing contract records
- Duplicate entries
- Invalid data relationships

**Solutions:**

1. Run data validation queries:

   ```sql
   -- Check for duplicate contracts
   SELECT contract_number, COUNT(*) 
   FROM contracts 
   GROUP BY contract_number 
   HAVING COUNT(*) > 1;
   
   -- Check for orphaned records
   SELECT cd.id 
   FROM contract_diffs cd 
   LEFT JOIN contracts c ON cd.contract_id = c.id 
   WHERE c.id IS NULL;
   ```

2. Clean up duplicate data:

   ```sql
   -- Remove duplicates (keep latest)
   DELETE FROM contracts c1 
   WHERE c1.id < (
     SELECT MAX(c2.id) 
     FROM contracts c2 
     WHERE c2.contract_number = c1.contract_number
   );
   ```

3. Re-sync data from external source:

   ```bash
   # Force full re-sync
   task run:jobs -- --force-resync
   ```

#### Issue: "Excel export failures"

**Symptoms:**

```
ERROR Excel generation failed error="insufficient memory"
```

**Solutions:**

1. Check available memory:

   ```bash
   free -h
   df -h
   ```

2. Reduce export batch size:

   ```yaml
   # config/config_local.yaml
   cron:
     fetch_contracts_batch_size: 500  # Reduce from 1000
     save_contracts_batch_size: 50    # Reduce from 100
   ```

3. Use streaming for large exports:

   ```go
   // Use streaming Excel generation instead of loading all data
   reader, err := excel.GenerateContractDiffExcelStream(ctx, contractDiffs)
   ```

## Debugging Tools

### 1. Log Analysis

#### View application logs

```bash
# Real-time log viewing
tail -f app.log

# Filter by log level
grep '"level":"error"' app.log

# Filter by service
grep '"service":"auth"' app.log | jq .

# Search for specific errors
grep -i "database" app.log | grep "error"
```

#### Structured log analysis

```bash
# Extract specific fields
jq '.time, .level, .message' app.log

# Find authentication failures
jq 'select(.service == "auth" and .level == "error")' app.log

# Performance analysis
jq 'select(.duration_ms > 1000) | {time, operation, duration_ms}' app.log
```

### 2. Database Analysis

#### Connection monitoring

```sql
-- Active connections
SELECT datname, numbackends 
FROM pg_stat_database 
WHERE datname = 'dacadb';

-- Connection details
SELECT pid, usename, application_name, client_addr, state, query_start 
FROM pg_stat_activity 
WHERE datname = 'dacadb';
```

#### Performance monitoring

```sql
-- Table sizes
SELECT schemaname, tablename, 
       pg_size_pretty(pg_total_relation_size(schemaname||'.'||tablename)) as size
FROM pg_tables 
WHERE schemaname = 'public' 
ORDER BY pg_total_relation_size(schemaname||'.'||tablename) DESC;

-- Index usage
SELECT schemaname, tablename, attname, n_distinct, correlation
FROM pg_stats
WHERE schemaname = 'public';
```

### 3. API Testing

#### Health check

```bash
curl http://localhost:8080/health
```

#### API endpoint testing

```bash
# Test authentication
curl -X POST http://localhost:8080/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{"email":"user@example.com","password":"password"}'

# Test protected endpoint
curl -H "Authorization: Bearer <token>" \
  http://localhost:8080/v1/contracts
```

#### gRPC testing

```bash
# List available services
grpcurl -plaintext localhost:9090 list

# Test specific service
grpcurl -plaintext -d '{"email":"user@example.com","password":"password"}' \
  localhost:9090 auth.v1.AuthService/Login
```

## Prevention Strategies

### 1. Monitoring Setup

1. **Set up alerts** for critical metrics:
   - High error rates
   - Database connection exhaustion
   - Memory usage above 80%
   - Disk space below 10%

2. **Implement health checks**:
   - Database connectivity
   - External API availability
   - MinIO accessibility

3. **Log aggregation**:
   - Centralized logging
   - Log retention policies
   - Automated log analysis

### 2. Backup Strategies

1. **Database backups**:

   ```bash
   # Daily backup
   pg_dump -h localhost -U username dacadb > backup_$(date +%Y%m%d).sql
   
   # Automated backup script
   #!/bin/bash
   BACKUP_DIR="/backups"
   FILENAME="dacadb_$(date +%Y%m%d_%H%M%S).sql"
   pg_dump -h localhost -U username dacadb > "$BACKUP_DIR/$FILENAME"
   find "$BACKUP_DIR" -name "*.sql" -mtime +7 -delete
   ```

2. **Configuration backups**:
   - Version control for configuration files
   - Environment-specific configurations
   - Secret management best practices

### 3. Capacity Planning

1. **Monitor growth trends**:
   - Database size growth
   - Request volume increases
   - Resource utilization patterns

2. **Performance baselines**:
   - Establish normal performance metrics
   - Set up automated performance tests
   - Monitor degradation over time

3. **Scaling preparation**:
   - Database connection pooling
   - Load balancing strategies
   - Horizontal scaling options

## Emergency Procedures

### 1. Service Recovery

#### Complete service outage

1. Check system resources (CPU, memory, disk)
2. Verify database connectivity
3. Check external dependencies (MinIO, external APIs)
4. Review recent logs for errors
5. Restart services in order: database → MinIO → API

#### Database corruption

1. Stop all applications
2. Assess corruption extent
3. Restore from latest backup
4. Replay transaction logs if available
5. Verify data integrity

### 2. Rollback Procedures

#### Code deployment rollback

```bash
# Git rollback
git revert <commit-hash>
git push

# Docker rollback
docker-compose down
docker-compose up -d --scale api=1 previous_image_tag
```

#### Database migration rollback

```bash
# Goose rollback
goose -dir migrations postgres "connection_string" down

# Manual rollback
psql -f rollback_script.sql dacadb
```

## Getting Help

### 1. Internal Resources

- **Application logs**: Check `app.log` for detailed error information
- **Database logs**: Check PostgreSQL logs for database-related issues
- **System logs**: Check system logs for infrastructure issues

### 2. External Resources

- **Go documentation**: <https://golang.org/doc/>
- **PostgreSQL documentation**: <https://www.postgresql.org/docs/>
- **gRPC documentation**: <https://grpc.io/docs/>
- **MinIO documentation**: <https://docs.min.io/>

### 3. Community Support

- **Go community**: <https://golang.org/help/>
- **Stack Overflow**: Tag questions with relevant technologies
- **GitHub issues**: Check project repositories for known issues
