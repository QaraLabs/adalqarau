CONFIG_PATH := $(CURDIR)/config/config.yaml

run:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/api/main.go

process-pairs:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/cronjobs/process_pairs/main.go

sync-contracts:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/cronjobs/sync_contracts/main.go

sync-contracts-customer-supplier-raw:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/cronjobs/sync_contracts_customer_supplier_raw/main.go

process-contracts-diff:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/cronjobs/process_contracts_diff/main.go

process-problematic-contracts:
	CONFIG_PATH=$(CONFIG_PATH) go run ./cmd/cronjobs/process_problematic_contracts/main.go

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

clean:
	rm -rf internal/api/contract/*.pb.go
	rm -rf internal/api/customer_supplier_pair/*.pb.go
	rm -rf internal/api/problematic_contract/*.pb.go
	rm -rf internal/api/supplier_customer/*.pb.go
	rm -rf internal/api/shared/*.pb.go
	rm -rf api/swagger/*
