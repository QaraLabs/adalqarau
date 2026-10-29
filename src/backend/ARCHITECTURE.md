# Backend architecture

The backend is one Go module with three executable adapters and a shared internal implementation. It intentionally does not expose a public Go library.

## Processes

| Command | Lifecycle |
|---|---|
| `cmd/runtime` | Applies migrations, then runs the API, the job engine, and the Telegram webhook in one process |
| `cmd/migrator` | Applies forward Goose migrations under a PostgreSQL advisory lock, then River's own migrations |
| `cmd/argus` | Runs Argus, the data service that owns ClickHouse (`internal/argus`, composed in `internal/bootstrap/argusservice`). A separate process with its own lifecycle and resources; the API talks to it over Connect |

Every `cmd` package owns OS signal handling, writes the terminal process error, and is the only layer allowed to call `os.Exit`. Each `internal/bootstrap/<component>` module accepts a parent `context.Context`, owns composition and cleanup, waits for the work it starts, and returns an error. The runtime cancels every component if a required component exits. The API mounts and registers the Telegram webhook when `TELEGRAM_WEBHOOK_URL` and `TELEGRAM_WEBHOOK_SECRET` are set.

## Background jobs

`internal/bootstrap/jobs` runs all background work on [River](https://riverqueue.com), a job queue that lives in the application database (schema `river`). Only its open-source tier is used.

- **`scheduled_runs` is the record of every job occurrence**; River only executes. The cron scheduler (timezone `Asia/Almaty`) adds a pending row when an expression fires, the admin API adds one for a manual run or a retry, and the nightly pipeline adds one per step. A single dispatcher turns ready rows into River jobs, and the worker mirrors each outcome back onto the row.
- **Queues are concurrency lanes.** `analysis` runs heavy SQL and is sized to the database (two workers); `ingest` waits on the procurement source; `maintenance` holds short housekeeping; `sync` and `export` drain the contract-sync and unload tables, around the clock. A job never waits behind another lane.
- **Nightly analysis is one pipeline, not clock times.** `nightly_analysis` starts at 23:00 and creates an `analysis_runs` row with one step per analysis job. A step starts when the steps it depends on are terminal: indicators are independent, scoring waits for all of them, table maintenance waits for scoring, and on Sunday nights the anomalous-price step waits for the weekly reference-price collection. A failed step leaves the run `partial`; later steps still run and an alert is sent.
- **Unchanged inputs are skipped.** A stateless step is recorded as `skipped` when the code revision, the ingestion generation, the business configuration, and its upstream results match its last result. Every ingestion write bumps the generation before and after it commits. The ISO week is part of the fingerprint, so every step recomputes at least weekly. Steps that keep their own progress (joint bidders, contract fragmentation, scoring) always run.
- **Contract synchronization runs from 07:00 to 23:00** so ingestion does not change data while the pipeline reads it.
- **A job runs one occurrence at a time**, enforced by a unique index on running rows. A run whose worker stops heartbeating for two minutes is handed to a fresh River job; a run interrupted by shutdown resumes without spending an attempt.
- **`monitor_operations` alerts** through Telegram when the last completed contract sync is older than its limit or a nightly pipeline is still running past its deadline. Final job failures alert as well, at most once per six hours per condition.

The engine refuses to start when `CRON_DB_MAX_CONNS` or `SYNC_DB_MAX_CONNS` is smaller than the configured lanes need, so raising `analysis_workers` or `ingest_workers` means raising the matching pool.

## Argus

Argus is a separate service that owns ClickHouse (see
[its README](../argus/README.md)). It is optional: with `ARGUS_URL` empty the
backend behaves exactly as without it.

- **Ingestion mirrors to Argus.** With Argus configured, the contract service
  sends every page it stores in PostgreSQL to Argus as well, using the stored
  values (resolved region and BINs). A mirror failure fails the page, so the
  sync chunk is retried and the two stores do not drift; both sides accept a
  repeated page.
- **`build_argus` is a nightly step.** It asks Argus to freeze its facts,
  compute its indicators with the current business thresholds, and publish.
  The build is named after the occurrence, so a retry continues the same
  build. Nothing in PostgreSQL waits for it.
- **Reads move per module.** `ARGUS_READ_MODULES` lists the modules whose
  reads go through `internal/adapter/argus`; PostgreSQL keeps computing a
  routed module, so removing it from the list moves reads back. Excel exports
  still read PostgreSQL.

`internal/bootstrap/argus` owns the connection and the routing decision.

Adding a job means adding it to a catalog in `internal/bootstrap/cronjobs/registry` with its queue; analysis jobs also declare what they follow in the pipeline.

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

`config/config.go` is generated from `config/config.yaml` and remains tracked because normal package compilation imports it directly. Never edit generated output by hand. Run `just backend-generate` after changing protobuf, SQL, config schema, RPC interfaces, or generated mocks.

## Verification

From the repository root:

```bash
just backend-test
just backend-lint
just backend-build
```

Start with targeted package tests while changing one module, then run all three checks for lifecycle, authentication, migrations, shared contracts, or release-sensitive changes.
