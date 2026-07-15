# Backend Agent Instructions

Guidance for agents working in `src/backend/`.

## Architecture

The backend is a Go service using Connect RPC/gRPC with REST transcoding.

- `cmd/api` wires config, database, migrations, repositories, services, handlers,
  middleware, health checks, and reflection.
- `cmd/sync_worker`, `cmd/telegram_bot`, and `cmd/cronjobs/*` are executable
  entrypoints for background work.
- `internal/app/<domain>` contains Connect handlers and protobuf conversion.
- `internal/service/<domain>` contains business logic.
- `internal/repository/<domain>` contains database access.
- `internal/model/<domain>` contains domain types.
- `internal/pb` and `internal/db` are generated. Do not edit them manually.
- `queries/*.sql` are sqlc query sources; `migrations/*.sql` are goose
  migrations.

## Minimal Commands

Run from the repository root:

```bash
just backend-generate   # proto, sqlc, RPC stubs, config, go generate
just backend-test       # tests with coverage
just backend-lint       # golangci-lint, squawk, buf lint, protolint
just backend-build      # api, runtime, sync worker, telegram bot binaries
just backend-format     # gofmt, goimports, golines, go mod tidy
```

If generator tools are missing:

```bash
just backend-install-tools
```

For a narrow package check:

```bash
cd src/backend
go test ./internal/<package>/...
```

## Coding Patterns

- Keep changes aligned with the existing domain package structure.
- Add RPC behavior through proto, generated code, `internal/app`,
  `internal/service`, `internal/repository`, and server wiring as needed.
- Connect handlers return `*connect.Response[...]` and should use protobuf
  getters such as `req.Msg.GetField()`.
- Handlers should validate request shape, resolve context access, and use
  `human_error` helpers for user-facing errors.
- Business services should wrap internal errors with operation context using
  `%w`.
- Repository methods should accept `context.Context`, wrap query errors, and map
  database rows into domain models.
- Use `logger.Info/Warn/Error(ctx, ...)` and `logger.WithError(err)` instead of
  `log` or package-level `slog`.
- Keep generated mocks under service package `mocks` directories and regenerate
  them instead of editing manually.

## Generation

Run `just backend-generate` after changing:

- `.proto` files under `src/protobuf`
- sqlc queries or schema inputs
- service interfaces with `//go:generate minimock`
- config schema or generated config inputs
- RPC methods or service definitions

## Security And Migrations

- `cmd/migrator` owns bounded, PostgreSQL-advisory-locked Goose execution. The runtime gates child startup on the same idempotent migrator, so both deploy-time and restart-time migration paths remain defense in depth.
- Migrations used by predeploy must follow backward-compatible expand/contract/forward-repair policy. Automated workload rollback never reverses database schema changes.
- New public endpoints must be added deliberately to the relevant auth route maps.
- Viewer and region access are context-based; do not trust request fields alone
  for protected data access.
- Never log credentials, tokens, passwords, raw auth headers, or sensitive
  personal data.
- Use goose annotations in migrations.
- Use `TEXT` for textual migration columns, never `VARCHAR` or bounded text
  lengths.
- Use `-- +goose NO TRANSACTION` for `CREATE INDEX CONCURRENTLY`,
  `DROP INDEX CONCURRENTLY`, and other statements that cannot run in a
  transaction.
- Prefer idempotent migrations with `IF EXISTS`, `IF NOT EXISTS`, or guarded
  `DO $$` blocks where practical.

## Verification

- Small Go logic change: targeted `go test`.
- SQL, proto, config, or interface generation change: `just backend-generate`.
- Backend behavior change: `just backend-test`.
- Migration, auth, shared, or release-sensitive change: add `just backend-lint`
  and `just backend-build`.
- Concurrency-sensitive change: add `just backend-test-race`.
