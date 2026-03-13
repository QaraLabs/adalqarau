# Build stage
FROM golang:1.25.5 AS builder

WORKDIR /app

ARG BUILD_VERSION=dev
ARG BUILD_COMMIT=unknown
ARG BUILDKIT_INLINE_CACHE=1
ENV CGO_ENABLED=0
ENV GOOS=linux

# Version package path for ldflags
ENV VERSION_PKG=github.com/DACA-Project/daca/src/backend/internal/tools/version

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    go mod download

# Copy source code
COPY . .

# Build binaries with optimizations and caching
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    BUILD_TIME=$(date -u '+%Y-%m-%dT%H:%M:%SZ') && \
    LDFLAGS="-w -s -X '${VERSION_PKG}.Version=${BUILD_VERSION}' -X '${VERSION_PKG}.Commit=${BUILD_COMMIT}' -X '${VERSION_PKG}.BuildTime=${BUILD_TIME}'" && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o daca-api ./cmd/api && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o daca-jobs ./cmd/cronjobs && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o daca-telegram-bot ./cmd/telegram_bot && \
    go build -ldflags="${LDFLAGS}" -a -installsuffix cgo -o daca-sync-contracts ./cmd/sync_contracts

# Runtime stage
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy only the built binaries from builder stage
COPY --from=builder /app/daca-api .
COPY --from=builder /app/daca-jobs .
COPY --from=builder /app/daca-telegram-bot .
COPY --from=builder /app/daca-sync-contracts .

# Copy configuration files
COPY --from=builder /app/config ./config
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/src/backend/api/swagger ./api/swagger

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Change ownership of app directory
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Default command (can be overridden by docker-compose)
CMD ["./daca-api"]
