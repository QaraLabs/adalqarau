# Build stage
FROM golang:1.27.1@sha256:e0174e51e81218523251d85d248a90d24c3d5e81543b4f07a5d66229397db190 AS builder

WORKDIR /app/src/backend

ARG BUILD_VERSION=dev
ARG BUILD_COMMIT=unknown
ARG BUILDKIT_INLINE_CACHE=1
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV PATH="/go/bin:${PATH}"

# Version package path for ldflags
ENV VERSION_PKG=github.com/QaraLabs/adalqarau/src/backend/internal/bootstrap/version

# Copy dependency files first for better caching
COPY src/backend/go.mod src/backend/go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy source code
WORKDIR /app
COPY . .
WORKDIR /app/src/backend

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go install github.com/bufbuild/buf/cmd/buf@v1.72.0 && \
    go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12 && \
    go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.21.0 && \
    go install github.com/gojuno/minimock/v3/cmd/minimock@v3.4.7 && \
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    buf generate && \
    sqlc generate && \
    go run scripts/generate_rpc_stubs/main.go && \
    go run scripts/generate_config/main.go && \
    grep -rl '//go:generate minimock.*-o ./mocks' internal/service --include="*.go" 2>/dev/null | \
        xargs -I{} dirname {} | sort -u | xargs -I{} mkdir -p {}/mocks || true && \
    go generate ./...

# Build binaries with optimizations and caching
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ') && \
    LDFLAGS="-w -s -X '${VERSION_PKG}.Version=${BUILD_VERSION}' -X '${VERSION_PKG}.Commit=${BUILD_COMMIT}' -X '${VERSION_PKG}.BuildTime=${BUILD_TIME}'" && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o adalqarau-migrator ./cmd/migrator && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o adalqarau-runtime ./cmd/runtime && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o adalqarau-analytics ./cmd/analytics

# Runtime stage
FROM alpine:3.24@sha256:294b683cb724975bec92580e1e685676bd4b50bda910ddb8c51d4cabeaec77e6

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy only the built binaries from builder stage
COPY --from=builder /app/src/backend/adalqarau-migrator .
COPY --from=builder /app/src/backend/adalqarau-runtime .
COPY --from=builder /app/src/backend/adalqarau-analytics .

# Copy configuration files
COPY --from=builder /app/src/backend/config ./config
COPY --from=builder /app/src/backend/migrations ./migrations

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Change ownership of app directory
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Default command (can be overridden by docker-compose)
CMD ["./adalqarau-runtime"]
