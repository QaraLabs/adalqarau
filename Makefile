# Makefile

# Variables
BINARY_API=bin/api
BINARY_CRON=bin/cron

# Default build rule
all: build-api build-cron

# Build the HTTP server
build-api:
	mkdir -p bin
	go build -o $(BINARY_API) ./cmd/api/main.go

# Build the cron job
build-cron:
	mkdir -p bin
	go build -o $(BINARY_CRON) ./cmd/cron/main.go

# Clean up binaries
clean:
	rm -rf bin/

# Run the HTTP server
run-api:
	$(BINARY_API)

# Run the cron job
run-cron:
	$(BINARY_CRON)
