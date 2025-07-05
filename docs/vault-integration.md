# HashiCorp Vault Integration

The DACA API integrates with HashiCorp Vault for secure secrets management and temporary data storage. This document covers setup, configuration, and usage of Vault integration features.

## Overview

The Vault integration provides:

- **Secure Secrets Storage**: Encrypted storage for sensitive configuration data
- **Temporary Data Management**: TTL-based storage for ephemeral data like connect codes
- **Key-Value Operations**: Simple interface for storing and retrieving data
- **Health Monitoring**: Connection status and availability checks

## Architecture

### Components

1. **Vault Client** (`internal/adapter/vault/`)
   - HashiCorp Vault API client wrapper
   - KV v2 secrets engine operations
   - TTL management and automatic cleanup

2. **Service Integration**
   - Telegram connect code storage
   - Temporary authentication tokens
   - Session management data

3. **Configuration Management**
   - Environment-based configuration
   - Connection string management
   - Authentication token handling

## Vault Setup

### 1. Install Vault

#### Development (Local)

```bash
# Using Homebrew (macOS)
brew install vault

# Using package manager (Ubuntu)
curl -fsSL https://apt.releases.hashicorp.com/gpg | sudo apt-key add -
sudo apt-add-repository "deb [arch=amd64] https://apt.releases.hashicorp.com $(lsb_release -cs) main"
sudo apt-get update && sudo apt-get install vault
```

#### Production (Docker)

```yaml
# docker-compose.yml
version: '3.8'
services:
  vault:
    image: vault:latest
    container_name: daca-vault
    ports:
      - "8200:8200"
    environment:
      VAULT_DEV_ROOT_TOKEN_ID: myroot
      VAULT_DEV_LISTEN_ADDRESS: 0.0.0.0:8200
    cap_add:
      - IPC_LOCK
    volumes:
      - vault-data:/vault/data
      - vault-config:/vault/config

volumes:
  vault-data:
  vault-config:
```

### 2. Initialize Vault

#### Development Mode

```bash
# Start Vault in dev mode
vault server -dev

# In another terminal, set environment
export VAULT_ADDR='http://127.0.0.1:8200'
export VAULT_TOKEN='your-dev-token'
```

#### Production Setup

```bash
# Initialize Vault
vault operator init

# Unseal Vault (use 3 of 5 keys)
vault operator unseal <key1>
vault operator unseal <key2>
vault operator unseal <key3>

# Authenticate with root token
vault auth <root-token>
```

### 3. Enable KV v2 Secrets Engine

```bash
# Enable KV v2 at 'secret' path
vault secrets enable -path=secret kv-v2

# Verify the secrets engine
vault secrets list
```

## Configuration

### DACA API Configuration

Add Vault configuration to your `config.yaml`:

```yaml
vault:
  address: "http://localhost:8200"
  token: "your-vault-token"
```

### Environment Variables

For different environments:

```bash
# Development
export VAULT_ADDR="http://localhost:8200"
export VAULT_TOKEN="your-dev-token"

# Production
export VAULT_ADDR="https://vault.your-domain.com"
export VAULT_TOKEN="your-production-token"
```

### Policy Configuration

Create a policy for DACA API access:

```hcl
# daca-api-policy.hcl
path "secret/data/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}

path "secret/metadata/*" {
  capabilities = ["create", "read", "update", "delete", "list"]
}
```

Apply the policy:

```bash
vault policy write daca-api daca-api-policy.hcl

# Create a token with the policy
vault token create -policy=daca-api
```

## Client Operations

### Vault Client Interface

The DACA API provides a simplified interface for Vault operations:

```go
type Client struct {
    client *api.Client
}

// Core operations
func (c *Client) StoreWithTTL(ctx context.Context, key string, value interface{}, ttl time.Duration) error
func (c *Client) Get(ctx context.Context, key string) (interface{}, error)
func (c *Client) Delete(ctx context.Context, key string) error
func (c *Client) HealthCheck(ctx context.Context) error
```

### Storage Operations

#### Store Data with TTL

```go
// Store temporary connect code
err := vaultClient.StoreWithTTL(
    ctx,
    "telegram_code_123456",
    ConnectCode{
        Code:       "123456",
        TelegramID: 12345,
        ExpiresAt:  time.Now().Add(5 * time.Minute),
    },
    5 * time.Minute,
)
```

#### Retrieve Data

```go
// Get stored data
data, err := vaultClient.Get(ctx, "telegram_code_123456")
if err != nil {
    if errors.Is(err, vault.ErrKeyNotFound) {
        // Handle missing key
    }
    // Handle other errors
}
```

#### Delete Data

```go
// Manual cleanup
err := vaultClient.Delete(ctx, "telegram_code_123456")
```

### Health Monitoring

```go
// Check Vault connectivity
err := vaultClient.HealthCheck(ctx)
if err != nil {
    log.Error().Err(err).Msg("Vault health check failed")
}
```

## Use Cases

### 1. Telegram Connect Codes

The primary use case for Vault in DACA API is storing temporary Telegram connect codes:

```go
type ConnectCode struct {
    Code       string    `json:"code"`
    TelegramID int64     `json:"telegram_id"`
    ExpiresAt  time.Time `json:"expires_at"`
}

// Storage pattern
codeKey := fmt.Sprintf("telegram_code_%s", code)
userKey := fmt.Sprintf("telegram_user_%d", telegramID)

// Store code with TTL
err := vault.StoreWithTTL(ctx, codeKey, connectCode, 5*time.Minute)

// Store user mapping
err := vault.StoreWithTTL(ctx, userKey, map[string]interface{}{
    "code": code,
}, 5*time.Minute)
```

### 2. Session Management

Future enhancement for temporary session data:

```go
// Store session tokens
sessionKey := fmt.Sprintf("session_%s", sessionID)
err := vault.StoreWithTTL(ctx, sessionKey, sessionData, 24*time.Hour)
```

### 3. API Keys and Secrets

Store temporary API keys and credentials:

```go
// Store temporary API credentials
apiKey := fmt.Sprintf("api_key_%s", userID)
err := vault.StoreWithTTL(ctx, apiKey, credentials, 1*time.Hour)
```

## Key Patterns

### Naming Conventions

- **Telegram Codes**: `telegram_code_{6-digit-code}`
- **User Mappings**: `telegram_user_{telegram_id}`
- **Sessions**: `session_{session_id}`
- **API Keys**: `api_key_{user_id}`

### TTL Management

- **Connect Codes**: 5 minutes
- **Session Tokens**: 24 hours
- **API Keys**: 1 hour
- **Temporary Files**: 30 minutes

### Data Structures

```go
// Standard data wrapper
type VaultData struct {
    Data      interface{} `json:"data"`
    CreatedAt time.Time   `json:"created_at"`
    ExpiresAt time.Time   `json:"expires_at"`
}
```

## Development

### Local Development Setup

1. **Start Vault in dev mode:**
   ```bash
   vault server -dev -dev-root-token-id="myroot"
   ```

2. **Configure environment:**
   ```bash
   export VAULT_ADDR='http://127.0.0.1:8200'
   export VAULT_TOKEN='myroot'
   ```

3. **Test connectivity:**
   ```bash
   vault status
   vault kv put secret/test key=value
   vault kv get secret/test
   ```

### Testing Vault Integration

```go
func TestVaultOperations(t *testing.T) {
    client, err := vault.NewClient("http://localhost:8200", "myroot")
    require.NoError(t, err)
    
    ctx := context.Background()
    
    // Test store and retrieve
    testData := map[string]interface{}{
        "test_key": "test_value",
    }
    
    err = client.StoreWithTTL(ctx, "test_key", testData, time.Minute)
    require.NoError(t, err)
    
    retrieved, err := client.Get(ctx, "test_key")
    require.NoError(t, err)
    require.Equal(t, testData, retrieved)
}
```

## Production Deployment

### Security Configuration

1. **TLS Configuration**
   ```hcl
   # vault.hcl
   listener "tcp" {
     address       = "0.0.0.0:8200"
     tls_cert_file = "/etc/vault/tls/vault.crt"
     tls_key_file  = "/etc/vault/tls/vault.key"
   }
   ```

2. **Storage Backend**
   ```hcl
   storage "consul" {
     address = "127.0.0.1:8500"
     path    = "vault/"
   }
   
   # Or for cloud deployment
   storage "s3" {
     bucket = "vault-storage-bucket"
     region = "us-west-2"
   }
   ```

### High Availability

```hcl
# vault.hcl
api_addr = "https://vault.company.com:8200"
cluster_addr = "https://vault.company.com:8201"

listener "tcp" {
  address = "0.0.0.0:8200"
  cluster_address = "0.0.0.0:8201"
  tls_cert_file = "/etc/vault/tls/vault.crt"
  tls_key_file = "/etc/vault/tls/vault.key"
}
```

### Monitoring

#### Health Checks

```bash
# Vault health endpoint
curl https://vault.company.com:8200/v1/sys/health

# DACA API health check
curl https://api.company.com/health/vault
```

#### Metrics

Monitor these Vault metrics:
- Request latency
- Storage operations
- Seal status
- Token usage
- Policy violations

### Backup and Recovery

```bash
# Create snapshot
vault operator raft snapshot save snapshot.snap

# Restore from snapshot
vault operator raft snapshot restore snapshot.snap
```

## Error Handling

### Common Error Patterns

```go
func handleVaultError(err error) {
    switch {
    case errors.Is(err, vault.ErrKeyNotFound):
        // Handle missing keys gracefully
        log.Debug().Msg("Key not found in Vault")
        
    case strings.Contains(err.Error(), "connection refused"):
        // Handle connectivity issues
        log.Error().Err(err).Msg("Cannot connect to Vault")
        
    case strings.Contains(err.Error(), "permission denied"):
        // Handle authorization issues
        log.Error().Err(err).Msg("Vault permission denied")
        
    default:
        // Handle unexpected errors
        log.Error().Err(err).Msg("Unexpected Vault error")
    }
}
```

### Retry Logic

```go
func retryVaultOperation(operation func() error) error {
    maxRetries := 3
    backoff := time.Second
    
    for i := 0; i < maxRetries; i++ {
        err := operation()
        if err == nil {
            return nil
        }
        
        if i < maxRetries-1 {
            time.Sleep(backoff)
            backoff *= 2
        }
    }
    
    return fmt.Errorf("operation failed after %d retries", maxRetries)
}
```

## Troubleshooting

### Common Issues

1. **Connection Refused**
   ```
   Error: connection refused
   ```
   - Check Vault server status
   - Verify address and port
   - Check network connectivity

2. **Permission Denied**
   ```
   Error: permission denied
   ```
   - Verify token validity
   - Check policy permissions
   - Review path access rights

3. **Seal Status**
   ```
   Error: vault is sealed
   ```
   - Check seal status: `vault status`
   - Unseal vault: `vault operator unseal`

4. **TTL Issues**
   ```
   Error: key not found
   ```
   - Check if data has expired
   - Verify TTL configuration
   - Review cleanup logic

### Debug Commands

```bash
# Check Vault status
vault status

# List secrets
vault kv list secret/

# Check policies
vault policy list
vault policy read daca-api

# Monitor logs
vault audit enable file file_path=/var/log/vault.log
```

## Performance Optimization

### Best Practices

1. **Connection Pooling**
   - Reuse Vault client instances
   - Configure appropriate timeouts
   - Implement connection health checks

2. **Batch Operations**
   - Group related operations
   - Use transactions where possible
   - Minimize network round trips

3. **Caching Strategy**
   - Cache frequently accessed data
   - Implement local TTL caching
   - Use appropriate cache invalidation

4. **Monitoring**
   - Track operation latencies
   - Monitor error rates
   - Set up alerting for issues

### Configuration Tuning

```go
// Vault client configuration
config := &api.Config{
    Address:    vaultAddr,
    Timeout:    30 * time.Second,
    MaxRetries: 3,
}

client, err := api.NewClient(config)
```

## Security Best Practices

### Token Management

1. **Token Rotation**
   - Implement regular token rotation
   - Use short-lived tokens where possible
   - Monitor token usage patterns

2. **Least Privilege**
   - Create specific policies for each use case
   - Limit access to required paths only
   - Regular policy audits

### Data Protection

1. **Encryption in Transit**
   - Always use TLS for Vault communication
   - Verify certificate validity
   - Implement certificate pinning

2. **Audit Logging**
   - Enable comprehensive audit logging
   - Monitor access patterns
   - Set up alerts for suspicious activity

---

This documentation provides a comprehensive guide for integrating and managing HashiCorp Vault in the DACA API system. For additional security considerations and advanced configurations, refer to the official HashiCorp Vault documentation.