# Porting an indicator from PostgreSQL to Argus

This is the working procedure while indicators move from the backend's
PostgreSQL jobs into Argus modules. Read [`README.md`](README.md) and
[`AGENTS.md`](AGENTS.md) first.

## What a port is

One package, `src/backend/internal/argus/indicators/<name>/`, containing:

- `step.sql` — computes the indicator's tables in the build database.
- `module.go` — a `module.Module` value named `Module`: name, parameters,
  requirements, embedded SQL, and the declaration of every table readers get.
- `module_test.go` — fixture tests for each condition of the definition, and
  `TestParityOnSlice`.

[`indicators/superdumping`](indicators/superdumping) is the
reference. Nothing else needs to change except one line in
`internal/argus/modules/modules.go` and, for parameters, one entry in the backend's
`build_argus.StepParams`.

## Source of truth

The PostgreSQL implementation is the specification:

- processing SQL: `src/backend/queries/<indicator>.sql` (queries named
  `Process…`), some in `src/backend/migrations/*.sql` as functions;
- how it is called and with which thresholds:
  `src/backend/internal/service/<indicator>` and
  `src/backend/internal/model/serviceconfig`;
- what readers need: the `Get…`/`List…`/`Count…` queries of the same file and
  the indicator's messages in `src/protobuf/api`;
- the method in words: `docs/methodology/indicators.md`.

Port the meaning, not the text. Keep every eligibility rule. Drop what exists
only because PostgreSQL updates rows in place: `hidden` flags, upserts,
`ON CONFLICT`, cursors, batching for lock time, `MATERIALIZED` hints.

## Facts available to a step

In `${build}`, frozen by the snapshot step (see `internal/argus/snapshot/sql`):

| Table | PostgreSQL table | Notes |
| --- | --- | --- |
| `contracts` | `contracts` | one row per contract, its current state |
| `contract_plans` | `contract_plans` | `is_active` and `is_deleted` are `Bool`, never missing |
| `contract_acts` | `acts` | `type_act` is `Int64` |
| `contract_payments` | `contract_payments` | only payments with a date and a non-zero sum |
| `tender_participants` | `tender_participants` | current participants of each tender |
| `companies` | `company` | exactly one row per BIN |
| `company_cards` | `company` | every card of a BIN, one per source `pid` |
| `reference_prices` | `enstru_price_data` | one row per (code, unit, year): `record_count`, `median_price` |

Column names match PostgreSQL. `DESCRIBE TABLE` shows the types.

## Rules

- **Money is exact.** Amount columns are `Decimal(18, 2)`. Compare thresholds
  in decimals and without dividing where a row can sit exactly on a threshold:
  write `(a - b) * 100 >= toDecimal128(@pct, 4) * a`, not `(a - b) * 100 / a
  >= @pct`. Bind an amount threshold as `toDecimal128(@x, 2)`. Sums of
  amounts need `toDecimal128(sum(x), 2)`. Output columns for display are
  `Float64` (`toFloat64(...)`).
- **Calendar units are Asia/Almaty.** A day, month, or year taken from an
  instant uses `toTimeZone(x, 'Asia/Almaty')`. PostgreSQL in production uses
  the GMT session and is wrong at day boundaries; do not copy that.
  `fin_year` is a source attribute, not derived from a date.
- **Missing values.** Source text columns are `''` when empty, numbers `0`,
  optional instants `Nullable`. PostgreSQL `COALESCE(x, …)` on a column that
  cannot be missing here is dropped.
- **Steps replace their output.** Every statement is
  `CREATE OR REPLACE TABLE ${build}.<table> ENGINE = MergeTree ORDER BY … AS
  SELECT …`. Statements end with `;` at the end of a line and run in order;
  helper tables are fine and should be named `<module>_…`.
- **Reads never join.** Put every column a reader filters, sorts, or shows on
  the indicator row: region, year, trade method, BINs, customer and supplier
  names (join `${build}.companies` in the step), tender identifiers, dates.
  Declare the region column in `Table.Region`.
- **Parameters** are named floats, written `@name` in SQL and listed in
  `Module.Params`. Name them after the business configuration key. Do not
  write `@` anywhere else in the SQL.
- **Memory.** The server has a 4 GiB budget. Filter before aggregating, join
  the small side on the right, and avoid building arrays of all rows. Check
  the step's peak on the slice (below); stay under about 1.5 GiB.
- Signals are for review, not findings. Keep evidence columns.

## Environment

Three containers are shared by everyone working on ports. Do not restart or
reconfigure them, and write only your own tables.

| What | Where |
| --- | --- |
| ClickHouse for unit tests | `ARGUS_TEST_CLICKHOUSE_ADDR=localhost:59001` |
| ClickHouse with the real 2025 slice | `ARGUS_PARITY_CLICKHOUSE_ADDR=localhost:59000`, `ARGUS_PARITY_CLICKHOUSE_PASSWORD=chpass`; base database `argus`, frozen build `argus_build_slice` |
| PostgreSQL with the same slice | `postgres://postgres:pgpass@localhost:55432/adal` |

```bash
cd src/backend
export ARGUS_TEST_CLICKHOUSE_ADDR=localhost:59001
go test ./internal/argus/indicators/<name>/
ARGUS_PARITY_CLICKHOUSE_ADDR=localhost:59000 ARGUS_PARITY_CLICKHOUSE_PASSWORD=chpass \
  go test -run TestParityOnSlice -v ./internal/argus/indicators/<name>/
~/go/bin/golangci-lint run --config=.golangci.pipeline.yaml ./internal/argus/indicators/<name>/...
```

Shell notes: the shell is zsh with `noclobber` (overwrite a file with `>|`)
and `rm` is interactive (use `command rm -f`).

Query the slice directly with:

```bash
docker exec argus-par-ch clickhouse-client --user argus --password chpass \
  --database argus_build_slice -q "…"
PGPASSWORD=pgpass psql -X -At -h localhost -p 55432 -U postgres -d adal -c "…"
```

## Parity

A port is done when Argus and PostgreSQL agree on the slice.

1. Read the production thresholds from the slice:
   `SELECT key, value FROM service_config`.
2. Compute in PostgreSQL: take the `Process…` query, replace each
   `sqlc.arg('x')` / `sqlc.narg('x')` with the value, and run it with psql
   after `SET timezone = 'Asia/Almaty'` (so PostgreSQL follows the calendar
   rule too). It writes the indicator's own PostgreSQL table.
3. Compute in Argus with `TestParityOnSlice` and the same thresholds.
4. Compare row sets and every value: export the Argus table as CSV, load it
   into a scratch PostgreSQL table named `argus_<module>`, and count rows only
   in one side and rows whose values differ. Compare amounts exactly and
   percentages within `1e-9`.
5. Explain every difference. The acceptable ones are a PostgreSQL defect you
   can name (state which) or the calendar rule. Anything else is a bug in the
   port.
6. Read the step's peak memory and duration:
   `SELECT formatReadableSize(max(memory_usage)), max(query_duration_ms) FROM
   system.query_log WHERE type = 'QueryFinish' AND event_time > now() - 600
   AND query LIKE '%<table>%'` after `SYSTEM FLUSH LOGS`.

A one-year slice holds every 2025 contract and their amendments. An indicator
that compares across years sees less than production does, but both sides see
the same rows, so parity still holds.

## Tests

`modtest.Run` ingests fixture contracts into a fresh database, freezes them,
and computes the given steps; `Rows` reads a declared table back through the
service's reader. Cover each rule of the definition with a contract that
passes and one that fails for that rule alone, and include a row exactly on
each threshold. Tests are named for the behaviour they protect.

## Serving a ported indicator's reads from the backend

After a module is registered, the backend reads it through
`src/backend/internal/adapter/argus`. One file per indicator,
`<indicator>.go` with `<indicator>_test.go`, modelled on `super_dumping.go`:

- a type `<Indicator>Reads` with a constructor method on `*Client`, whose
  methods are the read methods of the indicator's existing port (the
  `Repository` interface, or the read part of it, in
  `src/backend/internal/service/<indicator>`), with the same signatures, so
  the service does not change;
- it maps the port's filter to a query on the module's declared tables and
  maps rows back to the domain model the PostgreSQL repository returns
  (`src/backend/internal/repository/<indicator>` is the reference for every
  field, default, and sort mapping);
- regions are never conditions: `scopeOf(filter.Regions)` puts them in the
  scope. Use `allRegions()` only where the PostgreSQL query applies no region
  filter at all, and say so in a comment;
- dates shown to people come from instants through `calendarDate` (Almaty).

`read.go` has the helpers: `c.query`, `c.export`, `c.distinct`,
`c.publishedAt`, the `record` accessors, `anyOf`, `condition`, the value
builders, `order`, and in `super_dumping.go` `contractClauses` and `orderOf`
for tables with the contract-list columns. If you need a helper that is not
there, define it in your own file with a name prefixed by your indicator.

Tests run against a fake Argus (`fakeArgus` in `argus_test.go`: it records
`QueryRequest`s and returns the `columns`/`rows` you set). Test the request
(table, scope, each clause, order, page) and the mapping of every field,
including a missing value. Do not test against PostgreSQL here.

What the adapter cannot serve from the declared tables is a finding, not
something to paper over: report it. Never read PostgreSQL from the adapter.

Wiring is done centrally (`internal/bootstrap/argus/argus.go` and the
service constructors), so an adapter port reports what it needs wired instead
of editing those files.

```bash
cd src/backend
go build ./internal/adapter/argus/ && go test ./internal/adapter/argus/
~/go/bin/golangci-lint run --config=.golangci.pipeline.yaml ./internal/adapter/argus/...
```

Several people edit this one Go package at once, each in their own files. If
it stops compiling because of a file that is not yours, wait a minute and
retry; never edit someone else's file.
