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
