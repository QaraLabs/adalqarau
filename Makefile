# DACA-API Makefile
# Professional build system for Go gRPC services with Protocol Buffers

SHELL := /usr/bin/env bash -o pipefail
.DEFAULT_GOAL := help

# ==============================================================================
# Configuration
# ==============================================================================

PROJECT_MODULE := github.com/DACA-Project/daca-api
MAIN_BRANCH    := main

# Directories
BIN_DIR        := $(CURDIR)/bin
PROTO_DIR      := api
VENDOR_PROTO   := $(CURDIR)/vendor.protogen
COVERAGE_DIR   := $(CURDIR)/coverage

# Tool versions (for local installation fallback)
BUF_VERSION           := v1.50.0
GOLANGCI_LINT_VERSION := v1.64.8
PROTOLINT_VERSION     := v0.55.6
SQUAWK_VERSION        := v2.34.0

# Test configuration
TEST_EXCLUDE := vendor.protogen|scripts|config|cmd|internal/pb|internal/app|internal/adapter|internal/middleware|internal/repository|mocks

# Version information (extracted from git)
GIT_VERSION := $(shell git describe --tags --always 2>/dev/null || echo "dev")
GIT_COMMIT  := $(shell git rev-parse --short HEAD 2>/dev/null || echo "unknown")
BUILD_TIME  := $(shell date -u '+%Y-%m-%dT%H:%M:%SZ')

# ldflags for version injection
VERSION_PKG := $(PROJECT_MODULE)/internal/tools/version
LDFLAGS     := -X '$(VERSION_PKG).Version=$(GIT_VERSION)' \
               -X '$(VERSION_PKG).Commit=$(GIT_COMMIT)' \
               -X '$(VERSION_PKG).BuildTime=$(BUILD_TIME)'

# ==============================================================================
# Tool Detection (system PATH preferred, fallback to ./bin)
# ==============================================================================

find-tool = $(shell command -v $(1) 2>/dev/null || echo $(BIN_DIR)/$(1))

BUF              := $(call find-tool,buf)
GOLANGCI_LINT    := $(call find-tool,golangci-lint)
PROTOLINT        := $(call find-tool,protolint)
SQUAWK           := $(call find-tool,squawk)
PROTOC_GO        := $(call find-tool,protoc-gen-go)
PROTOC_GO_GRPC   := $(call find-tool,protoc-gen-go-grpc)
PROTOC_GATEWAY   := $(call find-tool,protoc-gen-grpc-gateway)
PROTOC_VALIDATE  := $(call find-tool,protoc-gen-validate)
PROTOC_OPENAPI   := $(call find-tool,protoc-gen-openapi)
PROTOC_VTPROTO   := $(call find-tool,protoc-gen-go-vtproto)
PROTOC_CONNECT   := $(call find-tool,protoc-gen-connect-go)

# ==============================================================================
# Help
# ==============================================================================

.PHONY: help
help: ## Show available commands
	@echo "DACA-API Build System"
	@echo ""
	@echo "Usage: make [target]"
	@echo ""
	@awk 'BEGIN {FS = ":.*##"} /^[a-zA-Z_-]+:.*##/ {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}' $(MAKEFILE_LIST)

# ==============================================================================
# Development
# ==============================================================================

.PHONY: setup
setup: deps ## Initial project setup

.PHONY: deps
deps: _vendor-proto _go-deps _check-tools ## Install all dependencies
	@echo "✓ All dependencies ready"

.PHONY: generate
generate: _buf-gen _fix-imports _gen-stubs _gen-config _go-generate ## Generate all code
	@echo "✓ Code generation complete"

.PHONY: build
build: ## Build application binaries
	@mkdir -p $(BIN_DIR)
	go build -v -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/daca-api ./cmd/api
	go build -v -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/daca-cronjobs ./cmd/cronjobs
	go build -v -ldflags "$(LDFLAGS)" -o $(BIN_DIR)/telegram-bot ./cmd/cronjobs/telegram_bot
	@echo "✓ Build complete (version: $(GIT_VERSION), commit: $(GIT_COMMIT))"

.PHONY: test
test: ## Run tests with coverage
	@mkdir -p $(COVERAGE_DIR)
	@PKGS=$$(go list ./... | grep -vE '($(TEST_EXCLUDE))' | grep -v '^$(PROJECT_MODULE)$$'); \
	if [ -n "$$PKGS" ]; then \
		go test -count=1 -coverprofile=$(COVERAGE_DIR)/coverage.out -covermode=atomic $$PKGS && \
		go tool cover -func=$(COVERAGE_DIR)/coverage.out | tail -1 && \
		go tool cover -html=$(COVERAGE_DIR)/coverage.out -o $(COVERAGE_DIR)/coverage.html; \
	else \
		echo "No packages to test"; \
	fi

.PHONY: test-race
test-race: ## Run tests with race detector
	@PKGS=$$(go list ./... | grep -vE '($(TEST_EXCLUDE))' | grep -v '^$(PROJECT_MODULE)$$'); \
	if [ -n "$$PKGS" ]; then go test -race -count=1 $$PKGS; fi

.PHONY: lint
lint: ## Run linters on all files
	$(GOLANGCI_LINT) run --config=.golangci.pipeline.yaml ./...
	$(SQUAWK) $(if $(wildcard .squawk.toml),--config=.squawk.toml,--exclude=ban-drop-table) ./migrations/*.sql
	$(BUF) lint $(PROTO_DIR)
	$(PROTOLINT) lint $(PROTO_DIR)

.PHONY: format
format: ## Format code
	gofmt -s -w .
	goimports -w .
	golines -w .
	go mod tidy

.PHONY: clean
clean: ## Remove build artifacts
	rm -rf $(BIN_DIR) $(VENDOR_PROTO) $(COVERAGE_DIR)

# ==============================================================================
# Docker
# ==============================================================================

.PHONY: up
up: ## Start Docker services
	docker compose up -d

.PHONY: down
down: ## Stop Docker services
	docker compose down

.PHONY: logs
logs: ## Show Docker logs
	docker compose logs -f

.PHONY: ps
ps: ## Show Docker status
	docker compose ps

# ==============================================================================
# Release
# ==============================================================================

.PHONY: release
release: generate format lint test ## Prepare for release
	@echo "✓ Release preparation complete"

.PHONY: tag
tag: ## Create and push git tag
	@echo "Current branch: $$(git branch --show-current)"
	@read -p "Tag name: " TAG && \
	read -p "Release notes (optional): " NOTES && \
	git tag -a "$$TAG" -m "Release $$TAG" && \
	git push origin "$$TAG" && \
	gh release create "$$TAG" --title "Release $$TAG" $${NOTES:+--notes "$$NOTES"} $${NOTES:-"--generate-notes"}

# ==============================================================================
# Internal Targets
# ==============================================================================

.PHONY: _go-deps
_go-deps:
	@go mod download
	@go mod tidy

.PHONY: _vendor-proto
_vendor-proto:
	@if [ ! -d "$(VENDOR_PROTO)/google/protobuf" ]; then \
		echo "Fetching protobuf dependencies..."; \
		$(MAKE) _fetch-proto-google _fetch-proto-googleapis _fetch-proto-gateway _fetch-proto-validate; \
	fi

.PHONY: _check-tools
_check-tools:
	@MISSING=""; \
	for tool in protoc-gen-go protoc-gen-grpc-gateway protoc-gen-validate protoc-gen-openapi protoc-gen-go-vtproto protoc-gen-connect-go; do \
		command -v $$tool >/dev/null 2>&1 || [ -x "$(BIN_DIR)/$$tool" ] || MISSING="$$MISSING $$tool"; \
	done; \
	if [ -n "$$MISSING" ]; then \
		echo "Installing missing protoc plugins:$$MISSING"; \
		$(MAKE) _install-protoc-plugins; \
	fi
	@MISSING=""; \
	for tool in buf golangci-lint protolint squawk; do \
		command -v $$tool >/dev/null 2>&1 || [ -x "$(BIN_DIR)/$$tool" ] || MISSING="$$MISSING $$tool"; \
	done; \
	if [ -n "$$MISSING" ]; then \
		echo "Installing missing tools:$$MISSING"; \
		$(MAKE) _install-tools; \
	fi

.PHONY: _buf-gen
_buf-gen:
	@VERSION=$$(git describe --tags --always 2>/dev/null || echo "dev"); \
	printf '%s\n' \
		"version: v1" \
		"managed:" \
		"  enabled: true" \
		"  go_package_prefix:" \
		"    default: $(PROJECT_MODULE)/internal/pb" \
		"    override:" \
		"      buf.build/vendor/protogen: google.golang.org/genproto/googleapis" \
		"plugins:" \
		"  - name: go" \
		"    out: internal/pb" \
		"    opt: paths=source_relative" \
		"    path: $(PROTOC_GO)" \
		"    strategy: directory" \
		"  - name: grpc-gateway" \
		"    out: internal/pb" \
		"    opt: [logtostderr=true, paths=source_relative]" \
		"    path: $(PROTOC_GATEWAY)" \
		"    strategy: directory" \
		"  - name: gen-validate" \
		"    out: internal/pb" \
		"    opt: [lang=go, paths=source_relative]" \
		"    path: $(PROTOC_VALIDATE)" \
		"    strategy: directory" \
		"  - name: openapi" \
		"    out: api/swagger" \
		"    path: $(PROTOC_OPENAPI)" \
		"    strategy: all" \
		"    opt:" \
		"      - version=$$VERSION" \
		"      - title=DACA API" \
		"      - description=Digital Anti-Corruption Analysis API" \
		"      - naming=json" \
		"      - enum_type=string" \
		"      - fq_schema_naming=true" \
		"      - default_response=false" \
		"      - depth=2" \
		"  - name: go-vtproto" \
		"    out: internal/pb" \
		"    opt: [features=marshal+unmarshal+size+grpc, paths=source_relative]" \
		"    path: $(PROTOC_VTPROTO)" \
		"    strategy: directory" \
		"  - name: connect-go" \
		"    out: internal/pb" \
		"    opt: paths=source_relative" \
		"    path: $(PROTOC_CONNECT)" \
		"    strategy: directory" \
		> buf.gen.yaml
	$(BUF) generate $(PROTO_DIR)

.PHONY: _fix-imports
_fix-imports:
	@find internal/pb -name "*.pb.go" -exec sed -i \
		-e 's|github.com/DACA-Project/daca-api/internal/pb/google/api|google.golang.org/genproto/googleapis/api|g' \
		-e 's|google.golang.org/genproto/googleapis/google/api|google.golang.org/genproto/googleapis/api|g' \
		-e 's|google.golang.org/genproto/googleapis/google/protobuf|google.golang.org/protobuf/types/known|g' \
		{} +

.PHONY: _gen-stubs
_gen-stubs:
	@go run scripts/generate_rpc_stubs/main.go

.PHONY: _gen-config
_gen-config:
	@go run scripts/generate_config/main.go

.PHONY: _go-generate
_go-generate:
	@grep -rl '//go:generate minimock.*-o ./mocks' internal/service --include="*.go" 2>/dev/null | \
		xargs -I{} dirname {} | sort -u | xargs -I{} mkdir -p {}/mocks
	@PATH="$(BIN_DIR):$$PATH" go generate ./...

# Proto fetching
.PHONY: _fetch-proto-google
_fetch-proto-google:
	@mkdir -p $(VENDOR_PROTO)
	@git clone -q --depth=1 --filter=tree:0 -b main https://github.com/protocolbuffers/protobuf $(VENDOR_PROTO)/_tmp 2>/dev/null
	@cd $(VENDOR_PROTO)/_tmp && git sparse-checkout set --no-cone src/google/protobuf && git checkout -q
	@mkdir -p $(VENDOR_PROTO)/google && mv $(VENDOR_PROTO)/_tmp/src/google/protobuf $(VENDOR_PROTO)/google/
	@rm -rf $(VENDOR_PROTO)/_tmp

.PHONY: _fetch-proto-googleapis
_fetch-proto-googleapis:
	@git clone -q --depth=1 --filter=tree:0 -b master https://github.com/googleapis/googleapis $(VENDOR_PROTO)/_tmp 2>/dev/null
	@cd $(VENDOR_PROTO)/_tmp && git sparse-checkout set --no-cone google/api && git checkout -q
	@mv $(VENDOR_PROTO)/_tmp/google/api $(VENDOR_PROTO)/google/
	@rm -rf $(VENDOR_PROTO)/_tmp

.PHONY: _fetch-proto-gateway
_fetch-proto-gateway:
	@git clone -q --depth=1 --filter=tree:0 -b main https://github.com/grpc-ecosystem/grpc-gateway $(VENDOR_PROTO)/_tmp 2>/dev/null
	@cd $(VENDOR_PROTO)/_tmp && git sparse-checkout set --no-cone protoc-gen-openapiv2/options && git checkout -q
	@mkdir -p $(VENDOR_PROTO)/protoc-gen-openapiv2 && mv $(VENDOR_PROTO)/_tmp/protoc-gen-openapiv2/options $(VENDOR_PROTO)/protoc-gen-openapiv2/
	@rm -rf $(VENDOR_PROTO)/_tmp

.PHONY: _fetch-proto-validate
_fetch-proto-validate:
	@git clone -q --depth=1 --filter=tree:0 -b main https://github.com/bufbuild/protoc-gen-validate $(VENDOR_PROTO)/_tmp 2>/dev/null
	@cd $(VENDOR_PROTO)/_tmp && git sparse-checkout set --no-cone validate && git checkout -q
	@mv $(VENDOR_PROTO)/_tmp/validate $(VENDOR_PROTO)/
	@rm -rf $(VENDOR_PROTO)/_tmp

# Tool installation (fallback when not in system PATH)
.PHONY: _install-protoc-plugins
_install-protoc-plugins:
	@mkdir -p $(BIN_DIR)
	GOBIN=$(BIN_DIR) go install google.golang.org/protobuf/cmd/protoc-gen-go@latest
	GOBIN=$(BIN_DIR) go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@latest
	GOBIN=$(BIN_DIR) go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-openapiv2@latest
	GOBIN=$(BIN_DIR) go install github.com/envoyproxy/protoc-gen-validate@latest
	GOBIN=$(BIN_DIR) go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@latest
	GOBIN=$(BIN_DIR) go install github.com/google/gnostic/cmd/protoc-gen-openapi@latest
	GOBIN=$(BIN_DIR) go install connectrpc.com/connect/cmd/protoc-gen-connect-go@latest

.PHONY: _install-tools
_install-tools:
	@mkdir -p $(BIN_DIR)
	GOBIN=$(BIN_DIR) go install github.com/bufbuild/buf/cmd/buf@$(BUF_VERSION)
	GOBIN=$(BIN_DIR) go install github.com/yoheimuta/protolint/cmd/protolint@$(PROTOLINT_VERSION)
	curl -sSfL https://raw.githubusercontent.com/golangci/golangci-lint/HEAD/install.sh | sh -s -- -b $(BIN_DIR) $(GOLANGCI_LINT_VERSION)
	@OS=$$(uname -s | tr '[:upper:]' '[:lower:]'); \
	ARCH=$$(uname -m); \
	case "$$OS-$$ARCH" in \
		darwin-arm64|darwin-aarch64) FILE=squawk-darwin-arm64 ;; \
		darwin-*) FILE=squawk-darwin-x64 ;; \
		linux-*) FILE=squawk-linux-x64 ;; \
		*) echo "Unsupported: $$OS-$$ARCH" >&2; exit 1 ;; \
	esac; \
	curl -sSLf "https://github.com/sbdchd/squawk/releases/download/$(SQUAWK_VERSION)/$$FILE" -o $(BIN_DIR)/squawk && \
	chmod +x $(BIN_DIR)/squawk

.PHONY: force-deps
force-deps: ## Force reinstall all dependencies
	rm -rf $(VENDOR_PROTO) $(BIN_DIR)
	$(MAKE) deps
