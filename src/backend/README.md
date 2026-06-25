# AdalQarau Backend

Go backend for [adalqarau.kz](https://adalqarau.kz) — procurement analytics and corruption risk detection.

## Services

| Binary | Description |
|---|---|
| `adalqarau-runtime` | Production supervisor for API, workers, and bot |
| `adalqarau-api` | Connect RPC / gRPC API server |
| `adalqarau-sync-worker` | Durable contract sync chunk and tender participant worker |
| `adalqarau-telegram-bot` | Telegram bot |

## Development

```bash
# Start the consolidated local stack
docker compose up -d --build

# Run API
go run ./cmd/api
```

## Commands

From the repo root (`adalqarau/`):

```bash
just backend-generate   # regenerate protobuf + OpenAPI + config
just backend-build      # build all binaries
just backend-test       # run tests with coverage
just backend-lint       # run all linters
just backend-format     # format code
```

## Deploy

Handled via GitHub Actions (`docker-build` workflow). Builds a single image pushed to the local registry (`localhost:5000/adalqarau-backend:{version}`), then updates `~/adalqarau/docker-compose.yml` on the server.
Production deploys start the consolidated `adalqarau` runtime with the API, durable sync worker, and Telegram bot in one container.
