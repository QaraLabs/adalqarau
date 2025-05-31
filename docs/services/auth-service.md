# Authentication Service

The Authentication Service handles user authentication, authorization, and session management for the DACA API.

## Overview

The Auth service provides secure user authentication using JWT tokens and role-based access control. It manages user registration, login, password management, and token validation.

## Service Interface

### Proto Definition

```protobuf
service AuthService {
  rpc Register(RegisterRequest) returns (RegisterResponse);
  rpc Login(LoginRequest) returns (LoginResponse);
  rpc Logout(LogoutRequest) returns (LogoutResponse);
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse);
  rpc ChangePassword(ChangePasswordRequest) returns (ChangePasswordResponse);
  rpc ResetPassword(ResetPasswordRequest) returns (ResetPasswordResponse);
  rpc GetUserProfile(GetUserProfileRequest) returns (GetUserProfileResponse);
  rpc UpdateUserProfile(UpdateUserProfileRequest) returns (UpdateUserProfileResponse);
}
```

## Authentication Flow

### 1. User Registration

```mermaid
sequenceDiagram
    participant Client
    participant AuthService
    participant Database
    
    Client->>AuthService: Register(email, password, profile)
    AuthService->>Database: Check if user exists
    Database-->>AuthService: User status
    AuthService->>Database: Create user record
    Database-->>AuthService: User created
    AuthService->>AuthService: Generate JWT tokens
    AuthService-->>Client: RegisterResponse(tokens, user)
```

### 2. User Login

```mermaid
sequenceDiagram
    participant Client
    participant AuthService
    participant Database
    
    Client->>AuthService: Login(email, password)
    AuthService->>Database: Validate credentials
    Database-->>AuthService: User data
    AuthService->>AuthService: Generate JWT tokens
    AuthService->>Database: Store refresh token
    Database-->>AuthService: Token stored
    AuthService-->>Client: LoginResponse(tokens, user)
```

### 3. Token Validation

```mermaid
sequenceDiagram
    participant Client
    participant AuthService
    participant JWT
    
    Client->>AuthService: ValidateToken(access_token)
    AuthService->>JWT: Verify token signature
    JWT-->>AuthService: Token validity
    AuthService->>AuthService: Check token expiration
    AuthService-->>Client: ValidateTokenResponse(valid, user_info)
```

## API Endpoints

### Register User

**Endpoint**: `POST /auth/register`

**Request**:

```json
{
  "email": "user@example.com",
  "password": "securePassword123",
  "first_name": "John",
  "last_name": "Doe",
  "role": "analyst"
}
```

**Response**:

```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "email": "user@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "analyst",
      "created_at": "2024-01-15T10:30:00Z"
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "expires_at": "2024-01-16T10:30:00Z"
    }
  }
}
```

### Login User

**Endpoint**: `POST /auth/login`

**Request**:

```json
{
  "email": "user@example.com",
  "password": "securePassword123"
}
```

**Response**:

```json
{
  "success": true,
  "message": "Login successful",
  "data": {
    "user": {
      "id": "123e4567-e89b-12d3-a456-426614174000",
      "email": "user@example.com",
      "first_name": "John",
      "last_name": "Doe",
      "role": "analyst",
      "last_login": "2024-01-15T10:30:00Z"
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "expires_at": "2024-01-16T10:30:00Z"
    }
  }
}
```

### Refresh Token

**Endpoint**: `POST /auth/refresh`

**Request**:

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response**:

```json
{
  "success": true,
  "message": "Token refreshed successfully",
  "data": {
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "expires_at": "2024-01-16T10:30:00Z"
    }
  }
}
```

### Logout

**Endpoint**: `POST /auth/logout`

**Headers**: `Authorization: Bearer <access_token>`

**Request**:

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response**:

```json
{
  "success": true,
  "message": "Logout successful"
}
```

## JWT Token Structure

### Access Token Payload

```json
{
  "sub": "123e4567-e89b-12d3-a456-426614174000",
  "email": "user@example.com",
  "role": "analyst",
  "permissions": ["read:contracts", "write:analysis"],
  "iat": 1642248600,
  "exp": 1642335000,
  "iss": "daca-api",
  "aud": "daca-clients"
}
```

### Refresh Token Payload

```json
{
  "sub": "123e4567-e89b-12d3-a456-426614174000",
  "token_type": "refresh",
  "iat": 1642248600,
  "exp": 1642853400,
  "iss": "daca-api"
}
```

## User Roles and Permissions

### Role Hierarchy

- **admin**: Full system access
- **manager**: Read/write access to all contracts and analysis
- **analyst**: Read/write access to assigned contracts
- **viewer**: Read-only access to contracts

### Permission Matrix

| Operation | Admin | Manager | Analyst | Viewer |
|-----------|-------|---------|---------|--------|
| User Management | ✓ | ✗ | ✗ | ✗ |
| Contract CRUD | ✓ | ✓ | ✓* | ✗ |
| Analysis CRUD | ✓ | ✓ | ✓* | ✗ |
| View Reports | ✓ | ✓ | ✓ | ✓ |
| Export Data | ✓ | ✓ | ✓ | ✗ |
| System Config | ✓ | ✗ | ✗ | ✗ |

*Analysts can only modify assigned contracts/analysis

## Implementation Details

### Password Security

- **Hashing**: bcrypt with cost factor 12
- **Requirements**:
  - Minimum 8 characters
  - At least one uppercase letter
  - At least one lowercase letter
  - At least one number
  - At least one special character

### Token Management

- **Access Token**: 15 minutes expiration
- **Refresh Token**: 7 days expiration
- **Storage**: Refresh tokens stored in database with user mapping
- **Rotation**: New refresh token issued on each refresh

### Security Measures

- **Rate Limiting**:
  - Login attempts: 5 per minute per IP
  - Registration: 3 per hour per IP
- **Account Lockout**: 5 failed login attempts locks account for 15 minutes
- **Session Management**: Invalid tokens are blacklisted
- **HTTPS Only**: All authentication endpoints require HTTPS

## Database Schema

### Users Table

```sql
CREATE TABLE users (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    email VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    role VARCHAR(50) NOT NULL DEFAULT 'viewer',
    is_active BOOLEAN DEFAULT true,
    email_verified BOOLEAN DEFAULT false,
    failed_login_attempts INTEGER DEFAULT 0,
    locked_until TIMESTAMP NULL,
    last_login TIMESTAMP NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_email ON users(email);
CREATE INDEX idx_users_role ON users(role);
```

### Refresh Tokens Table

```sql
CREATE TABLE refresh_tokens (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    token_hash VARCHAR(255) NOT NULL,
    expires_at TIMESTAMP NOT NULL,
    created_at TIMESTAMP DEFAULT NOW(),
    revoked_at TIMESTAMP NULL
);

CREATE INDEX idx_refresh_tokens_user_id ON refresh_tokens(user_id);
CREATE INDEX idx_refresh_tokens_token_hash ON refresh_tokens(token_hash);
CREATE INDEX idx_refresh_tokens_expires_at ON refresh_tokens(expires_at);
```

### User Sessions Table

```sql
CREATE TABLE user_sessions (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    user_id UUID NOT NULL REFERENCES users(id) ON DELETE CASCADE,
    session_token VARCHAR(255) NOT NULL,
    ip_address INET,
    user_agent TEXT,
    created_at TIMESTAMP DEFAULT NOW(),
    last_activity TIMESTAMP DEFAULT NOW(),
    expires_at TIMESTAMP NOT NULL
);

CREATE INDEX idx_user_sessions_user_id ON user_sessions(user_id);
CREATE INDEX idx_user_sessions_token ON user_sessions(session_token);
```

## Error Handling

### Common Error Codes

- `AUTH_001`: Invalid credentials
- `AUTH_002`: Account locked
- `AUTH_003`: Token expired
- `AUTH_004`: Invalid token format
- `AUTH_005`: Insufficient permissions
- `AUTH_006`: Email already exists
- `AUTH_007`: Weak password
- `AUTH_008`: Account not verified

### Error Response Format

```json
{
  "success": false,
  "error": {
    "code": "AUTH_001",
    "message": "Invalid email or password",
    "details": "The provided credentials do not match any user account"
  }
}
```

## Testing

### Unit Tests

```go
func TestAuthService_Login(t *testing.T) {
    // Test successful login
    // Test invalid credentials
    // Test account lockout
    // Test token generation
}

func TestAuthService_ValidateToken(t *testing.T) {
    // Test valid token
    // Test expired token
    // Test invalid signature
    // Test blacklisted token
}
```

### Integration Tests

```go
func TestAuthFlow(t *testing.T) {
    // Test complete registration -> login -> refresh -> logout flow
    // Test password reset flow
    // Test concurrent logins
}
```

## Configuration

### Environment Variables

```yaml
auth:
  jwt_secret: "your-jwt-secret-key"
  access_token_duration: "15m"
  refresh_token_duration: "7d"
  password_min_length: 8
  max_login_attempts: 5
  lockout_duration: "15m"
  rate_limits:
    login: 5 # per minute
    registration: 3 # per hour
```

## Monitoring and Logging

### Metrics

- `auth_login_attempts_total`: Total login attempts
- `auth_login_success_total`: Successful logins
- `auth_login_failures_total`: Failed login attempts
- `auth_token_validations_total`: Token validation requests
- `auth_active_sessions_gauge`: Current active sessions

### Log Events

- User registration
- Login attempts (success/failure)
- Token refresh
- Password changes
- Account lockouts
- Permission denials

### Sample Log Entry

```json
{
  "timestamp": "2024-01-15T10:30:00Z",
  "level": "INFO",
  "service": "auth",
  "event": "user_login",
  "user_id": "123e4567-e89b-12d3-a456-426614174000",
  "email": "user@example.com",
  "ip_address": "192.168.1.100",
  "user_agent": "Mozilla/5.0...",
  "success": true
}
```

## Security Best Practices

### Implementation

- Never log passwords or tokens
- Use secure random number generation
- Implement proper session timeout
- Validate all input parameters
- Use constant-time comparisons for sensitive data

### Deployment

- Use HTTPS for all authentication endpoints
- Store JWT secrets securely (environment variables/vault)
- Implement proper CORS policies
- Monitor for suspicious authentication patterns
- Regular security audits and penetration testing
