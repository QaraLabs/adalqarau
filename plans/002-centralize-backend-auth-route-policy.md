# Plan 002: Centralize backend auth route policy

> **Executor instructions**: Follow this plan step by step. Run every verification command before moving on. If a STOP condition occurs, stop and report.
>
> **Drift check (run first)**: `git diff --stat 7be872a5..HEAD -- src/backend/internal/middleware src/backend/cmd/api/internal/connect.go`

## Status

- **Priority**: P1
- **Effort**: M
- **Risk**: MED
- **Depends on**: plans/001-backend-generated-test-baseline.md
- **Category**: security
- **Planned at**: commit `7be872a5`, 2026-06-10

## Why this matters

Backend auth policy is duplicated across Connect, legacy gRPC, HTTP, and public HTTP cache path maps. Adding or renaming an endpoint requires updating several hand-maintained lists, which creates a realistic risk that one transport treats an endpoint as public while another protects it, or that cache policy diverges from auth policy. This is especially sensitive because public and optional-auth endpoints expose procurement data and auth methods.

## Current state

- `src/backend/internal/middleware/connect_interceptors.go:69-104` defines Connect `publicProcedures` and `optionalAuthProcedures`.
- `src/backend/internal/middleware/auth_interceptor.go:26-61` defines gRPC `publicMethods` and `optionalAuthMethods`.
- `src/backend/internal/middleware/auth_interceptor.go:121-157` defines HTTP `publicRoutes` and `optionalAuthRoutes`.
- `src/backend/internal/middleware/public_http_cache.go:19-72` defines another list of cacheable public HTTP and Connect paths.
- Tests exist for `AuthInterceptor` public/protected behavior, but `src/backend/internal/middleware/connect_interceptors_test.go` only covers human-error conversion, not Connect auth policy.

Repo convention: middleware errors should use `human_error` helpers, and logging should go through `internal/tools/logger`.

## Commands you will need

| Purpose | Command | Expected on success |
|---|---|---|
| Narrow tests | `cd src/backend && go test -count=1 ./internal/middleware` | exit 0 |
| Backend tests | `just backend-test` | exit 0 |
| Lint | `just backend-lint` | exit 0 |

## Scope

**In scope**:
- `src/backend/internal/middleware/auth_policy.go` or equivalent new middleware-local file
- `src/backend/internal/middleware/connect_interceptors.go`
- `src/backend/internal/middleware/auth_interceptor.go`
- `src/backend/internal/middleware/public_http_cache.go`
- `src/backend/internal/middleware/*_test.go`

**Out of scope**:
- Changing which endpoints are public, optional-auth, or cacheable unless tests prove the current lists already disagree accidentally
- Changing protobuf annotations or generated handlers
- Removing legacy gRPC/HTTP interceptors unless confirmed unused by the application and tests

## Git workflow

- Branch: `advisor/002-centralize-backend-auth-route-policy`
- Commit message style: `refactor(backend): centralize auth route policy`
- Do not push or open a PR unless instructed.

## Steps

### Step 1: Add a shared auth policy table

Create a middleware-local policy type with explicit fields for Connect procedure, HTTP path, auth mode, and public-cache eligibility. Populate it with the exact current endpoints from the four existing maps.

Target shape:

```go
type authMode int

const (
	authModeProtected authMode = iota
	authModePublic
	authModeOptional
)
```

Expose small helpers such as `isPublicProcedure`, `isOptionalAuthProcedure`, `isPublicHTTPRoute`, `isOptionalAuthHTTPRoute`, and `isPublicCacheablePath`. Keep helpers unexported unless tests need same-package access.

**Verify**: `cd src/backend && go test -count=1 ./internal/middleware` -> compile may fail until callers switch in Step 2, but failures should be limited to unused/new symbols.

### Step 2: Switch all middleware callers to the shared policy

Replace local maps in `AuthConnectInterceptor`, `AuthInterceptor`, `AuthHTTPInterceptor`, and `PublicHTTPCacheMiddleware` with calls to the shared helpers. Preserve current behavior for missing auth on optional-auth endpoints by still using `handlers.MarkPublicRequest`.

**Verify**: `cd src/backend && go test -count=1 ./internal/middleware` -> exit 0.

### Step 3: Add drift-proof policy tests

Add tests that assert:

- Connect auth and HTTP auth agree on every endpoint pair represented in the shared policy.
- Every cacheable public path is optional-auth or public, never protected.
- `Register` remains protected.
- `Login`, `RefreshToken`, and `ValidateToken` remain public.

Model test style on `src/backend/internal/middleware/auth_interceptor_test.go`.

**Verify**: `cd src/backend && go test -count=1 ./internal/middleware` -> exit 0 and includes new tests.

### Step 4: Run broader verification

Run backend tests and lint after the refactor.

**Verify**: `just backend-test` and `just backend-lint` -> both exit 0.

## Test plan

- New middleware unit tests for auth/cache policy consistency.
- Existing interceptor tests must continue to pass unchanged except for helper setup if needed.

## Done criteria

- [ ] No duplicated endpoint maps remain in `connect_interceptors.go`, `auth_interceptor.go`, or `public_http_cache.go`.
- [ ] Shared policy tests cover public, optional-auth, protected, and cacheable classifications.
- [ ] `cd src/backend && go test -count=1 ./internal/middleware` exits 0.
- [ ] `just backend-test` and `just backend-lint` exit 0.
- [ ] `plans/README.md` status row updated.

## STOP conditions

- You discover one transport intentionally has different auth semantics from another and there is no code comment explaining why.
- Generated protobuf names are needed to build the policy and are unavailable even after Plan 001.
- The refactor requires changing endpoint behavior to make tests pass.

## Maintenance notes

Reviewers should scrutinize the table contents against the current maps. Future endpoint additions should touch one policy table plus tests, not four separate maps.
