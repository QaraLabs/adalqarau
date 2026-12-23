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

River owns everything about a job's execution: when it is due, its attempts and their errors, backoff, timeouts, rescuing a job whose worker died, and interrupting jobs at shutdown without spending an attempt. The product keeps only what belongs to the domain: the contract watermark (`cron_info`), the archival backfill's progress per year (`archival_contract_sync_progress`), and the lifecycle of exports (`unload_requests`). Finished jobs are kept for a week, failed and cancelled ones for thirty days.

- **Queues are concurrency lanes.** `analysis` runs the analytics build; `ingest` waits on the procurement source; `maintenance` holds short housekeeping; `sync` and `sync_tenders` synchronize contracts and tender participants; `export` generates exports and their notifications. A job never waits behind another lane.
- **Scheduled jobs are River periodic jobs** with cron expressions in `config.yaml`, evaluated in `Asia/Almaty`. River keeps schedules in memory, so a job with a catch-up window is also inserted when the engine starts, for its latest occurrence if that is still within the window. Every scheduled job is unique among waiting and running jobs: an occurrence that comes due while the previous one is still waiting or running is skipped, and so is a manual run.
- **Nightly analysis inserts its steps.** `nightly_analysis` starts at 23:00 and inserts `build_analytics`, with `collect_enstru_prices` on Sunday nights. The collection takes the new catalogue codes first and then refreshes the current year of the others, collected or attempted longest ago first, until its time is up. The build snoozes while reference prices are being collected and runs once they finished or failed for good.
- **Unchanged inputs are skipped.** A nightly build records a fingerprint of the code revision, the ingestion generation, the business configuration, and the ISO week as its job output, and completes without building when it matches the last build's. Every ingestion write, reference prices included, bumps the generation. A build an administrator starts always runs.
- **Contract synchronization is scheduled hourly from 07:15 to 22:15.** Each `sync_contracts` job fetches the window of updates since the previous one and keeps its progress as a River resumable cursor, saved after every stored page, so a retry or a restart continues after the last stored page. The watermark advances only when the whole window is stored. The same job inserts one `sync_archival_contracts` job per financial year whose backfill has not finished, and every stored page inserts a `sync_tender_participants` job per tender it refers to. Pausing synchronization pauses the `sync` and `sync_tenders` queues; a running job finishes its attempt. A build does not depend on the nightly pause: it freezes its facts first, so ingestion can continue while it runs.
- **`monitor_operations` alerts** through Telegram when the last completed contract window is older than its limit or a nightly step is still unfinished past its deadline. A job's final failure alerts as well, except for individual tenders; each condition is reported at most once per six hours. It also starts `build_analytics`, once per engine start, when the published build lacks tables or columns this release reads.

The engine refuses to start when `CRON_DB_MAX_CONNS` or `SYNC_DB_MAX_CONNS` is smaller than the configured lanes need, so raising `analysis_workers` or `ingest_workers` means raising the matching pool.

Adding a scheduled job means a kind and args type in `internal/bootstrap/jobs/kinds.go`, an entry in its catalog, a worker, and a block in `config.yaml`. The admin view lists jobs, retries them, runs scheduled jobs, and pauses synchronization through `jobs.Control`.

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
  publish. The build is named after the occurrence and the code revision, so a
  retry continues the same build and another release never does.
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

`config/config.go` is generated from `config/config.yaml` and remains tracked because normal package compilation imports it directly. Never edit generated output by hand. Run `pnpm backend:generate` after changing protobuf, SQL, config schema, RPC interfaces, or generated mocks.

## Verification

From the repository root:

```bash
pnpm backend:test
pnpm backend:lint
pnpm backend:build
```

Start with targeted package tests while changing one module, then run all three checks for lifecycle, authentication, migrations, shared contracts, or release-sensitive changes.
