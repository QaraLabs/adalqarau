# The analytics service

The analytics service is the data service of [AdalQarau](../../../../README.md). It is the only
process that talks to ClickHouse. It stores the procurement facts the API
fetches, computes indicators from them, and serves the results.

The API keeps PostgreSQL for users, access, configuration, jobs, and exports,
and calls the analytics service over Connect (gRPC-compatible). The analytics service never sees a user: the
API authenticates people and passes the regions they may read with every
query.

| Concern | API | Analytics service |
| --- | --- | --- |
| Fetching from the procurement source, retries, schedules | owns | — |
| Users, roles, regions, business thresholds | owns | receives per call |
| Procurement facts and their history | — | owns |
| What an indicator computes and how it is stored | — | owns |
| When a build runs and with which thresholds | owns | — |

The analytics service ingests contracts, tender participants, reference prices, the register
of unreliable suppliers, and the open tenders, and computes and serves every
indicator, listed in `internal/analytics/modules`. The `facts` module declares the
facts readers ask for directly, so a page's contracts, company cards, and
registers are read like an indicator and are as of the published build.

## How data moves

1. **Ingest.** The API sends each contract as a whole snapshot: the contract,
   its plans, acts, payments, and company cards. Landing tables are
   append-only. A contract's current state is its snapshot with the greatest
   source modification time, and its children are the rows of that snapshot,
   so nothing is ever updated or deleted. Sending the same snapshot again
   stores nothing. The source offers the register and the open tenders only
   as a whole, so each synchronization is a generation: its pages are stored,
   and it counts once its last page has marked it complete. An entry missing
   from the latest complete generation has been removed.
2. **Build.** A build is a ClickHouse database of its own. Its first step
   freezes the current state of every fact table; every later step computes
   one indicator from the frozen copy. Steps replace their output, so a step
   can be retried. A deleted contract keeps its row, but its plans, acts, and
   payments are not frozen, whatever its last snapshot still carried. The
   frozen planned items carry `as_signed`, the one definition of an item that
   is evidence of what a contract was signed for: the source marks the items
   of a contract as deleted when it is amended or terminated. A step that
   reads the items of original contracts filters on that column and not on
   `is_active` and `is_deleted`; the definition is in
   `snapshot/sql/02_contract_plans.sql`.
3. **Publish.** Publishing changes which build queries resolve. A build
   readers are using is never modified, so a reader sees one consistent night
   of data, and ingestion can continue while a build is computed. Old builds
   are dropped beyond `ANALYTICS_BUILD_RETENTION`. A published build outlives
   the release that computed it; see [Releases and builds](#releases-and-builds).
4. **Query.** A caller names a table and columns a module has declared and
   combines conditions from a fixed set of operators. It never sends SQL.
   A read can also group rows and compute sums, maxima, and distinct counts
   per group, for numbers that depend on the caller's regions. Every query
   carries a scope and reads the published build. Responses name
   the build they were read from, which pins the data snapshot behind a
   result.

## Layout

The analytics service lives in the backend module as its own process. Paths are relative to
`src/backend`:

```text
proto/analytics/v1/                   The contract between the API and the analytics service.
cmd/analytics/                        Process entry point (binary adalqarau-analytics).
internal/bootstrap/analyticsservice/  Configuration, composition, and lifecycle.
internal/analytics/chdb/              ClickHouse connection and base-database schema.
internal/analytics/ingest/            Writes snapshots to the landing tables.
internal/analytics/build/             Build registry: start, run step, publish, retention.
internal/analytics/snapshot/          The step that freezes facts.
internal/analytics/module/            What an indicator contributes: a step and declared tables.
internal/analytics/indicators/<name>/ One package per indicator: SQL and its Module.
internal/analytics/projections/<name>/ Projections computed from facts or indicators.
internal/analytics/modules/           The list of every module, in dependency order.
internal/analytics/query/             Reads declared tables: scope, conditions, order, paging.
internal/analytics/modtest/           Runs modules on fixtures.
internal/analytics/chtest/            ClickHouse server for tests.
internal/analytics/rpc/               Connect handlers and protobuf mapping.
clickhouse/                           Server configuration for the ClickHouse container.
scripts/analytics/                    Scripts that fill a base database at a multiple of real volume.
```

An indicator is a module: a package with a `step.sql` and a `Module` value
that names its parameters and declares the tables readers get. Adding one
means adding that package and one line in `internal/analytics/modules`. The build
service runs its step and the read service serves its tables without further
wiring; the contract does not change.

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
- **A search tells only of what the caller may see.** A row can be read by one
  region and still list contracts of others. Such a table declares its
  `Members`, and a condition of a restricted caller on a list holds only when a
  contract in its regions meets it. Counts derived from the lists follow the
  same rule.
- **No SQL from callers.** Identifiers come from module declarations and
  values are bound as parameters.
- **Schema files are forward-only.** A released file in
  `internal/analytics/chdb/schema` is never edited.
- **Money is exact.** Amounts are `Decimal(18, 2)` and thresholds are compared
  without floating point. With floats, a contract exactly 20% below its plan
  computes as 19.999999999999996% and is missed; that happened to 305 of
  6,548 real contracts before the columns were changed.
- **Risk output is a signal for review**, not a finding.

## Releases and builds

A deploy changes the code and not the published build, so for a while readers
of one release meet tables computed by another. This holds after a deploy and
after a rollback.

- **A build is outdated** when it lacks a table or a column a module of the
  running release declares. The service compares its declarations with
  `system.columns`, so there is no layout version to maintain, and builds
  published before this rule are recognized too.
- **Reads that need the missing column fail with a reason of their own**
  (`analytics_outdated`), and the interface says that the data is being
  recalculated. All other reads keep working. Exports wait for the next build
  for up to four hours.
- **The API replaces an outdated build by itself.** `monitor_operations`
  starts `build_analytics` within ten minutes of the start, once per start.
- **A build belongs to one revision.** Its identifier carries the commit, so
  the build a deploy interrupted is started anew and never finished with
  tables of two releases.

Two rules follow for a change of a step:

- a column whose type or meaning changes gets a new name, because a read cannot
  see that an old column means something else;
- a column that the previous release reads is kept for one release, so that a
  rollback can read the build of the newer release at once.

## Configuration

| Variable | Default | Purpose |
| --- | --- | --- |
| `ANALYTICS_AUTH_TOKEN` | required | Shared secret the API presents; at least 32 characters |
| `ANALYTICS_LISTEN_ADDR` | `:7100` | Address the server binds |
| `ANALYTICS_CLICKHOUSE_ADDR` | `localhost:9000` | ClickHouse native protocol address |
| `ANALYTICS_CLICKHOUSE_USER` | `default` | |
| `ANALYTICS_CLICKHOUSE_PASSWORD` | empty | |
| `ANALYTICS_CLICKHOUSE_DATABASE` | `procurement` | Base database; builds are `<name>_build_<id>` |
| `ANALYTICS_BUILD_RETENTION` | `3` | Published builds kept |
| `ANALYTICS_OPEN_BUILD_TTL` | `72h` | Age at which an unpublished build is dropped |
| `ANALYTICS_SHUTDOWN_TIMEOUT` | `30s` | Grace period for in-flight requests |
| `ANALYTICS_LOG_LEVEL` | `info` | |

Business thresholds are not configuration. They arrive with each build step.

## Running

From `src/backend`, with `ANALYTICS_AUTH_TOKEN` and `ANALYTICS_CLICKHOUSE_PASSWORD`
set in `.env`:

```bash
docker compose up -d clickhouse analytics
```

The API requires it and reaches it at `ANALYTICS_URL`, `http://analytics:7100` by
default, with the same token.
Every fact the API fetches is sent to the analytics service, and the nightly pipeline's
`build_analytics` step computes and publishes a build.

## Development

Run from the repository root:

```bash
pnpm backend:generate   # includes the analytics contract
pnpm backend:lint
pnpm backend:test       # includes the analytics service; integration tests need Docker
pnpm backend:build      # builds bin/adalqarau-analytics with the other binaries
```

Integration tests start ClickHouse in a container. Set
`ANALYTICS_TEST_CLICKHOUSE_ADDR` to use a running server instead, with user
`procurement` and password `procurement-test`. `go test -short ./...` skips them.

## Capacity

The analytics service works inside a memory budget: the ClickHouse container gets
`CLICKHOUSE_MEMORY_LIMIT` (4 GiB in the local compose file, 3 GiB in
`infra/docker-compose.yml`), the server caps itself at 80% of it, and a new
build step is measured against it by hand; nothing checks a step at run time. The budget
is a choice, not a limit of the host. It keeps one heavy step from starving
everything else on the machine, and it is the number to raise deliberately
when a step needs more. On synthetic data at production cardinality (15.4M
contracts with 20% history, 31M planned items) with a 4 GiB budget:

| Operation | Time | Peak memory |
| --- | --- | --- |
| Snapshot step, contracts | 11 s | 1.7 GiB |
| Snapshot step, planned items | 7 s | 1.4 GiB |
| Super-dumping step, 569k rows | 0.9 s | 0.5 GiB |
| List with filters and sort over 569k rows | about 10 ms | — |
| Joint-bidder pairs, 191M candidates in 143 year-month batches | 11 s in total | 0.4 GiB |

The last row was a feasibility check made before joint bidders moved here.
These are measurements on generated data, not on production data.

On the real 2025 slice (1.79M contracts, 3.5M planned items, 3.4M payments,
3.5M tender participants) the import from PostgreSQL, by scripts since
removed, took 26 s, the snapshot step 12 s with a 0.7 GiB peak, and the
super-dumping step 0.2 s. Real planned items are about nine times wider than
the generated ones, which is why the snapshot copies run with two threads and
small blocks.

### Multiples of the slice

`scripts/analytics/scale_multiply.sh` fills a base database with K copies of the
2025 slice, read from a source server that already holds it, each moved to its
own identifiers and shifted back in time (see the header of
`scale_multiply.sql`). On a server with the 4 GiB budget and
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
stored by contract, not by region or by the sort column. The 6.1M rows come
from the rule of that time, which selected most items; the current rule selects
a small share of them.
