# DACA Project Justfile
# Unified build system for backend and active frontend

set shell := ["bash", "-c"]

# ==============================================================================
# Configuration
# ==============================================================================

PROJECT_MODULE := "github.com/QaraLabs/adalqarau/src/backend"
MAIN_BRANCH := "main"

# Directories
ROOT_DIR := justfile_directory()
BACKEND_DIR := ROOT_DIR / "src/backend"
FRONTEND_DIR := ROOT_DIR / "src/frontend"
BIN_DIR := BACKEND_DIR / "bin"
PROTO_DIR := ROOT_DIR / "src/protobuf"
VENDOR_PROTO := BACKEND_DIR / "vendor.protogen"
COVERAGE_DIR := BACKEND_DIR / "coverage"

# Tool versions
BUF_VERSION := "v1.50.0"
GOLANGCI_LINT_VERSION := "v2.1.6"
PROTOLINT_VERSION := "v0.55.6"
GOIMPORTS_VERSION := "v0.36.0"
SQUAWK_VERSION := "v2.34.0"
MINIMOCK_VERSION := "v3.4.7"
SQLC_VERSION := "v1.30.0"
PROTOC_GEN_GO_VERSION := "v1.36.10"
PROTOC_GATEWAY_VERSION := "v2.28.0"
PROTOC_VALIDATE_VERSION := "v1.2.1"
PROTOC_VTPROTO_VERSION := "v0.6.1-0.20240319094008-0393e58bdf10"
PROTOC_CONNECT_VERSION := "v1.19.1"

# Test configuration
TEST_EXCLUDE := "vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks|tests"

# Version information
GIT_VERSION := `git describe --tags --always 2>/dev/null || echo "dev"`
GIT_COMMIT := `git rev-parse --short HEAD 2>/dev/null || echo "unknown"`
BUILD_TIME := `date -u '+%Y-%m-%dT%H:%M:%SZ'`

# ldflags for version injection
VERSION_PKG := PROJECT_MODULE + "/internal/tools/version"
LDFLAGS := "-X '" + VERSION_PKG + ".Version=" + GIT_VERSION + "' -X '" + VERSION_PKG + ".Commit=" + GIT_COMMIT + "' -X '" + VERSION_PKG + ".BuildTime=" + BUILD_TIME + "'"

# ==============================================================================
# Help
# ==============================================================================

# Show available commands
@default:
    just --list

# ==============================================================================
# Combined Commands (Backend + Frontend)
# ==============================================================================

# Generate all code, then apply canonical backend and frontend formatting
[group('combined')]
generate: backend-generate frontend-generate
    just frontend-format
    @echo "✓ All code generation and formatting complete"

# Lint all code (backend + frontend)
[group('combined')]
lint: backend-lint frontend-lint
    @echo "✓ All linting complete"

# Format all code (backend + frontend)
[group('combined')]
format: backend-format frontend-format
    @echo "✓ All formatting complete"

# Build all (backend + frontend)
[group('combined')]
build: backend-build frontend-build
    @echo "✓ All builds complete"

# Test all (backend + frontend)
[group('combined')]
test: backend-test frontend-test
    @echo "✓ All tests complete"

# Full release preparation (generate/format → lint → test → build)
[group('combined')]
release: generate lint test build
    @echo "✓ Release preparation complete"

# ==============================================================================
# Backend Commands
# ==============================================================================

# Generate and format all backend code (proto + SQLC + stubs + config)
[group('backend')]
backend-generate: _buf-gen _fix-imports _sqlc-gen _gen-stubs _gen-config _go-generate
    just backend-format
    just _check-service-mock-tracking
    @echo "✓ Backend code generation and formatting complete"

# Install pinned backend lint and SQLC tools locally into src/backend/bin
[group('backend')]
backend-install-lint-tools:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{BIN_DIR}}"
    GOBIN="{{BIN_DIR}}" go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@{{GOLANGCI_LINT_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/sqlc-dev/sqlc/cmd/sqlc@{{SQLC_VERSION}}

# Install backend generation tools locally into src/backend/bin
[group('backend')]
backend-install-tools: backend-install-lint-tools
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{BIN_DIR}}"
    GOBIN="{{BIN_DIR}}" go install github.com/bufbuild/buf/cmd/buf@{{BUF_VERSION}}
    GOBIN="{{BIN_DIR}}" go install google.golang.org/protobuf/cmd/protoc-gen-go@{{PROTOC_GEN_GO_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@{{PROTOC_GATEWAY_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/envoyproxy/protoc-gen-validate@{{PROTOC_VALIDATE_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@{{PROTOC_VTPROTO_VERSION}}
    GOBIN="{{BIN_DIR}}" go install connectrpc.com/connect/cmd/protoc-gen-connect-go@{{PROTOC_CONNECT_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/gojuno/minimock/v3/cmd/minimock@{{MINIMOCK_VERSION}}
    GOBIN="{{BIN_DIR}}" go install golang.org/x/tools/cmd/goimports@{{GOIMPORTS_VERSION}}
    echo "✓ Backend generation tools installed to {{BIN_DIR}}"

# Generate code and build backend binaries
[group('backend')]
backend-build: backend-generate
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    mkdir -p bin
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-api ./cmd/api
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-migrator ./cmd/migrator
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-e2e-principal ./cmd/e2e_principal
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-runtime ./cmd/adalqarau_runtime
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-cron-scheduler ./cmd/cron_scheduler
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-cron-runner ./cmd/cron_runner
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-sync-worker ./cmd/sync_worker
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-telegram-bot ./cmd/telegram_bot
    echo "✓ Backend build complete (version: {{GIT_VERSION}}, commit: {{GIT_COMMIT}})"

# Generate code and run all backend tests with coverage
[group('backend')]
backend-test: backend-generate
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    mkdir -p coverage
    go test -count=1 -coverprofile=coverage/coverage.out -covermode=atomic ./...
    go tool cover -func=coverage/coverage.out | tail -1
    go tool cover -html=coverage/coverage.out -o coverage/coverage.html

# Generate code and run backend tests with race detector
[group('backend')]
backend-test-race: backend-generate
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    PKGS=$(go list ./... | grep -vE '({{TEST_EXCLUDE}})' | grep -v '^{{PROJECT_MODULE}}$')
    if [ -n "$PKGS" ]; then
    go test -race -count=1 $PKGS
    fi

# Run live contract pagination check against goszakup GraphQL
[group('backend')]
backend-test-contract-sync from='' to='' limit='200' timeout='5m':
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    ARGS=("--limit" "{{limit}}" "--timeout" "{{timeout}}")
    if [ -n "{{from}}" ]; then
    ARGS+=("--from" "{{from}}")
    fi
    if [ -n "{{to}}" ]; then
    ARGS+=("--to" "{{to}}")
    fi
    go run ./tests/contract_sync "${ARGS[@]}"

# Generate code and run backend linters
[group('backend')]
backend-lint: backend-generate
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{ROOT_DIR}}"
    BUF=$(command -v buf)
    GOLANGCI_LINT=$(if [ -x "{{BIN_DIR}}/golangci-lint" ]; then echo "{{BIN_DIR}}/golangci-lint"; else command -v golangci-lint; fi)
    PROTOLINT=$(command -v protolint)
    SQUAWK=$(command -v squawk)
    cd "{{BACKEND_DIR}}"
    $GOLANGCI_LINT run --config=.golangci.pipeline.yaml ./...
    cd "{{ROOT_DIR}}"
    .github/scripts/lint-migrations.sh "$SQUAWK" "{{BACKEND_DIR}}"
    $BUF lint "{{PROTO_DIR}}"
    $PROTOLINT lint "{{PROTO_DIR}}/api"

# Format handwritten backend code
[group('backend')]
backend-format:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    find . -type d \( -path ./internal/db -o -path ./internal/pb \) -prune -o -type f -name '*.go' -exec gofmt -s -w {} +
    GOIMPORTS=$(if [ -x "{{BIN_DIR}}/goimports" ]; then echo "{{BIN_DIR}}/goimports"; else command -v goimports; fi)
    find . -type d \( -path ./internal/db -o -path ./internal/pb \) -prune -o -type f -name '*.go' -exec "$GOIMPORTS" -w {} +
    go mod tidy

# Clean backend build artifacts
[group('backend')]
backend-clean:
    rm -rf "{{BIN_DIR}}" "{{COVERAGE_DIR}}"

# ==============================================================================
# Frontend Commands
# ==============================================================================

# Install frontend dependencies
[group('frontend')]
frontend-install:
    cd "{{FRONTEND_DIR}}" && pnpm install

# Start frontend dev server
[group('frontend')]
frontend-dev:
    cd "{{FRONTEND_DIR}}" && pnpm dev

# Start frontend dev server against production API
[group('frontend')]
frontend-dev-prod:
    #!/usr/bin/env bash
    set -euo pipefail
    health() {
    curl -fs --max-time 2 http://127.0.0.1:7000/health >/dev/null 2>&1
    }
    if ! health; then
    echo "Starting production API tunnel: ssh -N -L 7000:localhost:7000 aq"
    ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -N -L 7000:localhost:7000 aq &
    tunnel_pid=$!
    trap 'kill "$tunnel_pid" 2>/dev/null || true' EXIT INT TERM
    for _ in {1..20}; do
    if health; then
    break
    fi
    if ! kill -0 "$tunnel_pid" 2>/dev/null; then
    wait "$tunnel_pid" || true
    echo "Production API tunnel exited before becoming ready"
    exit 1
    fi
    sleep 0.5
    done
    if ! health; then
    echo "Production API tunnel did not become ready at http://127.0.0.1:7000"
    exit 1
    fi
    fi
    cd "{{FRONTEND_DIR}}"
    VITE_API_BASE_URL=http://127.0.0.1:7000 pnpm dev

# Build frontend
[group('frontend')]
frontend-build:
    cd "{{FRONTEND_DIR}}" && pnpm build

# Lint frontend code
[group('frontend')]
frontend-lint:
    cd "{{FRONTEND_DIR}}" && pnpm lint

# Format frontend code
[group('frontend')]
frontend-format:
    cd "{{FRONTEND_DIR}}" && pnpm format

# Check frontend formatting
[group('frontend')]
frontend-format-check:
    cd "{{FRONTEND_DIR}}" && pnpm format-check

# Run frontend type checking
[group('frontend')]
frontend-type-check:
    cd "{{FRONTEND_DIR}}" && pnpm routes-gen && pnpm paraglide-gen && pnpm type-check

# Run frontend unit tests
[group('frontend')]
frontend-test:
    cd "{{FRONTEND_DIR}}" && pnpm test

# Run the complete local browser suite, including rollback-safe mutations
[group('frontend')]
frontend-e2e:
    cd "{{FRONTEND_DIR}}" && pnpm test:e2e

# Run the complete suite through an explicit SSH tunnel to aq.
[group('frontend')]
frontend-e2e-aq:
    cd "{{FRONTEND_DIR}}" && \
    E2E_REMOTE_HOST=aq \
    E2E_REMOTE_DB_CONTAINER="${E2E_REMOTE_DB_CONTAINER:-daca-prod-db}" \
    E2E_REMOTE_MINIO_CONTAINER="${E2E_REMOTE_MINIO_CONTAINER:-daca-prod-minio}" \
    E2E_BACKEND_COMMAND="ssh -o BatchMode=yes -o ExitOnForwardFailure=yes -o ServerAliveInterval=30 -o ServerAliveCountMax=20 -N -L 7000:localhost:7000 aq" \
    pnpm test:e2e

[group('frontend')]
e2e-principal-status principal_id='':
    #!/usr/bin/env bash
    set -euo pipefail
    env_file="src/frontend/.env.e2e.local"
    if [ ! -f "$env_file" ]; then
      echo "Missing $env_file. Copy src/frontend/.env.e2e.local.template and fill credentials." >&2
      exit 1
    fi
    principal_id="{{principal_id}}"
    read_env_value() {
      local key=$1
      awk -F= -v k="$key" '$1==k {sub(/\r/,""); print $2; exit}' "$env_file"
    }
    if [ -z "$principal_id" ]; then
      principal_id="$(read_env_value E2E_EXPECTED_PRINCIPAL_ID)"
    fi
    if [ -z "$principal_id" ]; then
      echo "E2E_EXPECTED_PRINCIPAL_ID not found. Set principal_id explicitly." >&2
      exit 1
    fi
    ./bin/adalqarau-e2e-principal status --principal-id "$principal_id"

[group('frontend')]
e2e-principal-rotate principal_id='':
    #!/usr/bin/env bash
    set -euo pipefail
    env_file="src/frontend/.env.e2e.local"
    if [ ! -f "$env_file" ]; then
      echo "Missing $env_file. Copy src/frontend/.env.e2e.local.template and fill credentials." >&2
      exit 1
    fi
    principal_id="{{principal_id}}"
    read_env_value() {
      local key=$1
      awk -F= -v k="$key" '$1==k {sub(/\r/,""); print $2; exit}' "$env_file"
    }
    if [ -z "$principal_id" ]; then
      principal_id="$(read_env_value E2E_EXPECTED_PRINCIPAL_ID)"
    fi
    if [ -z "$principal_id" ]; then
      echo "E2E_EXPECTED_PRINCIPAL_ID not found. Set principal_id explicitly." >&2
      exit 1
    fi
    if [ -n "${E2E_PASSWORD:-}" ]; then
      password="$E2E_PASSWORD"
    else
      password="$(read_env_value E2E_PASSWORD)"
      if [ -z "$password" ]; then
        echo "No E2E_PASSWORD. Set environment E2E_PASSWORD or fill src/frontend/.env.e2e.local." >&2
        exit 1
      fi
    fi
    printf '%s' "$password" | E2E_PRINCIPAL_REMOTE_HOST=aq ./bin/adalqarau-e2e-principal rotate --principal-id "$principal_id" --password-stdin

[group('frontend')]
e2e-aq-setup principal_id='':
    #!/usr/bin/env bash
    set -euo pipefail
    set +e
    status_output="$(just e2e-principal-status {{principal_id}} 2>&1)"
    status_code=$?
    set -e
    if [ "$status_code" -ne 0 ]; then
      if printf '%s\n' "$status_output" | grep -q "e2e suite owner principal is unavailable"; then
        printf '%s\n' "$status_output"
        just e2e-principal-rotate {{principal_id}}
      else
        printf '%s\n' "$status_output" >&2
        exit "$status_code"
      fi
    else
      printf '%s\n' "$status_output"
    fi

# Run the complete local browser suite
[group('combined')]
e2e *args:
    just frontend-e2e {{args}}

[group('combined')]
e2e-aq *args:
    just e2e-aq-setup
    just frontend-e2e-aq {{args}}

# Run the read-only API latency guardrail against an immutable dev/replica fixture
[group('frontend')]
api-latency-slo environment snapshot api_base_url suspicious_region_id suspicious_trade_method samples="30" warmups="5":
    #!/usr/bin/env bash
    set -euo pipefail
    case "{{environment}}" in
      dev|replica) ;;
      *) echo "environment must be dev or replica" >&2; exit 2 ;;
    esac
    test -n "{{snapshot}}" || { echo "snapshot must be non-empty" >&2; exit 2; }
    test -n "{{api_base_url}}" || { echo "api_base_url must be non-empty" >&2; exit 2; }
    case "{{suspicious_region_id}}" in
      ''|*[!0-9]*) echo "suspicious_region_id must be a positive integer" >&2; exit 2 ;;
    esac
    test "{{suspicious_region_id}}" -gt 0 || { echo "suspicious_region_id must be positive" >&2; exit 2; }
    test -n "{{suspicious_trade_method}}" || { echo "suspicious_trade_method must be non-empty" >&2; exit 2; }
    cd "{{FRONTEND_DIR}}"
    pnpm test:e2e:deps
    run_id=$(< /proc/sys/kernel/random/uuid)
    E2E_MODE= \
      E2E_RUN_ID="$run_id" \
      E2E_LATENCY_SLO_SAFE_ENV="{{environment}}" \
      E2E_LATENCY_SLO_SNAPSHOT="{{snapshot}}" \
      E2E_LATENCY_SLO_BASE_URL="{{api_base_url}}" \
      E2E_LATENCY_SLO_SUSPICIOUS_REGION_ID="{{suspicious_region_id}}" \
      E2E_LATENCY_SLO_SUSPICIOUS_TRADE_METHOD="{{suspicious_trade_method}}" \
      E2E_LATENCY_SLO_SAMPLE_COUNT="{{samples}}" \
      E2E_LATENCY_SLO_WARMUP_COUNT="{{warmups}}" \
      E2E_REMOTE_MUTATIONS=0 \
      E2E_REMOTE_API_CONTAINER= \
      E2E_REMOTE_MINIO_CONTAINER= \
      E2E_BACKEND_COMMAND= \
      E2E_SKIP_BACKEND=1 \
      E2E_SKIP_FRONTEND=1 \
      E2E_AUTH_KEY= \
      pnpm exec playwright test e2e/search-performance.spec.ts

# Generate frontend Connect types from proto
[group('frontend')]
frontend-generate:
    cd "{{FRONTEND_DIR}}" && PATH="{{BIN_DIR}}:$PATH" pnpm grpc-gen && pnpm paraglide-gen

# Preview frontend build
[group('frontend')]
frontend-preview:
    cd "{{FRONTEND_DIR}}" && pnpm preview

# ==============================================================================
# Internal Backend Targets
# ==============================================================================

# Generate code with buf
[private]
_buf-gen:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    BUF=$(if [ -x "bin/buf" ]; then echo "bin/buf"; else command -v buf; fi)
    PATH="$(pwd)/bin:$PATH" $BUF generate

# Fix proto import paths
[private]
_fix-imports:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    SED_INPLACE=(-i)
    if [ "$(uname)" = "Darwin" ]; then
    SED_INPLACE=(-i '')
    fi
    find internal/pb -name "*.pb.go" -exec sed "${SED_INPLACE[@]}" \
    -e 's|github.com/QaraLabs/adalqarau/src/backend/internal/pb/google/api|google.golang.org/genproto/googleapis/api|g' \
    -e 's|google.golang.org/genproto/googleapis/google/api|google.golang.org/genproto/googleapis/api|g' \
    -e 's|google.golang.org/genproto/googleapis/google/protobuf|google.golang.org/protobuf/types/known|g' \
    {} +

# Generate SQLC database code
[private]
_sqlc-gen:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    SQLC=$(if [ -x "bin/sqlc" ]; then echo "bin/sqlc"; else command -v sqlc; fi)
    $SQLC generate

# Generate RPC stubs
[private]
_gen-stubs:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    go run scripts/generate_rpc_stubs/main.go

# Generate config
[private]
_gen-config:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    go run scripts/generate_config/main.go

# Run go generate
[private]
_go-generate:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    grep -rl '//go:generate minimock.*-o ./mocks' internal/service --include="*.go" 2>/dev/null | \
    xargs -I{} dirname {} | sort -u | xargs -I{} mkdir -p {}/mocks || true
    PATH="{{BIN_DIR}}:$PATH" go generate ./...

# Generated service minimocks must remain local build artifacts, not repository inputs
[private]
_check-service-mock-tracking:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{ROOT_DIR}}"
    tracked=$(git ls-files 'src/backend/internal/service/**/mocks/*_mock.go')
    if [ -n "$tracked" ]; then
      echo "Generated service minimocks must not be tracked:" >&2
      echo "$tracked" >&2
      exit 1
    fi
