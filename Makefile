###############################################################################
# DACA-API – unified Makefile (Good Makefiles + deploy helpers)
###############################################################################
SHELL                := /usr/bin/env bash
.DEFAULT_GOAL        := help

# ---------------------------------------------------------------------------
# Project-wide variables
# ---------------------------------------------------------------------------
MAIN_BRANCH          ?= main
PROJECT_MODULE       ?= github.com/DACA-Project/daca-api

BIN_DIR              := $(CURDIR)/bin
PROTO_DIR            := api
VENDOR_PROTO_DIR     := $(CURDIR)/vendor.protogen
MIGRATIONS_DIR       := $(CURDIR)/migrations
CONFIG_FILE          := $(CURDIR)/config/config.yaml
SQUAWK_CONFIG        := $(CURDIR)/.squawk.toml
SQUAWK_CONFIG_STRICT := $(CURDIR)/.squawk.strict.toml

MIGRATION_PATTERN    := ./migrations/*.sql
COVERAGE_DIR         := $(CURDIR)/coverage
COVERAGE_FILE        := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML        := $(COVERAGE_DIR)/coverage.html

BUF_VERSION          ?= v1.4.0
GOLANGCI_LINT_VERSION?= v2.1.6
SQUAWK_VERSION       ?= v2.11.0        # update when new release appears

# ---------------------------------------------------------------------------
# Helper – coloured help output (default target)
# ---------------------------------------------------------------------------
help: ## Show all available tasks (default target)
	@echo -e "\n\033[1mAvailable tasks\033[0m"; \
	grep -E '^[a-zA-Z0-9_.-]+:.*##' $(MAKEFILE_LIST) \
		| grep -vE '^\.' \
		| awk 'BEGIN {FS=":.*##"} {printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2}' ; \
	echo ""

###############################################################################
# PUBLIC TASKS (visible in help)
###############################################################################

setup: deps ## Install all dependencies (Go, Protobuf, tools)

deps: ## Go modules + proto & toolchain deps
	go mod tidy
	go mod download
	$(MAKE) .deps_protobuf
	$(MAKE) .deps_tools

prepare-release:
	$(MAKE) generate
	$(MAKE) format
	$(MAKE) lint
	$(MAKE) test

generate: ## Generate protobuf, stubs, mocks, OpenAPI & run go:generate
	$(MAKE) .inject_openapi_version
	./bin/buf generate $(PROTO_DIR)
	go run scripts/generate_rpc_stubs/generate_rpc_stubs.go $(PROTO_DIR)
	go generate ./...

generate-full: deps generate ## deps + generate combo

format: ## Run all code formatters
	gofmt -s -w .
	goimports -w .
	golines -w .
	go mod tidy

lint: lint-go lint-migrations lint-protobuf ## Run all linters

lint-strict: lint-go lint-migrations-strict lint-protobuf ## Run all linters with strict SQL rules

lint-go: ## golangci-lint (diff-only vs origin/main)
	./bin/golangci-lint run --new-from-rev=origin/$(MAIN_BRANCH) --config=.golangci.pipeline.yaml ./...

lint-migrations: ## SQL migration linter with default config
	@if [ -f $(SQUAWK_CONFIG) ]; then \
		echo "🔍 Running Squawk with config file: $(SQUAWK_CONFIG)"; \
		$(BIN_DIR)/squawk --config=$(SQUAWK_CONFIG) $(MIGRATION_PATTERN); \
	else \
		echo "⚠️  Config file not found, using default exclude rules"; \
		$(BIN_DIR)/squawk --exclude=ban-drop-table $(MIGRATION_PATTERN); \
	fi

lint-migrations-strict: ## SQL migration linter with strict production rules
	@if [ -f $(SQUAWK_CONFIG_STRICT) ]; then \
		echo "🔍 Running Squawk with strict config: $(SQUAWK_CONFIG_STRICT)"; \
		$(BIN_DIR)/squawk --config=$(SQUAWK_CONFIG_STRICT) $(MIGRATION_PATTERN); \
	else \
		echo "⚠️  Strict config not found, falling back to default"; \
		$(MAKE) lint-migrations; \
	fi

lint-migrations-test: ## SQL migration linter with test configuration
	@echo "🔍 Running Squawk with test config for specific files"
	@echo "Usage examples:"
	@echo "  make lint-migrations-test CONFIG=test-squawk2.toml"
	@echo "  make lint-migrations-test CONFIG=test-squawk3.toml FILES=./migrations/specific_file.sql"
	@CONFIG_FILE=$(or $(CONFIG),test-squawk2.toml); \
	PATTERN=$(or $(FILES),$(MIGRATION_PATTERN)); \
	if [ -f $$CONFIG_FILE ]; then \
		echo "🔍 Using config: $$CONFIG_FILE for pattern: $$PATTERN"; \
		$(BIN_DIR)/squawk --config=$$CONFIG_FILE $$PATTERN; \
	else \
		echo "❌ Config file $$CONFIG_FILE not found"; \
		exit 1; \
	fi

lint-protobuf: ## buf protobuf linter
	./bin/buf lint $(PROTO_DIR)

test: ## Run Go tests with race & coverage for internal (excluding repository, adapter, app, middleware, pb, mocks), output HTML and open it
	mkdir -p $(COVERAGE_DIR)
	go test -coverpkg='$(PROJECT_MODULE)/internal/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' \
		$$(go list ./internal/models/... ./internal/service/... ./internal/tools/... | grep -v mocks)
	go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)
	open $(COVERAGE_HTML)

build: ## Build daca-api & daca-cronjobs binaries
	go build -v -o $(BIN_DIR)/daca-api ./cmd/api
	go build -v -o $(BIN_DIR)/daca-cronjobs ./cmd/cronjobs
	go build -v -o $(BIN_DIR)/telegram-bot ./cmd/cronjobs/telegram_bot

clean: ## Remove built artefacts, vendor protos & coverage files
	rm -rf $(BIN_DIR) $(VENDOR_PROTO_DIR) $(COVERAGE_FILE) $(COVERAGE_HTML)

# ---------------------------------------------------------------------------
# Existing deployment helpers (kept intact)
# ---------------------------------------------------------------------------
deploy: ## Re-deploy app containers (compose.apps)
	docker pull ghcr.io/daca-project/daca-api:main && \
	docker compose -f docker-compose.apps.yaml down && sleep 2 && \
	docker volume rm -f daca-api_app_data || true && \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.apps.yaml up -d && sleep 2

deploy-databases: ## Re-deploy DB containers (compose.databases)
	docker pull ghcr.io/daca-project/daca-api:main && \
	docker compose -f docker-compose.databases.yaml down && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.databases.yaml up -d && sleep 5

deploy-swagger: ## Deploy Swagger UI container (compose.swagger)
	docker compose -f docker-compose.swagger.yaml down && sleep 2 && \
	git pull && sleep 2 && \
	docker compose -f docker-compose.swagger.yaml up -d && sleep 2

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

###############################################################################
# PHONY declarations
###############################################################################
.PHONY: help setup deps generate generate-full format lint lint-go lint-migrations \
        lint-protobuf test build clean deploy deploy-databases deploy-swagger tag \
        .inject_openapi_version \
        .deps_protobuf .deps_tools .clean_tools .clean_protobuf \
        .protobuf_google_core .protobuf_google_api .protobuf_grpc_gateway .protobuf_validate
