# Backend architecture

The backend is one Go module with seven executable adapters and a shared internal implementation. It intentionally does not expose a public Go library.

## Processes

| Command | Lifecycle |
|---|---|
| `cmd/runtime` | Runs the migration gate, starts required production processes, and supervises them |
| `cmd/api` | Serves Connect RPC, gRPC, and REST-transcoded endpoints |
| `cmd/sync-worker` | Processes synchronization pipelines, scheduled runs, and unloads |
| `cmd/cron-scheduler` | Enqueues configured scheduled jobs; it does not execute them |
| `cmd/cron-runner` | Executes one named job for operator use |
| `cmd/telegram-bot` | Runs Telegram polling |
| `cmd/migrator` | Applies forward Goose migrations under a PostgreSQL advisory lock |

Every `cmd` package owns OS signal handling, writes the terminal process error, and is the only layer allowed to call `os.Exit`. Each `internal/bootstrap/<process>` module accepts a parent `context.Context`, owns composition and cleanup, waits for the work it starts, and returns an error.

`cron-runner` and `cron-scheduler` remain separate because their lifecycle and operational contracts differ: one is an operator-invoked one-shot command, while the other is a required long-running production process.

## Dependency direction

```text
cmd
 └─ bootstrap
     ├─ app                 inbound Connect adapters and protobuf mapping
     ├─ service             application use cases and consumer-owned ports
     ├─ repository          PostgreSQL adapters
     ├─ adapter             external-system adapters
     ├─ infrastructure      process-independent infrastructure
     └─ model               domain types and policy
```

Dependencies point inward:

- `model` must not depend on transport, persistence, commands, or composition.
- `service` owns outbound interfaces used by its use cases and must not construct concrete adapters.
- `app` validates transport shape, derives access from authenticated context, invokes use cases, and maps domain results to protobuf.
- `repository` and `adapter` implement consumer-owned interfaces.
- `bootstrap` is the only place that assembles the production object graph.

Architecture tests under `internal/architecture` enforce process ownership and protect transport-neutral modules already migrated to this design. Remaining legacy transport coupling is migrated domain-by-domain so protobuf changes, stored JSON compatibility, and user-facing error behavior are not changed together in an unsafe repository-wide rewrite.

## Domain organization

The repository currently uses a layer-first top-level layout and domain-oriented packages within each layer. Keep a domain package only when it owns policy or hides meaningful orchestration. Delete pass-through modules that only rename another method. Do not create generic `common`, `shared`, `util`, or `platform` packages; place behavior with its domain or technical owner.

Risk indicators are decision-support signals, not legal findings. Regional access is always derived from authenticated context and never trusted from request fields.

## Generated code

The following outputs are generated locally and ignored by Git:

- `internal/pb` from protobuf definitions;
- sqlc output in `internal/db`;
- minimock outputs under service `mocks` directories.

`config/config.go` is generated from `config/config.yaml` and remains tracked because normal package compilation imports it directly. Never edit generated output by hand. Run `just backend-generate` inside `nix develop` after changing protobuf, SQL, config schema, RPC interfaces, or generated mocks.

## Verification

From the repository root:

```bash
nix develop --command just backend-test
nix develop --command just backend-lint
nix develop --command just backend-build
```

Start with targeted package tests while changing one module, then run all three checks for lifecycle, authentication, migrations, shared contracts, or release-sensitive changes.
