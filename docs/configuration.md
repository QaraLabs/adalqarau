# Configuration Reference

This document provides a comprehensive guide to configuring the DACA API system.

## Configuration Files

The DACA API uses YAML-based configuration with two primary files:

- `config/config.yaml` - Default configuration file
- `config/config_local.yaml` - Local development overrides (takes priority if exists)

## Environment Variables

You can use environment variables in configuration files using the `${VARIABLE_NAME}` syntax. The configuration is automatically expanded during loading.

To specify a custom configuration path, set the `CONFIG_PATH` environment variable:

```bash
export CONFIG_PATH=/path/to/your/config.yaml
```

## Configuration Structure

### Database Configuration

```yaml
database:
  user: ${DB_USER}          # Database username
  password: ${DB_PASSWORD}  # Database password
  host: localhost           # Database host
  port: 5432               # Database port
  dbname: dacadb           # Database name
```

**Environment Variables:**

- `DB_USER` - Database username
- `DB_PASSWORD` - Database password

### External API Configuration

```yaml
api:
  base_url: ${GZ_BASE_URL}   # Base URL for external GZ API calls
  token: ${GZ_TOKEN}         # Authentication token for GZ API
```

**Environment Variables:**

- `GZ_BASE_URL` - External government API base URL
- `GZ_TOKEN` - Authentication token for government data access

### Authentication

```yaml
auth_secret_key: ${JWT_AUTH_KEY}     # Secret key for JWT token generation
```

**Environment Variables:**

- `JWT_AUTH_KEY` - JWT secret key (required)

### MinIO/S3 Storage Configuration

```yaml
minio:
  endpoint: ${MINIO_ENDPOINT}                # MinIO server endpoint
  access_key: ${MINIO_ACCESS_KEY}            # MinIO access key
  secret_key: ${MINIO_SECRET_KEY}            # MinIO secret key
  bucket: ${MINIO_BUCKET}                    # Default bucket name
  public_url: ${MINIO_PUBLIC_URL}            # Public URL for file access
```

**Environment Variables:**

- `MINIO_ENDPOINT` - MinIO server endpoint
- `MINIO_ACCESS_KEY` - MinIO access key
- `MINIO_SECRET_KEY` - MinIO secret key
- `MINIO_BUCKET` - Default bucket name
- `MINIO_PUBLIC_URL` - Public URL for file access

### Cron Job Settings

```yaml
cron:
  # Job enablement flags
  sync_contracts_enabled: true                    # Enable contract synchronization
  resync_contract_enabled: false                  # Enable contract resynchronization
  process_contracts_diff_enabled: true           # Enable contract difference processing
  process_contracts_for_pairs_enabled: true      # Enable customer-supplier pair processing
  process_problematic_contracts_enabled: true    # Enable problematic contract detection
  process_unload_requests_enabled: true          # Enable Excel unload processing
  process_dumping_contracts_enabled: true        # Enable dumping contract detection
  
  # Processing parameters
  fetch_contracts_batch_size: 1000               # Batch size for fetching contracts
  save_contracts_batch_size: 100                 # Batch size for saving contracts
  contract_sum_threshold: 1000000.0              # Minimum contract sum for processing
  contract_diff_percentage_threshold: 10.0       # Threshold for contract difference detection (%)
  dumping_percentage_threshold: 20.0             # Threshold for dumping detection (%)
```

## Configuration Validation

The application validates configuration during startup. Common validation errors include:

- Missing required environment variables
- Invalid database connection parameters
- Unreachable MinIO/S3 endpoints
- Invalid threshold values (must be positive numbers)

## Sample Configurations

### Development Configuration

```yaml
# config/config_local.yaml
database:
  user: daca_user
  password: daca_password
  host: localhost
  port: 5432
  dbname: dacadb_dev

api:
  base_url: http://localhost:8080
  token: dev_gz_token

auth_secret_key: dev_secret_key_change_in_production

minio:
  endpoint: localhost:9000
  access_key: minioadmin
  secret_key: minioadmin
  bucket: dacadb-dev
  public_url: http://localhost:9000

cron:
  sync_contracts_enabled: true
  resync_contract_enabled: false
  process_contracts_diff_enabled: true
  process_contracts_for_pairs_enabled: true
  process_problematic_contracts_enabled: true
  process_unload_requests_enabled: true
  process_dumping_contracts_enabled: true
  fetch_contracts_batch_size: 30
  save_contracts_batch_size: 30
  contract_sum_threshold: 10000000
  contract_diff_percentage_threshold: 15
  dumping_percentage_threshold: 30
```

### Production Configuration

```yaml
# config/config.yaml
database:
  user: ${DB_USER}
  password: ${DB_PASSWORD}
  host: ${DB_HOST}
  port: 5432
  dbname: ${DB_NAME}

api:
  base_url: ${GZ_BASE_URL}
  token: ${GZ_TOKEN}

auth_secret_key: ${JWT_AUTH_KEY}

minio:
  endpoint: ${MINIO_ENDPOINT}
  access_key: ${MINIO_ACCESS_KEY}
  secret_key: ${MINIO_SECRET_KEY}
  bucket: ${MINIO_BUCKET}
  public_url: ${MINIO_PUBLIC_URL}

cron:
  sync_contracts_enabled: true
  resync_contract_enabled: true
  process_contracts_diff_enabled: true
  process_contracts_for_pairs_enabled: true
  process_problematic_contracts_enabled: true
  process_unload_requests_enabled: true
  process_dumping_contracts_enabled: true
  fetch_contracts_batch_size: 30
  save_contracts_batch_size: 30
  contract_sum_threshold: 10000000
  contract_diff_percentage_threshold: 15
  dumping_percentage_threshold: 30
```

## Security Considerations

1. **Never commit sensitive values** to version control
2. **Use strong, unique values** for `auth_secret_key`
3. **Rotate credentials regularly** in production
4. **Use environment-specific configurations** for different deployment stages
5. **Restrict access** to configuration files containing sensitive data

## Troubleshooting

### Common Configuration Issues

1. **Database Connection Failed**
   - Verify database credentials
   - Check network connectivity
   - Ensure database server is running

2. **MinIO/S3 Access Denied**
   - Verify access key and secret key
   - Check bucket permissions
   - Ensure MinIO server is accessible

3. **JWT Token Issues**
   - Verify `auth_secret_key` is set
   - Check if secret key is consistent across instances
   - Ensure secret key is sufficiently complex

4. **Cron Job Not Running**
   - Check if job is enabled in configuration
   - Verify database connectivity
   - Check application logs for errors

### Configuration Loading Order

1. Application looks for `CONFIG_PATH` environment variable
2. If `CONFIG_PATH` is set, uses that file
3. Otherwise, checks for `config/config_local.yaml`
4. If local config exists, uses it (sets `IsLocal=true`)
5. Falls back to `config/config.yaml`
6. Expands environment variables in the configuration
7. Validates configuration structure

### Environment Variable Best Practices

1. Use uppercase names with underscores
2. Prefix with application or service name when appropriate
3. Document all required environment variables
4. Provide sensible defaults where possible
5. Validate environment variables during application startup
