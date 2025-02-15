CONFIG_PATH := $(CURDIR)/config/config.yaml
MIGRATION_PATH := ./migrations

run:
	CONFIG_PATH=$(CONFIG_PATH) MIGRATION_PATH=$(MIGRATION_PATH) go run ./cmd/api/main.go

run-cronjobs:
	CONFIG_PATH=$(CONFIG_PATH) MIGRATION_PATH=$(MIGRATION_PATH) go run ./cmd/cronjobs/main.go

PROTO_DIR := ./api
PROTO_FILES := $(shell find $(PROTO_DIR) -path $(PROTO_DIR)/third_party -prune -o -name '*.proto' -print)
PROTO_OUT_DIR := ./internal

generate : clean
	protoc -I. -I$(PROTO_DIR) -I$(PROTO_DIR)/third_party \
		--go_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--go-grpc_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--grpc-gateway_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--openapiv2_out=./api/swagger \
		$(PROTO_FILES)
	go run ./scripts/generate-swagger-initializer.go
	gofmt -s -w .
	go mod tidy

clean:
	rm -rf internal/api/contract_diff/*.pb.go
	rm -rf internal/api/auth/*.pb.go
	rm -rf internal/api/customer_supplier_pair/*.pb.go
	rm -rf internal/api/problematic_contract/*.pb.go
	rm -rf internal/api/supplier_customer/*.pb.go
	rm -rf internal/api/shared/*.pb.go
	rm -rf internal/api/monitoring/*.pb.go
	rm -rf internal/api/unload_excel/*.pb.go
	rm -rf api/swagger/api/*
	rm -f api/swagger/ui/swagger-initializer.js
