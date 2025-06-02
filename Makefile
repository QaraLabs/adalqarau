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

MIGRATION_PATTERN    := ./migrations/*.sql
COVERAGE_DIR         := $(CURDIR)/coverage
COVERAGE_FILE        := $(COVERAGE_DIR)/coverage.out
COVERAGE_HTML        := $(COVERAGE_DIR)/coverage.html

BUF_VERSION          ?= v1.4.0
GOLANGCI_LINT_VERSION?= v2.1.6

# ---------------------------------------------------------------------------
# Helper – coloured help output (default target)
# ---------------------------------------------------------------------------
help: ## Show all available tasks (default target)
	@echo -e "\n\033[1mAvailable tasks\033[0m"; \
	grep -E '^[a-zA-Z0-9_-]+:.*##' $(MAKEFILE_LIST) \
		| grep -vE '^_' \
		| awk 'BEGIN {FS=":.*##"} {printf "  \033[36m%-30s\033[0m %s\n", $$1, $$2}' ; \
	echo ""

###############################################################################
# PUBLIC TASKS (visible in help)
###############################################################################

setup: deps ## Install all dependencies (Go, Protobuf, tools)

deps: ## Go modules + proto & toolchain deps
	go mod tidy
	go mod download
	$(MAKE) _deps_protobuf
	$(MAKE) _deps_tools

generate: ## Generate protobuf, stubs, mocks, OpenAPI & run go:generate
	./bin/buf generate $(PROTO_DIR)
	go run scripts/generate_rpc_stubs/generate_rpc_stubs.go $(PROTO_DIR)
	$(MAKE) _generate_openapi
	go generate ./...
	$(MAKE) format

generate-full: deps generate ## deps + generate combo

format: ## Run all code formatters
	gofmt -s -w .
	goimports -w .
	golines -w .
	go mod tidy

lint: lint-go lint-migrations lint-protobuf ## Run all linters

lint-go: ## golangci-lint (diff-only vs origin/main)
	./bin/golangci-lint run --new-from-rev=origin/$(MAIN_BRANCH) --config=.golangci.pipeline.yaml ./...

lint-migrations: ## SQL migration linter
	$(CURDIR)/.venv/bin/squawk --exclude=ban-drop-table $(MIGRATION_PATTERN)

lint-protobuf: ## buf protobuf linter
	./bin/buf lint $(PROTO_DIR)

test: ## Run Go tests with race & coverage, output both summary and HTML
	mkdir -p $(COVERAGE_DIR)
	go test -coverpkg='$(PROJECT_MODULE)/...' --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'
	go tool cover -html=$(COVERAGE_FILE) -o $(COVERAGE_HTML)

build: ## Build daca-api & daca-cronjobs binaries
	go build -v -o $(BIN_DIR)/daca-api ./cmd/api
	go build -v -o $(BIN_DIR)/daca-cronjobs ./cmd/cronjobs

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
# INTERNAL TASKS (hidden from `make help` – all names start with “_”)
###############################################################################
_deps_protobuf:
	$(MAKE) _clean_protobuf
	$(MAKE) _protobuf_google_core
	$(MAKE) _protobuf_google_api
	$(MAKE) _protobuf_grpc_gateway
	$(MAKE) _protobuf_validate

_deps_tools:
	$(MAKE) _clean_tools
	GOBIN=$(BIN_DIR) go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	GOBIN=$(BIN_DIR) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(BIN_DIR) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	GOBIN=$(BIN_DIR) go install github.com/envoyproxy/protoc-gen-validate@latest
	GOBIN=$(BIN_DIR) go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@latest
	GOBIN=$(BIN_DIR) go install github.com/rakyll/statik@latest
	GOBIN=$(BIN_DIR) go install github.com/pressly/goose/v3/cmd/goose@latest
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(BIN_DIR) $(GOLANGCI_LINT_VERSION)

_generate_openapi:
	mkdir -p api/swagger
	go run scripts/consolidate_openapi/consolidate_openapi.go

_clean_tools:
	rm -rf $(BIN_DIR)

_clean_protobuf:
	rm -rf $(VENDOR_PROTO_DIR)

# --- Protobuf vendoring ------------------------------------------------------
_protobuf_google_core:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 https://github.com/protocolbuffers/protobuf $(VENDOR_PROTO_DIR)/protobuf
	cd $(VENDOR_PROTO_DIR)/protobuf && git sparse-checkout set --no-cone src/google/protobuf && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/google
	mv $(VENDOR_PROTO_DIR)/protobuf/src/google/protobuf $(VENDOR_PROTO_DIR)/google
	rm -rf $(VENDOR_PROTO_DIR)/protobuf

_protobuf_google_api:
	git clone -b master --single-branch -n --depth=1 --filter=tree:0 https://github.com/googleapis/googleapis $(VENDOR_PROTO_DIR)/googleapis
	cd $(VENDOR_PROTO_DIR)/googleapis && git sparse-checkout set --no-cone google/api && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/google
	mv $(VENDOR_PROTO_DIR)/googleapis/google/api $(VENDOR_PROTO_DIR)/google
	rm -rf $(VENDOR_PROTO_DIR)/googleapis

_protobuf_grpc_gateway:
	git clone -b main --single-branch -n --depth=1 --filter=tree:0 https://github.com/grpc-ecosystem/grpc-gateway $(VENDOR_PROTO_DIR)/grpc-ecosystem
	cd $(VENDOR_PROTO_DIR)/grpc-ecosystem && git sparse-checkout set --no-cone protoc-gen-openapiv2/options && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/protoc-gen-openapiv2
	mv $(VENDOR_PROTO_DIR)/grpc-ecosystem/protoc-gen-openapiv2/options $(VENDOR_PROTO_DIR)/protoc-gen-openapiv2
	rm -rf $(VENDOR_PROTO_DIR)/grpc-ecosystem

_protobuf_validate:
	git clone -b main --single-branch --depth=2 --filter=tree:0 https://github.com/bufbuild/protoc-gen-validate $(VENDOR_PROTO_DIR)/tmp
	cd $(VENDOR_PROTO_DIR)/tmp && git sparse-checkout set --no-cone validate && git checkout
	mkdir -p $(VENDOR_PROTO_DIR)/validate
	mv $(VENDOR_PROTO_DIR)/tmp/validate $(VENDOR_PROTO_DIR)/
	rm -rf $(VENDOR_PROTO_DIR)/tmp

###############################################################################
# PHONY declarations
###############################################################################
.PHONY: help setup deps generate generate-full format lint lint-go lint-migrations \
        lint-protobuf test build clean deploy deploy-databases tag \
        _deps_protobuf _deps_tools _generate_openapi _clean_tools _clean_protobuf \
        _protobuf_google_core _protobuf_google_api _protobuf_grpc_gateway _protobuf_validate
