# AdalQarau Backend

Go backend for [adalqarau.kz](https://adalqarau.kz) — procurement analytics and corruption risk detection.

## Services

| Binary | Description |
|---|---|
| `daca-api` | Connect RPC / gRPC API server |
| `daca-jobs` | Cron jobs |
| `daca-sync-contracts` | Contract sync from goszakup.gov.kz |
| `daca-telegram-bot` | Telegram bot |

## Development

```bash
# Start dependencies (postgres, minio)
docker compose up -d db minio

# Run API
go run ./cmd/api
```

## Commands

From the repo root (`daca/`):

```bash
just backend-generate   # regenerate protobuf + OpenAPI + config
just backend-build      # build all binaries
just backend-test       # run tests with coverage
just backend-lint       # run all linters
just backend-format     # format code
```

## Deploy

Handled via GitHub Actions (`docker-build` workflow). Builds a single image pushed to the local registry (`localhost:5000/daca-backend:{version}`), then updates `~/adalqarau/docker-compose.yml` on the server.
