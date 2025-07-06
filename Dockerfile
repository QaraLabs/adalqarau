# Build stage
FROM golang:1.24.4 AS builder

WORKDIR /app

ARG BUILD_HASH
ENV BUILD_HASH=$BUILD_HASH

# Copy dependency files first for better caching
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binaries
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o daca-api ./cmd/api
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o daca-jobs ./cmd/cronjobs
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o daca-telegram-bot ./cmd/cronjobs/telegram_bot

# Runtime stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy only the built binaries from builder stage
COPY --from=builder /app/daca-api .
COPY --from=builder /app/daca-jobs .
COPY --from=builder /app/daca-telegram-bot .

# Copy configuration files
COPY --from=builder /app/config ./config
COPY --from=builder /app/migrations ./migrations
COPY --from=builder /app/api/swagger ./api/swagger

# Create non-root user
RUN addgroup -g 1001 -S appgroup && \
    adduser -u 1001 -S appuser -G appgroup

# Change ownership of app directory
RUN chown -R appuser:appgroup /app

# Switch to non-root user
USER appuser

# Default command (can be overridden by docker-compose)
CMD ["./daca-api"]
