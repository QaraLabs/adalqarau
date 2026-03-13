# DACA Project Justfile
# Professional build system for both backend (Go) and frontend (Vue 3)

set shell := ["bash", "-c"]

# ==============================================================================
# Configuration
# ==============================================================================

PROJECT_MODULE := "github.com/DACA-Project/daca/src/backend"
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
GOLANGCI_LINT_VERSION := "v1.64.8"
PROTOLINT_VERSION := "v0.55.6"
SQUAWK_VERSION := "v2.34.0"
MINIMOCK_VERSION := "v3.4.7"
PROTOC_GEN_GO_VERSION := "v1.36.10"
PROTOC_GATEWAY_VERSION := "v2.28.0"
PROTOC_VALIDATE_VERSION := "v1.2.1"
PROTOC_OPENAPI_VERSION := "latest"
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

# Generate all code (backend proto + frontend OpenAPI types)
[group('combined')]
generate: backend-generate frontend-openapi
    @echo "✓ All code generation complete"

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
test: backend-test frontend-type-check
    @echo "✓ All tests complete"

# Full release preparation (generate → format → lint → test)
[group('combined')]
release: generate format lint test
    @echo "✓ Release preparation complete"

# ==============================================================================
# Backend Commands
# ==============================================================================

# Generate all backend code (proto + stubs + config)
[group('backend')]
backend-generate: _buf-gen _fix-imports _gen-stubs _gen-config _go-generate
    @echo "✓ Backend code generation complete"

# Install backend generation tools locally into src/backend/bin
[group('backend')]
backend-install-tools:
    #!/usr/bin/env bash
    set -euo pipefail
    mkdir -p "{{BIN_DIR}}"
    GOBIN="{{BIN_DIR}}" go install google.golang.org/protobuf/cmd/protoc-gen-go@{{PROTOC_GEN_GO_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@{{PROTOC_GATEWAY_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/envoyproxy/protoc-gen-validate@{{PROTOC_VALIDATE_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/sudorandom/protoc-gen-connect-openapi@{{PROTOC_OPENAPI_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@{{PROTOC_VTPROTO_VERSION}}
    GOBIN="{{BIN_DIR}}" go install connectrpc.com/connect/cmd/protoc-gen-connect-go@{{PROTOC_CONNECT_VERSION}}
    GOBIN="{{BIN_DIR}}" go install github.com/gojuno/minimock/v3/cmd/minimock@{{MINIMOCK_VERSION}}
    echo "✓ Backend generation tools installed to {{BIN_DIR}}"

# Build backend binaries
[group('backend')]
backend-build:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    mkdir -p bin
    go build -v -ldflags "{{LDFLAGS}}" -o bin/daca-api ./cmd/api
    go build -v -ldflags "{{LDFLAGS}}" -o bin/daca-cronjobs ./cmd/cronjobs
    go build -v -ldflags "{{LDFLAGS}}" -o bin/telegram-bot ./cmd/telegram_bot
    go build -v -ldflags "{{LDFLAGS}}" -o bin/sync-contracts ./cmd/sync_contracts
    echo "✓ Backend build complete (version: {{GIT_VERSION}}, commit: {{GIT_COMMIT}})"

# Run backend tests with coverage
[group('backend')]
backend-test:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    mkdir -p coverage
    PKGS=$(go list ./... | grep -vE '({{TEST_EXCLUDE}})' | grep -v '^{{PROJECT_MODULE}}$')
    if [ -n "$PKGS" ]; then
    go test -count=1 -coverprofile=coverage/coverage.out -covermode=atomic $PKGS
    go tool cover -func=coverage/coverage.out | tail -1
    go tool cover -html=coverage/coverage.out -o coverage/coverage.html
    else
    echo "No packages to test"
    fi

# Run backend tests with race detector
[group('backend')]
backend-test-race:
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

# Run backend linters
[group('backend')]
backend-lint:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{ROOT_DIR}}"
    BUF=$(command -v buf 2>/dev/null || echo "src/backend/bin/buf")
    GOLANGCI_LINT=$(command -v golangci-lint 2>/dev/null || echo "src/backend/bin/golangci-lint")
    PROTOLINT=$(command -v protolint 2>/dev/null || echo "src/backend/bin/protolint")
    SQUAWK=$(command -v squawk 2>/dev/null || echo "src/backend/bin/squawk")
    cd "{{BACKEND_DIR}}"
    $GOLANGCI_LINT run --config=.golangci.pipeline.yaml ./...
    if [ -f .squawk.toml ]; then
    $SQUAWK --config=.squawk.toml ./migrations/*.sql
    else
    $SQUAWK --exclude=ban-drop-table ./migrations/*.sql
    fi
    cd "{{ROOT_DIR}}"
    $BUF lint "{{PROTO_DIR}}"
    $PROTOLINT lint "{{PROTO_DIR}}/api"

# Format backend code
[group('backend')]
backend-format:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    gofmt -s -w .
    goimports -w .
    golines -w .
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
    cd "{{FRONTEND_DIR}}" && pnpm type-check

# Generate frontend types from backend proto (OpenAPI)
[group('frontend')]
frontend-openapi:
    cd "{{FRONTEND_DIR}}" && pnpm openapi-local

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
    cd "{{ROOT_DIR}}"
    BUF=$(command -v buf 2>/dev/null || echo "src/backend/bin/buf")
    PROTOC_GO=$(command -v protoc-gen-go 2>/dev/null || echo "src/backend/bin/protoc-gen-go")
    PROTOC_GATEWAY=$(command -v protoc-gen-grpc-gateway 2>/dev/null || echo "src/backend/bin/protoc-gen-grpc-gateway")
    PROTOC_VALIDATE=$(command -v protoc-gen-validate 2>/dev/null || echo "src/backend/bin/protoc-gen-validate")
    PROTOC_OPENAPI=$(command -v protoc-gen-connect-openapi 2>/dev/null || echo "src/backend/bin/protoc-gen-connect-openapi")
    PROTOC_VTPROTO=$(command -v protoc-gen-go-vtproto 2>/dev/null || echo "src/backend/bin/protoc-gen-go-vtproto")
    PROTOC_CONNECT=$(command -v protoc-gen-connect-go 2>/dev/null || echo "src/backend/bin/protoc-gen-connect-go")
    VERSION=$(git describe --tags --match 'backend-v*' --always 2>/dev/null || git describe --tags --always 2>/dev/null || echo "dev")
    printf '%s\n' \
    "version: v1" \
    "managed:" \
    "  enabled: true" \
    "  go_package_prefix:" \
    "    default: {{PROJECT_MODULE}}/internal/pb" \
    "    override:" \
    "      buf.build/vendor/protogen: google.golang.org/genproto/googleapis" \
    "plugins:" \
    "  - name: go" \
    "    out: src/backend/internal/pb" \
    "    opt: paths=source_relative" \
    "    path: $PROTOC_GO" \
    "    strategy: directory" \
    "  - name: grpc-gateway" \
    "    out: src/backend/internal/pb" \
    "    opt: [logtostderr=true, paths=source_relative]" \
    "    path: $PROTOC_GATEWAY" \
    "    strategy: directory" \
    "  - name: gen-validate" \
    "    out: src/backend/internal/pb" \
    "    opt: [lang=go, paths=source_relative]" \
    "    path: $PROTOC_VALIDATE" \
    "    strategy: directory" \
    "  - name: openapi" \
    "    out: src/backend/api/swagger" \
    "    path: $PROTOC_OPENAPI" \
    "    strategy: all" \
    "    opt:" \
    "      - path=openapi.yaml" \
    "      - format=yaml" \
    "      - features=connectrpc;google.api.http;protovalidate" \
    "      - short-service-tags" \
    "  - name: go-vtproto" \
    "    out: src/backend/internal/pb" \
    "    opt: [features=marshal+unmarshal+size+grpc, paths=source_relative]" \
    "    path: $PROTOC_VTPROTO" \
    "    strategy: directory" \
    "  - name: connect-go" \
    "    out: src/backend/internal/pb" \
    "    opt: paths=source_relative" \
    "    path: $PROTOC_CONNECT" \
    "    strategy: directory" \
    > "{{PROTO_DIR}}/buf.gen.yaml"
    $BUF generate --template "{{PROTO_DIR}}/buf.gen.yaml" "{{PROTO_DIR}}"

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
    -e 's|github.com/DACA-Project/daca/src/backend/internal/pb/google/api|google.golang.org/genproto/googleapis/api|g' \
    -e 's|google.golang.org/genproto/googleapis/google/api|google.golang.org/genproto/googleapis/api|g' \
    -e 's|google.golang.org/genproto/googleapis/google/protobuf|google.golang.org/protobuf/types/known|g' \
    {} +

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

# Fetch Google protobuf
[private]
