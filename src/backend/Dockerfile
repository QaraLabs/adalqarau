# Build stage
FROM golang:1.27.1@sha256:512690a5660563b57d37ecc31129e7f136e831db2aed24a1dbeb8ad7380dc0fa AS builder

WORKDIR /app/src/backend

ARG BUILD_VERSION=dev
ARG BUILD_COMMIT=unknown
ARG BUILDKIT_INLINE_CACHE=1
ENV CGO_ENABLED=0
ENV GOOS=linux
ENV PATH="/go/bin:${PATH}"

# Version package path for ldflags
ENV VERSION_PKG=github.com/QaraLabs/adalqarau/src/backend/internal/tools/version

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
    go install github.com/grpc-ecosystem/grpc-gateway/v2/protoc-gen-grpc-gateway@v2.29.0 && \
    go install github.com/envoyproxy/protoc-gen-validate@v1.3.3 && \
    go install github.com/planetscale/vtprotobuf/cmd/protoc-gen-go-vtproto@v0.6.0 && \
    go install connectrpc.com/connect/cmd/protoc-gen-connect-go@v1.20.0 && \
    go install github.com/gojuno/minimock/v3/cmd/minimock@v3.4.7 && \
    go install github.com/sqlc-dev/sqlc/cmd/sqlc@v1.31.1

RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    buf generate && \
    find internal/pb -name "*.pb.go" -exec sed -i \
        -e 's|github.com/QaraLabs/adalqarau/src/backend/internal/pb/google/api|google.golang.org/genproto/googleapis/api|g' \
        -e 's|google.golang.org/genproto/googleapis/google/api|google.golang.org/genproto/googleapis/api|g' \
        -e 's|google.golang.org/genproto/googleapis/google/protobuf|google.golang.org/protobuf/types/known|g' \
        {} + && \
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
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o adalqarau-runtime ./cmd/runtime

# Runtime stage
FROM alpine:3.24@sha256:28bd5fe8b56d1bd048e5babf5b10710ebe0bae67db86916198a6eec434943f8b

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy only the built binaries from builder stage
COPY --from=builder /app/src/backend/adalqarau-migrator .
COPY --from=builder /app/src/backend/adalqarau-runtime .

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
