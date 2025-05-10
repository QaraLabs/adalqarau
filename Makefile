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
		--openapi_out=./api/swagger \
		--openapi_opt=enum_type=string \
		$(PROTO_FILES)
	gofmt -s -w .
	go mod tidy

clean:
	rm -rf internal/api/*

deploy:
	docker compose down
	docker pull ghcr.io/daca-project/daca-api:main
	git pull
	docker volume rm daca-api_app_data || true
	docker compose up -d minio db
	docker compose up
