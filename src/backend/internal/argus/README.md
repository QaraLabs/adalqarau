# Argus

Argus is the data service of [AdalQarau](../../../../README.md). It is the only
process that talks to ClickHouse. It stores the procurement facts the API
fetches, computes indicators from them, and serves the results.

The API keeps PostgreSQL for users, access, configuration, jobs, and exports,
and calls Argus over Connect (gRPC-compatible). Argus never sees a user: the
API authenticates people and passes the regions they may read with every
query.

| Concern | API | Argus |
| --- | --- | --- |
| Fetching from the procurement source, retries, schedules | owns | — |
| Users, roles, regions, business thresholds | owns | receives per call |
| Procurement facts and their history | — | owns |
| What an indicator computes and how it is stored | — | owns |
| When a build runs and with which thresholds | owns | — |

Argus is being adopted module by module. It ingests contracts, tender
participants, and reference prices, and computes the indicators listed in
`internal/argus/modules`. Each indicator's reads move to Argus separately, through
`ARGUS_READ_MODULES`; until then they stay in PostgreSQL.

## How data moves

1. **Ingest.** The API sends each contract as a whole snapshot: the contract,
   its plans, acts, payments, and company cards. Landing tables are
   append-only. A contract's current state is its snapshot with the greatest
   source modification time, and its children are the rows of that snapshot,
   so nothing is ever updated or deleted. Sending the same snapshot again
   stores nothing.
2. **Build.** A build is a ClickHouse database of its own. Its first step
   freezes the current state of every fact table; every later step computes
   one indicator from the frozen copy. Steps replace their output, so a step
   can be retried.
3. **Publish.** Publishing changes which build queries resolve. A build
   readers are using is never modified, so a reader sees one consistent night
   of data, and ingestion can continue while a build is computed. Old builds
   are dropped beyond `ARGUS_BUILD_RETENTION`.
4. **Query.** A caller names a table and columns a module has declared and
   combines conditions from a fixed set of operators. It never sends SQL.
   A read can also group rows and compute sums, maxima, and distinct counts
   per group, for numbers that depend on the caller's regions. Every query
   carries a scope and reads the published build. Responses name
   the build they were read from, which pins the data snapshot behind a
   result.

## Layout

Argus lives in the backend module as its own process. Paths are relative to
`src/backend`:

```text
proto/argus/v1/                   The contract between the API and Argus.
cmd/argus/                        Process entry point (binary adalqarau-argus).
internal/bootstrap/argusservice/  Configuration, composition, and lifecycle.
internal/argus/chdb/              ClickHouse connection and base-database schema.
internal/argus/ingest/            Writes snapshots to the landing tables.
internal/argus/build/             Build registry: start, run step, publish, retention.
internal/argus/snapshot/          The step that freezes facts.
internal/argus/module/            What an indicator contributes: a step and declared tables.
internal/argus/indicators/<name>/ One package per indicator: SQL and its Module.
internal/argus/projections/<name>/ Projections computed from facts or indicators.
internal/argus/modules/           The list of every module, in dependency order.
internal/argus/query/             Reads declared tables: scope, conditions, order, paging.
internal/argus/modtest/           Runs modules on fixtures or on the real-data slice.
internal/argus/rpc/               Connect handlers and protobuf mapping.
clickhouse/                       Server configuration for the ClickHouse container.
scripts/argus/                    One-time import and real-data slice scripts.
```

An indicator is a module: a package with a `step.sql` and a `Module` value
that names its parameters and declares the tables readers get. Adding one
means adding that package and one line in `internal/argus/modules`. The build
service runs its step and the read service serves its tables without further
wiring; the contract does not change. [`PORTING.md`](PORTING.md) is the
procedure for moving an indicator here from PostgreSQL.

The read contract is deliberately generic. There are about forty read models
with the same shape (filter, sort, page, export), and one typed service per
table would be the same code forty times. What keeps it safe is that the
declaration is the whole surface: only declared tables and columns can be
named, operators are checked against column types, and a table without a
region column cannot be read by a region-restricted caller unless it is
declared national.

## Rules

- **Scope is mandatory.** A query without a scope is rejected. Region
  restrictions are SQL conditions on every read, never a filter in Go.
- **No SQL from callers.** Identifiers come from module declarations and
  values are bound as parameters.
- **Schema files are forward-only.** A released file in
  `internal/chdb/schema` is never edited.
- **Money is exact.** Amounts are `Decimal(18, 2)` and thresholds are compared
  without floating point. With floats, a contract exactly 20% below its plan
  computes as 19.999999999999996% and is missed; that happened to 305 of
  6,548 real contracts before the columns were changed.
- **Risk output is a signal for review**, not a finding.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `ARGUS_AUTH_TOKEN` | required | Shared secret the API presents; at least 32 characters |
| `ARGUS_LISTEN_ADDR` | `:7100` | Address the server binds |
| `ARGUS_CLICKHOUSE_ADDR` | `localhost:9000` | ClickHouse native protocol address |
| `ARGUS_CLICKHOUSE_USER` | `default` | |
| `ARGUS_CLICKHOUSE_PASSWORD` | empty | |
| `ARGUS_CLICKHOUSE_DATABASE` | `argus` | Base database; builds are `<name>_build_<id>` |
| `ARGUS_BUILD_RETENTION` | `3` | Published builds kept |
| `ARGUS_OPEN_BUILD_TTL` | `72h` | Age at which an unpublished build is dropped |
| `ARGUS_SHUTDOWN_TIMEOUT` | `30s` | Grace period for in-flight requests |
| `ARGUS_LOG_LEVEL` | `info` | |

Business thresholds are not configuration. They arrive with each build step.

## Running

From `src/backend`, with `ARGUS_AUTH_TOKEN` and `ARGUS_CLICKHOUSE_PASSWORD`
set in `.env`:

```bash
docker compose --profile argus up -d clickhouse argus
```

To have the API use it, set `ARGUS_URL=http://argus:7100` and the same token.
From then on every contract and tender saved to PostgreSQL is also sent to
Argus, and the nightly pipeline gains a `build_argus` step that computes and
publishes a build. Reads move to Argus per module through
`ARGUS_READ_MODULES`; route a module only after Argus holds the full history.

### Importing existing history

The mirror covers only what is saved after `ARGUS_URL` is set.
[`scripts/argus/backfill_from_postgres.sql`](../../scripts/argus/backfill_from_postgres.sql)
copies the contracts, plans, acts, payments, companies, and tender
participants PostgreSQL already holds, streaming each table through
ClickHouse's `postgresql()` function. Turn the mirror on first, then run the
script once; its header has the command. It is safe to run while the mirror
is active and safe to repeat.

## Development

Run from the repository root:

```bash
just backend-generate   # includes the Argus contract
just backend-lint
just backend-test       # includes Argus; integration tests need Docker
just backend-build      # builds bin/adalqarau-argus with the other binaries
```

Integration tests start ClickHouse in a container. Set
`ARGUS_TEST_CLICKHOUSE_ADDR` to use a running server instead, with user
`argus` and password `argus-test`. `go test -short ./...` skips them.

## Capacity

Argus keeps itself inside a memory budget: the ClickHouse container gets
`CLICKHOUSE_MEMORY_LIMIT` (4 GiB by default) and every build step is checked
against it. The budget is a choice, not a limit of the host. It keeps one
heavy step from starving everything else on the machine, and it is the number
to raise deliberately when a step needs more. On synthetic data at production
cardinality (15.4M contracts with 20% history, 31M planned items) with the
default budget:

| Operation | Time | Peak memory |
| --- | --- | --- |
| Snapshot step, contracts | 11 s | 1.7 GiB |
| Snapshot step, planned items | 7 s | 1.4 GiB |
| Super-dumping step, 569k rows | 0.9 s | 0.5 GiB |
| List with filters and sort over 569k rows | about 10 ms | — |
| Joint-bidder pairs, 191M candidates in 143 year-month batches | 11 s in total | 0.4 GiB |

The last row is a feasibility check for an indicator that is not ported yet.
These are measurements on generated data, not on production data.

On the real 2025 slice (1.79M contracts, 3.5M planned items, 3.4M payments,
3.5M tender participants) the import from PostgreSQL takes 26 s, the snapshot
step 12 s with a 0.7 GiB peak, and the super-dumping step 0.2 s. Real planned
items are about nine times wider than the generated ones, which is why the
snapshot copies run with two threads and small blocks.

### Multiples of the slice

`scripts/argus/scale_multiply.sh` fills a base database with K copies of the
2025 slice, each moved to its own identifiers and shifted back in time (see
the header of `scale_multiply.sql`). On a server with the 4 GiB budget and
the production server configuration, measured in October 2026:

| Data | Build | Slowest step | Highest statement peak |
| --- | --- | --- | --- |
| K = 1: 1.8M contracts, 3.5M planned items | about 1 min | joint bidders, 10 s | 0.83 GiB (snapshot, planned items) |
| K = 10: 17.9M contracts, 35M planned items, 34M payments, 35M participants | about 18 min | snapshot, 5.4 min | 1.07 GiB (multi-supplier windows, before the change below) |
| K = 24 without planned items beyond the first copy: 43M contracts, 82M payments, 83M participants | — | joint bidders, 8.1 min; snapshot 3.3 to 3.9 min | 1.0 GiB (snapshot, payments) |

`SCALE_PLAN_COPIES` limits planned items to the first copies, for steps that
do not read them. Identical copies make months that share a year far denser
in co-bidding than growth would: at K = 24 a month holds three copies of the
same suppliers bidding together, and its triples of joint bidders grow from
39 thousand to 2 million.

Before these numbers, the snapshot and seven indicator steps failed or came
within reach of the budget at K = 10. What keeps memory flat now:

- Statements that hold something per contract (an IN set, the right side of
  a hash join, a GROUP BY over contracts) run one range of about two million
  contracts at a time (`chdb.BatchSize`): the snapshot copies, and module
  statements that name `@contract_from` and `@contract_to` (see `Module.SQL`).
- Tables stored by contract are joined with `full_sorting_merge`, which
  reads both sides in order instead of building a hash table.
- Aggregations over a table stored by their key run in order with small
  output blocks (`optimize_aggregation_in_order`,
  `aggregation_in_order_max_block_bytes`). Give such settings at the end of
  the statement: inside an IN subquery they are not applied. Reading in order
  handles each part of the table in a stream of its own, so a table written
  in many inserts is merged into one part (`OPTIMIZE ... FINAL`) before it is
  read that way; with 66 parts, the multi-supplier windows needed more than
  1.7 GiB instead of 0.3 GiB.
- Joint bidders finds the periods of contracts one contract range at a time,
  and cuts the rest of its work by hash wherever it would follow the density
  of the data: the twelve-month collusion window in 16 parts, each year-month in
  parts of about 100 thousand tenders for members and pairs, and the triples
  of a month in parts of about 100 thousand candidate triples, which it counts
  first, because triples grow much faster than tenders.

Measured before and after these changes, on the same builds (peak of the
highest statement of the step, and the step's time):

| Step | Data | Before | After |
| --- | --- | --- | --- |
| Joint bidders | K = 24 | failed in 2024-01 at 1.5 GiB (triples), 2.6 min in; before that 1.42 GiB (collusion membership) and 1.05 GiB (collusion families, planned items of one copy) | 0.55 GiB (triples, 527 parts), 8.1 min |
| Contract sum increase | K = 24 | 0.82 GiB, 7 s | 0.16 GiB in 22 ranges, 16 s |
| Multi-supplier fragmentation | K = 10 | 1.07 GiB (windows), 58 s | 0.48 GiB (windows, per range), 80 s |

Every statement of the three steps stayed below 0.6 GiB after the change.
Results were identical row for row: on the slice for all three, and on the
K = 24 and K = 10 builds for contract sum increase and multi-supplier
fragmentation (joint bidders could not finish there before).

Reasoned, not measured: per-range and per-part peaks no longer grow with the
history. The collusion window's parts grow with yearly volume (0.14 GiB per
part at three times today's), so 16 parts cover about ten times today's
volume. The multi-supplier members statement (0.41 GiB at K = 10) and its
final aggregation (0.3 GiB) still read the whole member table once, and were
not measured beyond K = 10.

Reads of a published K = 10 build: the backend's read test takes 4 ms at the
median and 86 ms at the 95th percentile per query; a filtered, sorted list
page over 6.1M anomalous prices takes 0.2 to 1 s, because list tables are
stored by contract, not by region or by the sort column.

## Checking against real data

`scripts/argus/slice_fetch.sh <year>` exports one financial year from the production
PostgreSQL over `ssh aq` in a single read-only snapshot, into
`.local-data/slice-<year>/` (ignored by Git). `scripts/argus/slice_load.sh <year>`
loads it into a local PostgreSQL that has the backend schema. From there the
PostgreSQL computation, the import script, and an Argus build run on the same
rows and can be compared row by row; the slice also carries the indicator rows
production computed.

A one-year slice is complete for contract-level indicators. It is not enough
for indicators that compare across years.

For super dumping on the 2025 slice, PostgreSQL and Argus agree on all 6,548
contracts and on every value.
