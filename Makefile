CONFIG_PATH := $(CURDIR)/config/config.yaml
MIGRATION_PATH := ./migrations

PROTO_DIR := ./api
PROTO_FILES := $(shell find $(PROTO_DIR) -path $(PROTO_DIR)/third_party -prune -o -name '*.proto' -print)
PROTO_OUT_DIR := ./internal

run:
	CONFIG_PATH=$(CONFIG_PATH) MIGRATION_PATH=$(MIGRATION_PATH) go run ./cmd/api/main.go

run-cronjobs:
	CONFIG_PATH=$(CONFIG_PATH) MIGRATION_PATH=$(MIGRATION_PATH) go run ./cmd/cronjobs/main.go

generate: clean
	protoc -I. -I$(PROTO_DIR) -I$(PROTO_DIR)/third_party \
		--go_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--go-grpc_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--grpc-gateway_out=paths=source_relative:$(PROTO_OUT_DIR) \
		--openapi_out=./api/swagger \
		--openapi_opt=enum_type=string \
		$(PROTO_FILES)
	gofmt -s -w .
	goimports -w .
	golines -w .
	go mod tidy
	golangci-lint run

clean:
	rm -rf internal/api/*

deploy:
	docker compose down && sleep 2 && \
	git pull && sleep 2 && \
	docker volume rm daca-api_app_data || true &&  \
	rm -rf ~/.local/share/docker/volumes/daca-api_app_data && sleep 2 && \
	docker compose up -d minio db && sleep 5 && \
	docker compose up -d && sleep 2
