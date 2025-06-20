# Authentication Service

The Authentication Service handles user authentication, authorization, and session management for the DACA API.

## Overview

The Auth service provides secure user authentication using JWT tokens and role-based access control. It manages user registration, login, password management, and token validation.

## Service Interface

### Proto Definition

```protobuf
service AuthService {
  // Login authenticates a user and returns access and refresh tokens.
  rpc Login (LoginRequest) returns (LoginResponse) {}

  // RefreshToken generates new access and refresh tokens using a valid refresh token.
  rpc RefreshToken (RefreshTokenRequest) returns (RefreshTokenResponse) {}

  // ValidateToken checks if an access token is valid.
  rpc ValidateToken (ValidateTokenRequest) returns (ValidateTokenResponse) {}

  // Register creates a new user account.
  rpc Register (RegisterRequest) returns (RegisterResponse) {}

  // SetUserRoles sets the roles for a specific user (admin only).
  rpc SetUserRoles (SetUserRolesRequest) returns (SetUserRolesResponse) {}
}
```

## Authentication Flow

### 1. User Registration

```mermaid
sequenceDiagram
    participant Client
    participant AuthService
    participant Database
    
    Client->>AuthService: Register(username, password, name, regions, roles)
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
    
    Client->>AuthService: Login(username, password)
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

**Endpoint**: `POST /v1/auth/register`

**Request**:

```json
{
  "username": "newuser",
  "password": "securePassword123",
  "name": "John Doe",
  "regions": [1], 
  "roles": ["USER"]
}
```

**Response**:

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 604800,
  "regions": [1],
  "username": "newuser",
  "name": "John Doe",
  "roles": ["USER"]
}
```

### Login User

**Endpoint**: `POST /v1/auth/login`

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
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 604800,
  "regions": [1],
  "username": "user@example.com",
  "name": "John Doe",
  "roles": ["USER"]
}
```

### Refresh Token

**Endpoint**: `POST /v1/auth/refresh`

**Request**:

```json
{
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
}
```

**Response**:

```json
{
  "access_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "refresh_token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_in": 604800,
  "regions": [1],
  "username": "user@example.com",
  "name": "John Doe",
  "roles": ["USER"]
}
```

### Set User Roles

**Endpoint**: `PUT /v1/auth/users/{username}/roles`

**Description**: Allows an administrator to set or update the roles for a specified user.

**Headers**: `Authorization: Bearer <admin_access_token>`

**Request**:

```json
{
  "roles": ["ADMIN"] 
}
```

**Response**:

```json
{}
```

## JWT Token Structure

### Access Token Payload

```json
{
  "sub": "targetuser",      
  "username": "targetuser", 
  "name": "User Full Name",  
  "roles": ["USER"],             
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

- **ADMIN**: Full administrative privileges. Can manage users, roles, and other system settings.
- **USER**: Standard user with basic access to the system's features, as determined by application logic.

Users are assigned one or more roles through the `role_ids` array in the `users` table.

### Permission Matrix

Specific permissions are implicitly tied to roles within the application logic. For example:

- Only users with an 'ADMIN' role can typically access user management functions (like `SetUserRoles`).
- Standard users have access to core application features relevant to their tasks.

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
    region_ids INT[] NOT NULL DEFAULT ARRAY[0]::INT[], -- Array of region IDs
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
    name TEXT NOT NULL UNIQUE, -- e.g., 'USER', 'ADMIN'
    description TEXT
);

-- Example data:
-- INSERT INTO user_roles (id, name, description) VALUES
--    (1, 'USER', 'Standard user access'),
--    (2, 'ADMIN', 'Administrator with full privileges');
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

### Error Response Format

```json
{
  "error": "invalid_grant",
  "error_description": "invalid username or password"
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
```
