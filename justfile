# AdalQarau repository commands

set shell := ["bash", "-c"]

# ==============================================================================
# Configuration
# ==============================================================================

PROJECT_MODULE := "github.com/QaraLabs/adalqarau/src/backend"

# Directories
ROOT_DIR := justfile_directory()
BACKEND_DIR := ROOT_DIR / "src/backend"
FRONTEND_DIR := ROOT_DIR / "src/frontend"
BIN_DIR := BACKEND_DIR / "bin"
PROTO_DIR := ROOT_DIR / "src/protobuf"
VENDOR_PROTO := BACKEND_DIR / "vendor.protogen"
COVERAGE_DIR := BACKEND_DIR / "coverage"


# Test configuration
TEST_EXCLUDE := "vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks"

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

# Run backend and frontend unit tests
[group('combined')]
test: backend-test frontend-test
    @echo "✓ All tests complete"

# Full release preparation (generate/format → lint → test → build)
[group('combined')]
release: generate lint test build
    @echo "✓ Release preparation complete"

# Prepare local configuration and install frontend dependencies
[group('combined')]
bootstrap: backend-config-init frontend-install
    @echo "Edit src/backend/.env, then run: just backend-config-check"

# ==============================================================================
# Backend Commands
# ==============================================================================

# Generate and format all backend code (proto + SQLC + stubs + config)
[group('backend')]
backend-generate: _buf-gen _fix-imports _sqlc-gen _gen-stubs _gen-config _go-generate
    just backend-format
    just _check-service-mock-tracking
    @echo "✓ Backend code generation and formatting complete"

# Create the ignored local backend environment file without overwriting one
[group('backend')]
backend-config-init:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    if [ -e .env ]; then
      echo "src/backend/.env already exists; leaving it unchanged"
      exit 0
    fi
    install -m 600 .env.example .env
    echo "Created src/backend/.env with owner-only permissions"

# Validate required backend settings and render the Compose model
[group('backend')]
backend-config-check:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    if [ ! -f .env ]; then
      echo "src/backend/.env is missing; run: just backend-config-init" >&2
      exit 1
    fi
    required=(
      DB_USER DB_PASSWORD DB_NAME GZ_BASE_URL GZ_TOKEN JWT_AUTH_KEY ADMIN_EMAIL
      AUTHULA_BASE_URL AUTHULA_FRONTEND_URL AUTHULA_SECRET AUTHULA_DATABASE_URL
      GOOGLE_CLIENT_ID GOOGLE_CLIENT_SECRET RUSTFS_BUCKET RUSTFS_ACCESS_KEY
      RUSTFS_SECRET_KEY RUSTFS_PUBLIC_URL
    )
    invalid=()
    for key in "${required[@]}"; do
      value=$(awk -v key="$key" 'index($0, key "=") == 1 { value=substr($0, length(key) + 2) } END { print value }' .env)
      case "$value" in
        ""|*replace-with-*|*.example) invalid+=("$key") ;;
      esac
    done
    if [ "${#invalid[@]}" -ne 0 ]; then
      echo "Configure these variables in src/backend/.env:" >&2
      printf '  %s\n' "${invalid[@]}" >&2
      exit 1
    fi
    command -v docker >/dev/null || {
      echo "docker is required to validate the Compose model" >&2
      exit 1
    }
    docker compose --env-file .env config --quiet
    echo "✓ Backend configuration is complete and Compose is valid"


# Build backend binaries from the checked-in generated sources
[group('backend')]
backend-build:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    mkdir -p bin
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-migrator ./cmd/migrator
    go build -v -ldflags "{{LDFLAGS}}" -o bin/adalqarau-runtime ./cmd/runtime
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


# Generate code and run backend linters
[group('backend')]
backend-lint: backend-generate
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{ROOT_DIR}}"
    BUF=$(scripts/require-tool.sh buf "{{BIN_DIR}}/buf")
    GOLANGCI_LINT=$(scripts/require-tool.sh golangci-lint "{{BIN_DIR}}/golangci-lint")
    PROTOLINT=$(scripts/require-tool.sh protolint "{{BIN_DIR}}/protolint")
    SQUAWK=$(scripts/require-tool.sh squawk "{{BIN_DIR}}/squawk")
    cd "{{BACKEND_DIR}}"
    $GOLANGCI_LINT run --config=.golangci.pipeline.yaml ./...
    cd "{{ROOT_DIR}}"
    src/backend/scripts/lint-migrations.sh "$SQUAWK" "{{BACKEND_DIR}}"
    $BUF lint "{{PROTO_DIR}}"
    $PROTOLINT lint "{{PROTO_DIR}}/api"

# Format handwritten backend code
[group('backend')]
backend-format:
    #!/usr/bin/env bash
    set -euo pipefail
    cd "{{BACKEND_DIR}}"
    find . -type d \( -path ./internal/db -o -path ./internal/pb \) -prune -o -type f -name '*.go' -exec gofmt -s -w {} +
    GOIMPORTS=$("{{ROOT_DIR}}/scripts/require-tool.sh" goimports "{{BIN_DIR}}/goimports")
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
    cd "{{FRONTEND_DIR}}" && pnpm install --frozen-lockfile

# Start frontend dev server
[group('frontend')]
frontend-dev:
    cd "{{FRONTEND_DIR}}" && API_BASE_URL=http://localhost:7000 VITE_API_BASE_URL=http://localhost:7000 pnpm dev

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
    BUF=$("{{ROOT_DIR}}/scripts/require-tool.sh" buf "{{BIN_DIR}}/buf")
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
    SQLC=$("{{ROOT_DIR}}/scripts/require-tool.sh" sqlc "{{BIN_DIR}}/sqlc")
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
