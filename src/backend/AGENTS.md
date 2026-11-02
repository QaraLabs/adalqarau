# Backend Agent Instructions

Guidance for agents working in `src/backend/`.

## Architecture

The backend is a Go service using Connect RPC/gRPC with REST transcoding.

- `cmd/*` contains only thin executable adapters for the three backend binaries (`runtime`, `analytics`, `migrator`).
- `internal/bootstrap/<process>` owns process lifecycle and composition of ports,
  services, adapters, and infrastructure.
- `internal/bootstrap/cronjobs/<name>` contains scheduled job composition and
  handlers invoked through its registry; these are not standalone commands.
- `internal/bootstrap/jobs` is the River job engine that schedules, dispatches,
  and executes those handlers. `scheduled_runs` records every occurrence; see
  `ARCHITECTURE.md` before changing queues, retries, or the nightly pipeline.
- `internal/auth`, `internal/admin`, `internal/exports`, `internal/telegram`, and
  `internal/syncing` are feature packages: one flat package holds a feature's
  Connect handlers, use cases, and persistence. `Handler` is the Connect
  implementation (`handler*.go`), `Service` the use cases, and `Store` the
  persistence (`store*.go`); `Repository` is the port a `Store` satisfies where
  tests fake it. A second service in a feature takes a prefix, such as
  `RetentionService` or `BotService`. A feature does not import another feature:
  bootstrap wires them through ports the consumer owns.
- `internal/app/<domain>` contains Connect inbound adapters and protobuf conversion
  for the remaining domains. `internal/app/request` holds what they and the
  feature handlers share when reading a request, and `internal/app/protomapping`
  what they share when building protobuf messages.
- `internal/authctx` carries the authenticated principal through a context.
- Code with one user lives in that package. Code with several users gets a
  package named for what it owns; `internal/architecture` rejects `tools`,
  `util`, `utils`, `common`, `helpers`, `shared`, and `misc`.
- `internal/service/<domain>` contains application use cases and owned ports for
  the remaining domains.
- `internal/repository/<domain>` and `internal/adapter/<system>` implement outbound
  persistence and external-system adapters.
- `internal/model/<domain>` contains domain types and policy.
- Core packages under `internal/model`, `internal/service`, `internal/app`, and
  the feature packages must not import `cmd` or `internal/bootstrap`; composition
  points inward.
- `internal/pb` and sqlc output in `internal/db` are generated locally and
  ignored by Git. Do not edit them manually; `internal/db/schema_test.go` is
  handwritten and version-controlled.
- `queries/*.sql` are sqlc query sources; `migrations/*.sql` are goose
  migrations.

## Minimal Commands

Run from the repository root:

```bash
just backend-generate   # proto, sqlc, RPC stubs, config, go generate, format
just backend-test       # generate, then test with coverage
just backend-lint       # generate, then golangci-lint, squawk, buf, protolint
just backend-build      # generate, then build all backend binaries
just backend-format     # format handwritten Go, then go mod tidy
```

Run backend commands with the generation and lint tools available on `PATH`;
do not install them into the module with `go get` or maintain a second local
tool bootstrap.

For a narrow package check:

```bash
cd src/backend
go test ./internal/<package>/...
```

## Coding Patterns

- Keep changes aligned with the existing domain package structure.
- Add RPC behavior through proto, generated code, the feature package (or
  `internal/app`, `internal/service`, and `internal/repository` for the other
  domains), and server wiring as needed.
- Connect handlers return `*connect.Response[...]` and should use protobuf
  getters such as `req.Msg.GetField()`.
- Handlers should validate request shape, resolve context access, and return
  `apperror` values. A new reason needs messages in every frontend locale; the
  API sends the reason, never user-facing text.
- Wrap internal errors with `%w` and a short static message that says what
  failed, not a package path; return `err` when a message would only repeat the
  callee's. `internal/architecture` rejects `const op`.
- Repository methods should accept `context.Context`, wrap query errors, and map
  database rows into domain models.
- Take a `*slog.Logger` in the constructor and log with
  `logger.InfoContext(ctx, ...)` and `logging.WithError(err)`, not `log` or
  package-level `slog`. Bootstrap builds the logger once per process with
  `logging.New`; a constructor without an error return wraps it in
  `logging.Required`, one that validates dependencies rejects a nil logger. A
  helper without a struct takes the logger as a parameter or returns an error
  for its caller to log. Tests pass `slog.New(slog.DiscardHandler)`.
- Test against a port's behaviour: use a small in-memory fake or a real database
  for repositories and stores, and keep generated mocks for narrow outbound ports.
  A fake of behaviour that lives in SQL needs a contract test against PostgreSQL,
  as in `internal/exports/repository_contract_test.go`.
- Keep generated mocks in the `mocks` directory of the package that owns the
  interface, regenerate them instead of editing manually, and never add their
  ignored `*_mock.go` outputs to Git.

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
