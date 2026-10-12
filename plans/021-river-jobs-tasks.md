# River job engine: working task list

Working checklist for replacing the hand-rolled cron scheduler and polling
workers with River (open-source tier, self-hosted, same Postgres).

Constraints decided up front:

- One container, one process stays. The deploy workflow fences a single
  `adalqarau` writer around migrations; splitting a worker out is a separate,
  audited change.
- Open-source River only. No workflows, concurrency limits, or durable
  periodic jobs from the paid tier.
- Indicator SQL is not rewritten here. Methodology changes need result
  comparison on real data.

## Tasks

- [x] 0. Sync hotfix: failed runs no longer block enqueue; drop `TrdApp.isDeleted`
- [x] 1. Local Postgres for integration checks; add River dependency; confirm API
- [x] 2. Migrations: River schema via migrator; ledger columns; pipeline tables
- [x] 3. Job engine: client, queues, generic worker, cron scheduler, ledger
- [x] 4. Admin RPCs and health check re-backed; old scheduler deleted
- [x] 5. Nightly pipeline: dependency-ordered steps, two analysis lanes
- [x] 6. Skip steps whose inputs are unchanged
- [x] 7. OWS retry policy: backoff over an hour, rejected requests not retried
- [x] 8. Sync worker and unloads driven by River instead of 5s tickers
- [x] 9. Monitoring: freshness and overrun alerts; final-failure alerts
- [x] 10. Housekeeping step (vacuum) at pipeline end
- [x] 11. Config, compose, CI, docs; full test, vet, format; frontend check

## Decisions made along the way

- `scheduled_runs` stays the source of truth and River is the executor. The
  admin API keeps writing pending rows; one dispatcher binds ready rows to
  River jobs. This keeps the released admin contract and gives pipeline
  ordering without River's paid workflows.
- River's periodic jobs are in-memory only, so the existing cron scheduler
  keeps firing occurrences into the ledger. A missed occurrence is caught up
  within a per-job window, otherwise recorded as missed.
- The session advisory lock per job is replaced by a unique index on running
  rows. It pinned a connection for the whole run.
- Two pools as before (`CRON_*`, `SYNC_*`), defaults raised to 10 each.
- pgx moved to 5.11 with River. It reads DSN options literally, so the
  migrator now encodes spaces as `%20`.

## Not done, and why

- Shared staging table for the heaviest indicator queries and incremental
  recalculation. Both change indicator SQL; they need result comparison on
  production-sized data, which is not available outside the host.
- Splitting the worker into its own container (see constraints).
- Requeue of the 149,791 tender participant rows left in terminal error by the
  removed `TrdApp.isDeleted` field. It is a production data write.
