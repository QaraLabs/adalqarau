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
  rpc RefreshToken(RefreshTokenRequest) returns (RefreshTokenResponse);
  rpc ValidateToken(ValidateTokenRequest) returns (ValidateTokenResponse); // Assuming this is a public RPC
  rpc SetUserRoles(SetUserRolesRequest) returns (SetUserRolesResponse); // Added based on implementation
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
  "username": "newuser",
  "password": "securePassword123",
  "name": "John Doe",
  "region_ids": [1], 
  "role_ids": [1]
}
```

**Response**:

```json
{
  "success": true,
  "message": "User registered successfully",
  "data": {
    "user": {
      "id": 123, 
      "username": "newuser",
      "name": "John Doe",
      "region_ids": [1],
      "role_ids": [1],
      "created_at": "2024-07-15T10:30:00Z",
      "updated_at": "2024-07-15T10:30:00Z"
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "access_token_expires_in": 604800 
    }
  }
}
```

### Login User

**Endpoint**: `POST /auth/login`

**Request**:

```json
{
  "username": "user@example.com", 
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
      "id": 123,
      "username": "user@example.com",
      "name": "John Doe",
      "region_ids": [1],
      "role_ids": [1]
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "access_token_expires_in": 604800 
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
    "user": {
      "id": 123,
      "username": "user@example.com",
      "name": "John Doe",
      "region_ids": [1],
      "role_ids": [1]
    },
    "tokens": {
      "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
      "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...", 
      "access_token_expires_in": 604800
    }
  }
}
```

### Set User Roles

**Endpoint**: `POST /auth/setroles` <!-- Actual path depends on gRPC gateway configuration -->

**Description**: Allows an administrator to set or update the roles for a specified user.

**Headers**: `Authorization: Bearer <admin_access_token>`

**Request**:

```json
{
  "username": "targetusername",
  "role_ids": [2] 
}
```

**Response**:

```json
{
  "success": true,
  "message": "User roles updated successfully",
  "data": {
    "username": "targetusername",
    "updated_role_ids": [2]
  }
}
```

## JWT Token Structure

### Access Token Payload

```json
{
  "sub": "targetuser",      
  "username": "targetuser", 
  "name": "User Full Name",  
  "roles": [1],             
  "regions": [10],          
  "iat": 1642248600,        
  "exp": 1642853400         
}
```

### Refresh Token Payload

```json
{
  "sub": "targetuser",      
  "token_type": "refresh",  
  "iat": 1642248600,
  "exp": 1644888600         
}
```

## User Roles and Permissions

### Role Hierarchy

The system uses a role-based access control (RBAC) model with the following primary roles defined in the `user_roles` table:

- **admin**: (e.g., ID 2) Full administrative privileges. Can manage users, roles, and other system settings.
- **user**: (e.g., ID 1) Standard user with basic access to the system's features, as determined by application logic.

Users are assigned one or more roles through the `role_ids` array in the `users` table.

### Permission Matrix

Specific permissions are implicitly tied to roles within the application logic. For example:

- Only users with an 'admin' role can typically access user management functions (like `SetUserRoles`).
- Standard users have access to core application features relevant to their tasks.

(The detailed matrix from the original documentation is removed as it doesn't align with the simplified role system found in the codebase.)

## Implementation Details

### Password Security

- **Hashing**: Passwords are hashed using HMAC-SHA256 with a server-side secret key (configured via `auth.jwt_secret`).
- **Requirements**: Passwords must not be empty. Specific complexity rules (minimum length, character types) are not currently enforced by the application beyond this basic check.

### Token Management

- **Access Token**: Lifetime is 7 days (controlled by `auth.access_token_duration` configuration, e.g., "7d").
- **Refresh Token**: Lifetime is 30 days (controlled by `auth.refresh_token_duration` configuration, e.g., "30d").
- **Storage**: Refresh tokens are not explicitly stored in a separate database table for revocation tracking in the current implementation.
- **Rotation**: A new refresh token is issued when an existing valid refresh token is used to obtain a new access token.

### Security Measures

(The following sections from the original documentation: Rate Limiting, Account Lockout, Session Management, are currently not implemented as described.)

- **Rate Limiting**: Not currently implemented at the application level.
- **Account Lockout**: Not currently implemented. The `users` table does not have fields for tracking failed login attempts or lockout status.
- **Session Management**: Beyond JWT validation, advanced server-side session management (e.g., token blacklisting) is not currently implemented.
- **HTTPS Only**: It is strongly recommended that all authentication endpoints require HTTPS in a production environment.

## Database Schema

The database schema related to authentication consists of the `users` table and a `user_roles` lookup table.

### Users Table

```sql
CREATE TABLE users (
    id SERIAL PRIMARY KEY,
    username TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL, -- Stores the HMAC-SHA256 password hash
    name TEXT DEFAULT '',
    region_id INT[] NOT NULL DEFAULT ARRAY[0]::INT[], -- Array of region IDs
    role_ids INTEGER[] NOT NULL DEFAULT '{1}', -- Array of role IDs, references user_roles(id)
    created_at TIMESTAMP DEFAULT NOW(),
    updated_at TIMESTAMP DEFAULT NOW()
);

CREATE INDEX idx_users_username ON users(username);
CREATE INDEX idx_users_role_ids ON users USING GIN (role_ids);
```

### User Roles Table

This table serves as a lookup for user roles.

```sql
CREATE TABLE user_roles (
    id INTEGER PRIMARY KEY,
    name TEXT NOT NULL UNIQUE, -- e.g., 'user', 'admin'
    description TEXT
);

-- Example data:
-- INSERT INTO user_roles (id, name, description) VALUES
--    (1, 'user', 'Standard user access'),
--    (2, 'admin', 'Administrator with full privileges');
```

## Error Handling

### Common Error Codes

- `AUTH_001`: Invalid credentials (e.g., username or password incorrect)
- `AUTH_003`: Token expired
- `AUTH_004`: Invalid token format or signature
- `AUTH_005`: Insufficient permissions (e.g., non-admin attempting admin action)
- `AUTH_006`: Username already exists (during registration)
- `GRPC_Unauthenticated`: Standard gRPC error for missing or invalid credentials.
- `GRPC_PermissionDenied`: Standard gRPC error for insufficient permissions.

(Error codes `AUTH_002` - Account locked, `AUTH_007` - Weak password, `AUTH_008` - Account not verified have been removed as the corresponding features are not implemented.)

### Error Response Format

```json
{
  "success": false,
  "error": {
    "code": "AUTH_001",
    "message": "Invalid username or password",
    "details": "The provided credentials do not match any user account"
  }
}
```

## Configuration

### Environment Variables (or config file)

The following configuration settings are relevant to the authentication service:

```yaml
auth:
  jwt_secret: "your-secure-hmac-sha256-secret-key" # Critical for JWT signing and password hashing
  access_token_duration: "7d"  # Default: 7 days. Examples: "15m", "24h"
  refresh_token_duration: "30d" # Default: 30 days.
  # The following are documented but not currently enforced by the application:
  # password_min_length: 8
  # max_login_attempts: 5
  # lockout_duration: "15m"
  # rate_limits:
  #   login: 5
  #   registration: 3
```
