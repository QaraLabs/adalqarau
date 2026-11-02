# Backend architecture

The backend is one Go module with three executable adapters and a shared internal implementation. It intentionally does not expose a public Go library.

## Processes

| Command | Lifecycle |
|---|---|
| `cmd/runtime` | Applies migrations, then runs the API, the job engine, and the Telegram webhook in one process |
| `cmd/migrator` | Applies forward Goose migrations under a PostgreSQL advisory lock, then River's own migrations |
| `cmd/analytics` | Runs the analytics service, which owns ClickHouse (`internal/analytics`, composed in `internal/bootstrap/analyticsservice`). A separate process with its own lifecycle and resources; the API talks to it over Connect |

Every `cmd` package owns OS signal handling, writes the terminal process error, and is the only layer allowed to call `os.Exit`. Each `internal/bootstrap/<component>` module accepts a parent `context.Context`, owns composition and cleanup, waits for the work it starts, and returns an error. The runtime cancels every component if a required component exits. The API mounts and registers the Telegram webhook when `TELEGRAM_WEBHOOK_URL` or `TELEGRAM_WEBHOOK_SECRET` is set.

## Background jobs

`internal/bootstrap/jobs` runs all background work on [River](https://riverqueue.com), a job queue that lives in the application database (schema `river`). Only its open-source tier is used.

- **`scheduled_runs` is the record of every job occurrence**; River only executes. The cron scheduler (timezone `Asia/Almaty`) adds a pending row when an expression fires, the admin API adds one for a manual run or a retry, and the nightly pipeline adds one per step. A single dispatcher turns ready rows into River jobs, and the worker mirrors each outcome back onto the row.
- **Queues are concurrency lanes.** `analysis` runs the analytics build; `ingest` waits on the procurement source; `maintenance` holds short housekeeping; `sync` and `export` drain the contract-sync and unload tables, around the clock. A job never waits behind another lane.
- **Nightly analysis is one pipeline, not clock times.** `nightly_analysis` starts at 23:00 and creates an `analysis_runs` row with one step per pipeline job: `collect_enstru_prices` on Sunday nights, then `build_analytics`. A step starts when the steps it depends on are terminal. A failed step leaves the run `partial`; later steps still run and an alert is sent.
- **Unchanged inputs are skipped.** The build is recorded as `skipped` when the code revision, the ingestion generation, the business configuration, and its upstream results match its last result. Every ingestion write bumps the generation before and after it commits. The ISO week is part of the fingerprint, so the build recomputes at least weekly.
- **Contract synchronization is scheduled hourly from 07:15 to 22:15**, before the pipeline starts. A build does not depend on that pause: it freezes its facts first, so ingestion can continue while it runs.
- **A job runs one occurrence at a time**, enforced by a unique index on running rows. A run whose worker stops heartbeating for two minutes is handed to a fresh River job; a run interrupted by shutdown resumes without spending an attempt.
- **`monitor_operations` alerts** through Telegram when the last completed contract sync is older than its limit or a nightly pipeline is still running past its deadline. Final job failures alert as well, at most once per six hours per condition.

The engine refuses to start when `CRON_DB_MAX_CONNS` or `SYNC_DB_MAX_CONNS` is smaller than the configured lanes need, so raising `analysis_workers` or `ingest_workers` means raising the matching pool.

Adding a job means adding it to a catalog in `internal/bootstrap/cronjobs/registry` with its queue; analysis jobs also declare what they follow in the pipeline.

## Analytics service

The analytics service is a separate service that owns ClickHouse (see
[its README](internal/analytics/README.md)). It holds the procurement facts and computes
and serves every indicator. The API keeps PostgreSQL for application state
only (users, access, configuration, jobs, sync bookkeeping, exports, cache, and
the `regions` and `ref_enstru_registry` reference data) and does not start
without `ANALYTICS_URL`. No query reads or writes the procurement fact tables
still in PostgreSQL; they stay until a separate migration drops them.

- **Ingestion writes to the analytics service.** `internal/syncing` resolves each page
  (regions and BINs, against PostgreSQL's `regions`) and sends it to the analytics service, as
  do the participant, register, tender, and reference-price syncs. A failed
  write fails the page, so it is retried; the analytics service accepts a repeated page. Every
  write is bracketed by ingestion marks, which is how a nightly build knows
  there is something new.
- **`build_analytics` is the nightly computation.** It asks the analytics service to freeze its
  facts, compute its indicators with the current business thresholds, and
  publish. The build is named after the occurrence, so a retry continues the
  same build.
- **Reads are as of the build.** Facts on a page come from the published build,
  like the indicators next to them, so they are as fresh as the last build.
  With nothing published, reads fail rather than return nothing.
- **Exports pin a build.** Every sheet of an export reads the build published
  when it opens.

`internal/bootstrap/analytics` owns the connection; `internal/adapter/analytics` is the client.

## Dependency direction

```text
cmd
 └─ bootstrap
     ├─ app                 inbound Connect adapters and protobuf mapping
     ├─ service             application use cases and consumer-owned ports
     ├─ repository          PostgreSQL adapters
     ├─ auth, admin, exports,
     │  telegram, syncing   feature packages: handlers, use cases, persistence
     ├─ adapter             external-system adapters
     ├─ infrastructure      process-independent infrastructure
     ├─ authctx             authenticated principal on a request context
     ├─ model               domain types and policy
     └─ analytics           the analytics service; shares the module, not the layers
```

Dependencies point inward:

- `model` must not depend on transport, persistence, commands, or composition.
- `service` owns outbound interfaces used by its use cases and must not construct concrete adapters.
- `app` validates transport shape, derives access from authenticated context, invokes use cases, and maps domain results to protobuf.
- `repository` and `adapter` implement consumer-owned interfaces.
- A feature package holds what `app`, `service`, and `repository` hold for the other domains. Its `Handler` validates and maps, its `Service` runs the use cases, and its `Store` persists; it may import `db`, `pb`, `model`, `adapter`, infrastructure, `authctx`, `app/request`, and `app/protomapping`, and never another feature.
- `bootstrap` is the only place that assembles the production object graph.

Architecture tests under `internal/architecture` enforce these directions and the process boundary, and reject vague package names, `const op` labels, package-level loggers, and SQL outside sqlc.

## Domain organization

Auth, admin, exports, Telegram, and the contract sync are grouped by feature: each is one flat package under `internal/`. The sync is `internal/syncing`, because `sync` would shadow the standard library package the pipeline uses and `internal/analytics/ingest` already names the other side of ingestion. Indicators and the other domains keep the layer-first layout, with domain-oriented packages within each layer. Keep a domain package only when it owns policy or hides meaningful orchestration. Delete pass-through modules that only rename another method. Do not create generic `common`, `shared`, `util`, or `platform` packages; place behavior with its domain or technical owner.

Risk indicators are decision-support signals, not legal findings. Regional access is always derived from authenticated context and never trusted from request fields.

## Generated code

The following outputs are generated locally and ignored by Git:

- `internal/pb` from protobuf definitions;
- sqlc output in `internal/db`;
- minimock outputs in the `mocks` directory of the package that owns each interface.

`config/config.go` is generated from `config/config.yaml` and remains tracked because normal package compilation imports it directly. Never edit generated output by hand. Run `just backend-generate` after changing protobuf, SQL, config schema, RPC interfaces, or generated mocks.

## Verification

From the repository root:

```bash
just backend-test
just backend-lint
just backend-build
```

Start with targeted package tests while changing one module, then run all three checks for lifecycle, authentication, migrations, shared contracts, or release-sensitive changes.
