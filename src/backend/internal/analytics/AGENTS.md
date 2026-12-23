# The analytics service Agent Instructions

Guidance for agents working in `src/backend/internal/analytics/`. Read [`README.md`](README.md)
first: it describes how data moves and the rules below in context.

## Boundaries

- The analytics service is the only code that connects to ClickHouse.
- The analytics service has no users, sessions, or business configuration. The API passes the
  caller's scope with each query and thresholds with each build step.
- `proto/analytics/v1` is the contract with the API. It is internal to this
  repository but evolves additively once deployed: never reuse a removed
  field number or name.
- The contract lives in `src/backend/proto/analytics/v1`; its Go code is generated
  into `internal/pb/analytics/v1` by `pnpm backend:generate`, with the rest of the
  backend's generated code.

## Code

- `internal/analytics/rpc` maps protobuf and errors; it holds no SQL and no rules.
- An indicator is a module in `indicators/<name>`: an embedded
  `step.sql` and a `module.Module` declaring its parameters and tables. Step
  SQL must replace its output (`CREATE OR REPLACE TABLE`), because steps are
  retried.
- A table declaration is its read surface. Declare `Region` whenever rows
  belong to a region; mark a table `National` only when every analyst may see
  all of it. Declare `Members` when a row's lists can hold values of contracts
  outside the region it is read by, or a search reveals that they exist.
- Database names are substituted with `${base}` and `${build}`; every value is
  a bound parameter. Never build SQL from request text.
- Every read carries a scope that `query` applies in SQL. Store the
  filter dimensions on the indicator row instead of joining back to facts at
  read time.
- Time ranges in the contract are instants and half-open, `[from; before)`.
  A day, month, or year derived from an instant is derived in Asia/Almaty
  (see the invariants in `CONTEXT.md`).
- Landing tables are append-only. Do not add `ALTER TABLE ... UPDATE` or
  `DELETE`; model a change as a new snapshot.
- Schema files in `internal/analytics/chdb/schema` are forward-only and immutable once
  released.

## Verification

```bash
pnpm backend:lint
cd src/backend && go test ./internal/analytics/... ./internal/bootstrap/analyticsservice/   # needs Docker
```

Test behavior through the running service (`internal/bootstrap/analyticsservice` tests) rather than
through package internals. A new step needs a test that covers each condition
of its definition, and a check of its memory at production cardinality before
it is relied on: ClickHouse runs inside a memory budget
(`CLICKHOUSE_MEMORY_LIMIT`, 4 GiB by default) that a step must fit.
