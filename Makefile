###############################################################################
# DACA-API – unified Makefile (Good Makefiles + deploy helpers)
#####################################################################################################
# HIDDEN COMMANDS (not visible in help - sorted alphabetically)
#####################################################################################################################################
SHELL                := /usr/bin/env bash
.DEFAULT_GOAL        := help

###############################################################################
# VARIABLES
###############################################################################

# ---------------------------------------------------------------------------
# Project configuration
# ---------------------------------------------------------------------------
MAIN_BRANCH          ?= main
PROJECT_MODULE       ?= github.com/DACA-Project/daca-api

# ---------------------------------------------------------------------------
# Directory paths
# ---------------------------------------------------------------------------
BIN_DIR              := $(CURDIR)/bin
PROTO_DIR            := api
VENDOR_PROTO_DIR     := $(CURDIR)/vendor.protogen
MIGRATIONS_DIR       := $(CURDIR)/migrations
COVERAGE_DIR         := $(CURDIR)/coverage

# ---------------------------------------------------------------------------
# File paths
# ---------------------------------------------------------------------------
CONFIG_FILE          := $(CURDIR)/config/config.yaml
SQUAWK_CONFIG        := $(CURDIR)/.squawk.toml
COVERAGE_FILE        := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML        := $(COVERAGE_DIR)/coverage.html

# ---------------------------------------------------------------------------
# Patterns and globs
# ---------------------------------------------------------------------------
MIGRATION_PATTERN    := ./migrations/*.sql

# ---------------------------------------------------------------------------
# Test exclusions (folders to skip during testing)
# Examples: scripts|internal/tools/logger|pagination
# Leave empty to test ALL packages
# ---------------------------------------------------------------------------
TEST_EXCLUDE_DIRS    := vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks

# ---------------------------------------------------------------------------
# Tool versions
# ---------------------------------------------------------------------------
BUF_VERSION          ?= v1.4.0
GOLANGCI_LINT_VERSION?= v1.64.8
PROTOLINT_VERSION    ?= v0.55.6
SQUAWK_VERSION       ?= v2.11.0

# ---------------------------------------------------------------------------
# Tool paths (prefer local bin/ for version control, fallback to system)
# ---------------------------------------------------------------------------
BUF              := $(shell command -v buf 2>/dev/null || echo $(BIN_DIR)/buf)
GOLANGCI_LINT    := $(shell test -f $(BIN_DIR)/golangci-lint && echo $(BIN_DIR)/golangci-lint || command -v golangci-lint 2>/dev/null)
PROTOLINT        := $(shell command -v protolint 2>/dev/null || echo $(BIN_DIR)/protolint)
SQUAWK           := $(shell command -v squawk 2>/dev/null || echo $(BIN_DIR)/squawk)
GOOSE            := $(shell command -v goose 2>/dev/null || echo $(BIN_DIR)/goose)
STATIK           := $(shell command -v statik 2>/dev/null || echo $(BIN_DIR)/statik)
PROTOC_GEN_GO    := $(shell command -v protoc-gen-go 2>/dev/null || echo $(BIN_DIR)/protoc-gen-go)
PROTOC_GEN_GO_GRPC := $(shell command -v protoc-gen-go-grpc 2>/dev/null || echo $(BIN_DIR)/protoc-gen-go-grpc)
PROTOC_GEN_GRPC_GW := $(shell command -v protoc-gen-grpc-gateway 2>/dev/null || echo $(BIN_DIR)/protoc-gen-grpc-gateway)
PROTOC_GEN_OPENAPIV2 := $(shell command -v protoc-gen-openapiv2 2>/dev/null || echo $(BIN_DIR)/protoc-gen-openapiv2)
PROTOC_GEN_VALIDATE := $(shell command -v protoc-gen-validate 2>/dev/null || echo $(BIN_DIR)/protoc-gen-validate)
PROTOC_GEN_VTPROTO := $(shell command -v protoc-gen-go-vtproto 2>/dev/null || echo $(BIN_DIR)/protoc-gen-go-vtproto)
PROTOC_GEN_OPENAPI := $(shell command -v protoc-gen-openapi 2>/dev/null || echo $(BIN_DIR)/protoc-gen-openapi)

###############################################################################
# PUBLIC COMMANDS (visible in help - sorted alphabetically)
###############################################################################

# ---------------------------------------------------------------------------
# Help command (default target)
# ---------------------------------------------------------------------------
help: ## Show all available tasks (default target)
	@echo -e "\n\033[1mAvailable tasks\033[0m"; \
	grep -E '^[a-zA-Z0-9_.-]+:.*##' $(MAKEFILE_LIST) \
		| grep -vE '^\.' \
		| awk 'BEGIN {FS=":.*##"} {printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2}' ; \
	echo ""

# ---------------------------------------------------------------------------
# Build and compilation commands
# ---------------------------------------------------------------------------
build: ## Build daca-api & daca-cronjobs binaries
	go build -v -o $(BIN_DIR)/daca-api ./cmd/api
	go build -v -o $(BIN_DIR)/daca-cronjobs ./cmd/cronjobs
	go build -v -o $(BIN_DIR)/telegram-bot ./cmd/cronjobs/telegram_bot

# ---------------------------------------------------------------------------
# Clean up commands
# ---------------------------------------------------------------------------
clean: ## Remove built artefacts, vendor protos & coverage files
	rm -rf $(BIN_DIR) $(VENDOR_PROTO_DIR) $(COVERAGE_FILE) $(COVERAGE_HTML)

# ---------------------------------------------------------------------------
# Deployment commands
# ---------------------------------------------------------------------------
build-local: ## Build Docker image from local code
	docker build --build-arg BUILD_HASH=$$(git rev-parse --short HEAD) -t daca-api:local .

deploy: ## Re-deploy app containers (compose.apps)
	docker pull ghcr.io/daca-project/daca-api:main && \
	docker compose -f docker-compose.apps.yaml down && sleep 2 && \
	docker volume rm -f daca-api_app_data || true && \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.apps.yaml up -d && sleep 2

deploy-local: build-local deploy-databases-local ## Build and deploy all services from local code
	docker compose -f docker-compose.apps.local.yaml down && sleep 2 && \
	docker volume rm -f daca-api_app_data || true && \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	docker compose -f docker-compose.apps.local.yaml up -d && sleep 2

deploy-local-only: build-local ## Build and deploy only app containers (databases must be running)
	docker compose -f docker-compose.apps.local.yaml down && sleep 2 && \
	docker volume rm -f daca-api_app_data || true && \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	docker compose -f docker-compose.apps.local.yaml up -d && sleep 2

deploy-databases-local: ## Start database containers (PostgreSQL, MinIO, Vault)
	docker compose -f docker-compose.databases.yaml up -d

deploy-databases: ## Re-deploy DB containers (compose.databases)
	docker pull ghcr.io/daca-project/daca-api:main && \
	docker compose -f docker-compose.databases.yaml down && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.databases.yaml up -d && sleep 5

deploy-swagger: ## Deploy Swagger UI container (compose.swagger)
	docker compose -f docker-compose.swagger.yaml down && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.swagger.yaml up -d && sleep 2

stop-all: ## Stop all containers (apps + databases + swagger)
	docker compose -f docker-compose.apps.local.yaml down 2>/dev/null || true
	docker compose -f docker-compose.apps.yaml down 2>/dev/null || true
	docker compose -f docker-compose.databases.yaml down 2>/dev/null || true
	docker compose -f docker-compose.swagger.yaml down 2>/dev/null || true
	@echo "All containers stopped"

stop-local: ## Stop local app containers only
	docker compose -f docker-compose.apps.local.yaml down
	@echo "Local app containers stopped"

stop-apps: ## Stop production app containers only
	docker compose -f docker-compose.apps.yaml down
	@echo "Production app containers stopped"

stop-databases: ## Stop database containers (PostgreSQL, MinIO, Vault)
	docker compose -f docker-compose.databases.yaml down
	@echo "Database containers stopped"

# ---------------------------------------------------------------------------
# Test environment deployment
# ---------------------------------------------------------------------------
deploy-test: ## Deploy test environment (all test services)
	docker compose -f docker-compose.databases.test.yaml up -d && sleep 5 && \
	docker compose -f docker-compose.apps.test.yaml up -d && sleep 2 && \
	docker compose -f docker-compose.swagger.test.yaml up -d && sleep 2
	@echo "Test environment deployed on ports: DB:6432, MinIO:9100-9101, Vault:8300, API:7100, Swagger:7103"

deploy-test-databases: ## Start test database containers only
	docker compose -f docker-compose.databases.test.yaml up -d
	@echo "Test databases started on ports: DB:6432, MinIO:9100-9101, Vault:8300"

deploy-test-apps: ## Start test app containers only (requires test databases)
	docker compose -f docker-compose.apps.test.yaml up -d
	@echo "Test apps started on port: API:7100"

deploy-test-swagger: ## Start test Swagger UI only
	docker compose -f docker-compose.swagger.test.yaml up -d
	@echo "Test Swagger UI started on port: 7103"

stop-test: ## Stop all test environment containers
	docker compose -f docker-compose.apps.test.yaml down 2>/dev/null || true
	docker compose -f docker-compose.databases.test.yaml down 2>/dev/null || true
	docker compose -f docker-compose.swagger.test.yaml down 2>/dev/null || true
	@echo "All test environment containers stopped"

stop-test-apps: ## Stop test app containers only
	docker compose -f docker-compose.apps.test.yaml down
	@echo "Test app containers stopped"

stop-test-databases: ## Stop test database containers only
	docker compose -f docker-compose.databases.test.yaml down
	@echo "Test database containers stopped"

# ---------------------------------------------------------------------------
# Combined environment management
# ---------------------------------------------------------------------------
deploy-all: deploy-databases deploy deploy-swagger deploy-test ## Deploy both production and test environments

stop-all-envs: stop-all stop-test ## Stop all containers (production + test)

stop-swagger: ## Stop Swagger UI container
	docker compose -f docker-compose.swagger.yaml down
	@echo "Swagger container stopped"

# ---------------------------------------------------------------------------
# Code formatting commands
# ---------------------------------------------------------------------------
format: ## Run all code formatters
	gofmt -s -w .
	goimports -w .
	golines -w .
	go mod tidy
	npx prettier --write "**/*.{md,yaml,yml,json}"

# ---------------------------------------------------------------------------
# Code generation commands
# ---------------------------------------------------------------------------
generate: ## Generate protobuf, RPC stubs, config, mocks, OpenAPI & run go:generate
	$(MAKE) .inject_openapi_version
	$(BUF) generate $(PROTO_DIR)
	$(MAKE) .fix_googleapis_imports
	$(MAKE) .generate_rpc_stubs
	$(MAKE) .generate_config
	PATH="$(BIN_DIR):$$PATH" go generate ./...

generate-full: deps generate ## deps + generate combo

# ---------------------------------------------------------------------------
# Linting commands
# ---------------------------------------------------------------------------
lint: .lint-go .lint-migrations .lint-protobuf ## Run all linters

lint-full: .lint-go-full .lint-migrations .lint-protobuf ## Run all linters (full)

# ---------------------------------------------------------------------------
# Release preparation commands
# ---------------------------------------------------------------------------
prepare-release: ## Prepare release (generate, format, lint, test)
	$(MAKE) generate
	$(MAKE) format
	$(MAKE) lint
	$(MAKE) test

# ---------------------------------------------------------------------------
# Setup and dependency commands
# ---------------------------------------------------------------------------
setup: deps ## Install all dependencies (Go, Protobuf, tools)

force-deps: ## Force reinstall all dependencies (ignores existing installations)
	go mod tidy
	go mod download
	$(MAKE) .deps_protobuf
	$(MAKE) .deps_tools

# ---------------------------------------------------------------------------
# Git and release commands
# ---------------------------------------------------------------------------
tag: ## Create git tag + GitHub release
	@echo "Current branch: $$(git branch --show-current)"
	@read -p "Enter tag name: " tag_name; \
	if [ -z "$$tag_name" ]; then \
		echo "Tag name cannot be empty"; exit 1; fi; \
	read -p "Enter release notes (optional): " release_notes; \
	echo "Creating tag: $$tag_name"; \
	git tag -a $$tag_name -m "Release $$tag_name" && \
	echo "Tag $$tag_name created successfully"; \
	echo "Pushing tag to origin..."; \
	git push origin $$tag_name && \
	echo "Creating GitHub release..."; \
	if [ -z "$$release_notes" ]; then \
		gh release create $$tag_name --title "Release $$tag_name" --generate-notes; \
	else \
		gh release create $$tag_name --title "Release $$tag_name" --notes "$$release_notes"; fi && \
	echo "GitHub release created successfully!"

# ---------------------------------------------------------------------------
# Testing commands
# ---------------------------------------------------------------------------
test: ## Run Go tests with coverage, output HTML
	mkdir -p $(COVERAGE_DIR)
	@if [ -z "$(TEST_EXCLUDE_DIRS)" ]; then \
		echo "Running tests on ALL packages..."; \
		GOMAXPROCS=4 go test -p 4 -parallel 4 -count=1 -coverprofile='$(COVERAGE_FILE)' -covermode=atomic ./...; \
	else \
		echo "Running tests with exclusions: $(TEST_EXCLUDE_DIRS)"; \
		PACKAGES=$$(go list ./... | grep -vE '($(TEST_EXCLUDE_DIRS))' | grep -v '^github.com/DACA-Project/daca-api$$'); \
		if [ -z "$$PACKAGES" ]; then \
			echo "No packages to test after exclusions"; \
			echo "total:	(statements)	0.0%" > $(COVERAGE_FILE); \
		else \
			GOMAXPROCS=4 go test -p 4 -parallel 4 -count=1 -coverprofile='$(COVERAGE_FILE)' -covermode=atomic $$PACKAGES; \
		fi; \
	fi
	@if [ -s $(COVERAGE_FILE) ] && grep -q "mode:" $(COVERAGE_FILE); then \
		go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'; \
		go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML); \
	else \
		echo "No coverage data generated"; \
	fi
# 	open $(COVERAGE_HTML)

test-race: ## Run Go tests with race detection (memory intensive)
	mkdir -p $(COVERAGE_DIR)
	@if [ -z "$(TEST_EXCLUDE_DIRS)" ]; then \
		echo "Running tests with race detection on ALL packages..."; \
		go test -race -count=1 -coverprofile='$(COVERAGE_FILE)' -covermode=atomic ./...; \
	else \
		echo "Running tests with race detection and exclusions: $(TEST_EXCLUDE_DIRS)"; \
		PACKAGES=$$(go list ./... | grep -vE '($(TEST_EXCLUDE_DIRS))' | grep -v '^github.com/DACA-Project/daca-api$$'); \
		if [ -z "$$PACKAGES" ]; then \
			echo "No packages to test after exclusions"; \
			echo "total:	(statements)	0.0%" > $(COVERAGE_FILE); \
		else \
			go test -race -count=1 -coverprofile='$(COVERAGE_FILE)' -covermode=atomic $$PACKAGES; \
		fi; \
	fi
	@if [ -s $(COVERAGE_FILE) ] && grep -q "mode:" $(COVERAGE_FILE); then \
		go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'; \
		go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML); \
	else \
		echo "No coverage data generated"; \
	fi

###############################################################################
# INTERNAL TASKS (hidden from `make help` – all names start with “.”)
###############################################################################

.inject_openapi_version:
	@echo "🔧 Injecting OpenAPI version into buf.gen.yaml"
	@VERSION=$$(git describe --tags --always); \
	if grep -q 'name: openapi' buf.gen.yaml; then \
		sed -i.bak -E "s/(version=)[^ ]+/\1$$VERSION/" buf.gen.yaml; \
		rm -f buf.gen.yaml.bak; \
		echo "✅ Set OpenAPI version to $$VERSION"; \
	else \
		echo "⚠️  openapi plugin not found in buf.gen.yaml"; \
	fi

.fix_google_protobuf_packages:
	@echo "🔧 Fixing Google protobuf package names..."
	@for file in internal/pb/google/protobuf/*.pb.go internal/pb/google/protobuf/*.pb.validate.go; do \
		if [ -f "$$file" ]; then \
			sed -i 's/^package [a-z]*pb$$/package protobuf/' "$$file"; \
		fi; \
	done
	@for file in internal/pb/google/api/*.pb.validate.go; do \
		if [ -f "$$file" ]; then \
			sed -i 's/^package .*/package api/' "$$file"; \
		fi; \
	done
	@echo "✅ Fixed Google protobuf package names"

.generate_rpc_stubs:
	@echo "🚀 Generating RPC stubs for missing implementations..."
	@go run scripts/generate_rpc_stubs/main.go

.generate_config:
	@echo "🔧 Generating Go config structs from YAML..."
	@go run scripts/generate_config/main.go

.deps_protobuf:
	$(MAKE) .clean_protobuf
	$(MAKE) .protobuf_google_core
	$(MAKE) .protobuf_google_api
	$(MAKE) .protobuf_grpc_gateway
	$(MAKE) .protobuf_validate

.deps_tools:
	$(MAKE) .clean_tools
	@mkdir -p $(BIN_DIR)

	# -----------------------------------------------------------------------
	# Go-based toolchain
	# -----------------------------------------------------------------------
	GOBIN=$(BIN_DIR) go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	GOBIN=$(BIN_DIR) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(BIN_DIR) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	GOBIN=$(BIN_DIR) go install github.com/envoyproxy/protoc-gen-validate@latest
	GOBIN=$(BIN_DIR) go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@latest
	GOBIN=$(BIN_DIR) go install github.com/rakyll/statik@latest
	GOBIN=$(BIN_DIR) go install github.com/pressly/goose/v3/cmd/goose@latest
	GOBIN=$(BIN_DIR) go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(BIN_DIR) $(GOLANGCI_LINT_VERSION)

	# -----------------------------------------------------------------------
	# Go-based protobuf linter (protolint)
	# -----------------------------------------------------------------------
	GOBIN=$(BIN_DIR) go install github.com/yoheimuta/protolint/cmd/protolint@$(PROTOLINT_VERSION)

	# -----------------------------------------------------------------------
	# Rust-based SQL migration linter (Squawk) – installed into $(BIN_DIR)
	# -----------------------------------------------------------------------
	@echo "📦 Installing Squawk $(strip $(SQUAWK_VERSION))"
	@ARCH=$$(uname -m); \
	OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
	VER=$(strip $(SQUAWK_VERSION)); \
	case $$OS in \
		darwin) \
			if [ "$$ARCH" = "arm64" ] || [ "$$ARCH" = "aarch64" ]; then \
				FILE=squawk-darwin-arm64 ; \
			else \
				FILE=squawk-darwin-x64 ; \
			fi ;; \
		linux) \
			FILE=squawk-linux-x64 ;; \
		*) \
			echo "Unsupported OS: $$OS" >&2; exit 1 ;; \
	esac; \
	URL="https://github.com/sbdchd/squawk/releases/download/$$VER/$$FILE"; \
	echo "🔗 $$URL"; \
	curl -sSLf "$$URL" -o $(BIN_DIR)/squawk; \
	chmod +x $(BIN_DIR)/squawk; \
	echo "✅ Squawk installed successfully at $(BIN_DIR)/squawk"

.clean_tools:
	rm -rf $(BIN_DIR)

.clean_protobuf:
	rm -rf $(VENDOR_PROTO_DIR)

.protobuf_google_core:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 https://github.com/protocolbuffers/protobuf $(VENDOR_PROTO_DIR)/protobuf
	cd $(VENDOR_PROTO_DIR)/protobuf && git sparse-checkout set --no-cone src/google/protobuf && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/google
	mv $(VENDOR_PROTO_DIR)/protobuf/src/google/protobuf $(VENDOR_PROTO_DIR)/google
	rm -rf $(VENDOR_PROTO_DIR)/protobuf

.protobuf_google_api:
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 https://github.com/googleapis/googleapis $(VENDOR_PROTO_DIR)/googleapis
	cd $(VENDOR_PROTO_DIR)/googleapis && git sparse-checkout set --no-cone google/api && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/google
	mv $(VENDOR_PROTO_DIR)/googleapis/google/api $(VENDOR_PROTO_DIR)/google
	rm -rf $(VENDOR_PROTO_DIR)/googleapis

.protobuf_grpc_gateway:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 https://github.com/grpc-ecosystem/grpc-gateway $(VENDOR_PROTO_DIR)/grpc-ecosystem
	cd $(VENDOR_PROTO_DIR)/grpc-ecosystem && git sparse-checkout set --no-cone protoc-gen-openapiv2/options && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/protoc-gen-openapiv2
	mv $(VENDOR_PROTO_DIR)/grpc-ecosystem/protoc-gen-openapiv2/options $(VENDOR_PROTO_DIR)/protoc-gen-openapiv2
	rm -rf $(VENDOR_PROTO_DIR)/grpc-ecosystem

.protobuf_validate:
	git clone -b main --single-branch --depth=2 --filter=tree:0 https://github.com/bufbuild/protoc-gen-validate $(VENDOR_PROTO_DIR)/tmp
	cd $(VENDOR_PROTO_DIR)/tmp && git sparse-checkout set --no-cone validate && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/validate
	mv $(VENDOR_PROTO_DIR)/tmp/validate $(VENDOR_PROTO_DIR)/
	rm -rf $(VENDOR_PROTO_DIR)/tmp

# ---------------------------------------------------------------------------
# Dependency management commands
# ---------------------------------------------------------------------------
deps: .deps

.deps: ## Install Go modules and protobuf dependencies (optimized: skips if already installed)
	@if [ ! -d "$(VENDOR_PROTO_DIR)" ] || [ ! -d "$(VENDOR_PROTO_DIR)/google" ]; then \
		echo "📦 Installing protobuf dependencies..."; \
		$(MAKE) .deps_protobuf; \
	else \
		echo "✅ Protobuf dependencies already installed"; \
	fi
	go mod download
	go mod tidy
	@if command -v buf >/dev/null 2>&1 && \
	   command -v golangci-lint >/dev/null 2>&1 && \
	   command -v protolint >/dev/null 2>&1 && \
	   command -v squawk >/dev/null 2>&1; then \
		echo "✅ All required tools found in system PATH"; \
	elif [ ! -d "$(BIN_DIR)" ] || [ ! -f "$(BIN_DIR)/buf" ]; then \
		echo "🔧 Installing tools to $(BIN_DIR)..."; \
		$(MAKE) .deps_tools; \
	else \
		echo "✅ Tools already installed in $(BIN_DIR)"; \
	fi

# ---------------------------------------------------------------------------
# Linting sub-commands
# ---------------------------------------------------------------------------
.lint-go: ## Run golangci-lint (diff-only vs origin/main)
	$(GOLANGCI_LINT) run --new-from-rev=origin/$(MAIN_BRANCH) --config=.golangci.pipeline.yaml ./cmd/... ./internal/app/... ./internal/service/... ./internal/repository/... ./internal/adapter/... ./internal/middleware/... ./internal/tools/...

.lint-go-full: ## Run golangci-lint (full run)
	$(GOLANGCI_LINT) run --config=.golangci.pipeline.yaml ./cmd/... ./internal/app/... ./internal/service/... ./internal/repository/... ./internal/adapter/... ./internal/middleware/... ./internal/tools/...

.lint-migrations: ## Run SQL migration linter with Squawk
	@if [ -f $(SQUAWK_CONFIG) ]; then \
		echo "🔍 Running Squawk with config file: $(SQUAWK_CONFIG)"; \
		$(SQUAWK) --config=$(SQUAWK_CONFIG) $(MIGRATION_PATTERN); \
	else \
		echo "⚠️  Config file not found, using default exclude rules"; \
		$(SQUAWK) --exclude=ban-drop-table $(MIGRATION_PATTERN); \
	fi

.lint-protobuf: ## Run buf and protolint protobuf linters
	$(BUF) lint $(PROTO_DIR)
	$(PROTOLINT) lint $(PROTO_DIR)

###############################################################################
# GitHub Actions Testing (act)
###############################################################################
# Test GitHub workflows locally using act (https://github.com/nektos/act)
# Requires: act to be installed (brew install act or https://github.com/nektos/act#installation)
# ---------------------------------------------------------------------------

act-list: ## List available GitHub Actions workflows and jobs
	@echo "📋 Available workflows and jobs:"
	@act -l

act-lint: ## Test lint workflow locally with act
	@echo "🧪 Testing lint workflow locally..."
	act -j lint -W .github/workflows/lint.yaml

act-test: ## Test test workflow locally with act
	@echo "🧪 Testing test workflow locally..."
	act -j test -W .github/workflows/lint.yaml

act-build: ## Test build workflow locally with act
	@echo "🧪 Testing build workflow locally..."
	act -j build -W .github/workflows/lint.yaml

act-validate: ## Test all validation workflows locally (lint + test + build)
	@echo "🧪 Testing all validation workflows locally..."
	act -W .github/workflows/lint.yaml

act-ci: ## Test full CI pipeline locally
	@echo "🧪 Testing full CI pipeline locally..."
	act -W .github/workflows/ci-pipeline.yaml

act-ci-dry: ## Dry-run CI pipeline (show what would run)
	@echo "🔍 Dry-run of CI pipeline..."
	act -W .github/workflows/ci-pipeline.yaml -n

###############################################################################
# PHONY DECLARATIONS
###############################################################################
.PHONY: help setup generate generate-full format lint lint-full test build clean \
				build-local deploy deploy-local deploy-local-only deploy-databases-local deploy-databases deploy-swagger \
				stop-all stop-local stop-apps stop-databases stop-swagger \
				tag prepare-release deps force-deps \
        .deps .deps_protobuf .deps_tools .inject_openapi_version \
				.generate_rpc_stubs .generate_config .fix_googleapis_imports .lint-go .lint-go-full .lint-migrations \
				.lint-protobuf .clean_protobuf .clean_tools .protobuf_google_core \
				.protobuf_google_api .protobuf_grpc_gateway .protobuf_validate \
				act-list act-lint act-test act-build act-validate act-ci act-ci-dry

.fix_googleapis_imports:
	@echo "🔧 Fixing googleapis import paths..."
	@find internal/pb -type f -name "*.pb.go" -exec sed -i 's|google.golang.org/genproto/googleapis/google/api|google.golang.org/genproto/googleapis/api|g' {} +
	@find internal/pb -type f -name "*.pb.go" -exec sed -i 's|google.golang.org/genproto/googleapis/google/protobuf|google.golang.org/protobuf/types/known|g' {} +
	@echo "✅ Fixed googleapis import paths"
