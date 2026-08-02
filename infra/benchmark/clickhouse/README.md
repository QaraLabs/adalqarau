# Local PostgreSQL/ClickHouse benchmark

This harness compares six read-only analytical workloads against one immutable,
sanitized snapshot. It does not add application routing or runtime dependencies.
Never point its schema or load scripts at production databases.

## Safety boundary

- Run PostgreSQL and ClickHouse in fresh local containers dedicated to this test.
- Keep snapshots outside Git in a mode `0700` directory. The extractor contains
  no credentials and must be run from that directory.
- Connect the extractor directly to PostgreSQL in one read-only,
  repeatable-read transaction. Do not use transaction-mode PgBouncer.
- The snapshot excludes users, Authula, workflow, comments, assignments,
  contacts, addresses, and free-text procurement descriptions. BIN equality is
  preserved through a deterministic dense pseudonym generated inside the same
  snapshot transaction. Company names are synthetic.
- This snapshot is not the analyst-workflow backup. The destructive migration
  remains gated on the separate protected archive and restore drill.

## Snapshot

Create a local directory outside the repository and enter it:

```bash
install -d -m 0700 /home/romanv/adalqarau-benchmark/snapshot-YYYYMMDD
cd /home/romanv/adalqarau-benchmark/snapshot-YYYYMMDD
umask 077
```

Retain the verified local restore with `KEEP_RESTORE_CONTAINER=YES` as described
in the archive runbook. Use its printed container name; it has no published
port. Run the extractor inside that container and stream only the approved
snapshot files back to the protected host directory:

```bash
docker exec "$RESTORE_CONTAINER" install -d -m 0700 /benchmark-snapshot
docker exec -i -w /benchmark-snapshot "$RESTORE_CONTAINER" \
  psql -U restore_admin -d daca -X --set=ON_ERROR_STOP=1 \
  < /home/romanv/Projects/adalqarau/infra/benchmark/clickhouse/extract_snapshot.sql
docker exec "$RESTORE_CONTAINER" \
  tar -C /benchmark-snapshot -cf - . | tar --no-same-owner -C "$PWD" -xf -

/home/romanv/Projects/adalqarau/infra/benchmark/clickhouse/manifest.sh create "$PWD"
/home/romanv/Projects/adalqarau/infra/benchmark/clickhouse/manifest.sh verify "$PWD"
```

Do not point the extractor at production or put a source URL or password into
this repository, shell history, manifest, or result files. Repository tests do
not extract production data.

## Fresh local databases

The example limits both engines to two CPUs and 3 GiB. Bind them only to
loopback and use dedicated volumes:

```bash
docker run -d --name adalqarau-benchmark-pg \
  --cpus 2 --memory 3g --memory-swap 3g \
  -e POSTGRES_PASSWORD=benchmark -e POSTGRES_DB=benchmark \
  -p 127.0.0.1:55432:5432 postgres:18-alpine

docker run -d --name adalqarau-benchmark-ch \
  --cpus 2 --memory 3g --memory-swap 3g \
  -e CLICKHOUSE_PASSWORD=benchmark \
  -p 127.0.0.1:59000:9000 \
  clickhouse/clickhouse-server:25.8-alpine
```

Wait for both health checks, then load the exact same CSV files:

```bash
export PG_BENCHMARK_URL='postgresql://postgres:benchmark@127.0.0.1:55432/benchmark'
export CLICKHOUSE_HOST=127.0.0.1
export CLICKHOUSE_PORT=59000
export CLICKHOUSE_PASSWORD=benchmark
```

If `clickhouse-client` is not installed on the host, use the included container
wrapper for loading and smoke checks. Reportable sub-second timings require the
native client because one `docker exec` per sample adds measurable startup
overhead. Then run:

```bash
export CLICKHOUSE_CONTAINER=adalqarau-benchmark-ch
export CLICKHOUSE_CLIENT="$PWD/infra/benchmark/clickhouse/docker-client.sh"
infra/benchmark/clickhouse/load.sh /home/romanv/adalqarau-benchmark/snapshot-YYYYMMDD
```

The wrapper ignores the host-side port and connects to the server inside the
named container. Unset `CLICKHOUSE_CLIENT` before reportable native-client
timings.

The loader verifies SHA-256 first and refuses row-count differences between the
snapshot, PostgreSQL, and ClickHouse. Manifest creation and verification also
reject every unlisted file, directory, or symlink in the snapshot directory.

## Run

Restart both dedicated containers immediately before running if the first
sample must represent a cold-cache candidate. Dropping host caches is not
automated because it requires privileges and affects unrelated workloads.

```bash
infra/benchmark/clickhouse/benchmark.sh /home/romanv/adalqarau-benchmark/results-YYYYMMDD
```

If one engine finished before the other client failed, preserve the completed
files and resume only the missing engine:

```bash
BENCHMARK_APPEND=YES BENCHMARK_DATABASES=clickhouse \
  infra/benchmark/clickhouse/benchmark.sh /home/romanv/adalqarau-benchmark/results-YYYYMMDD
```

Set `BENCHMARK_WORKLOADS='export_1m joint_bidder_pairs'` as well when only
unfinished workloads need resuming.

For each engine and read workload the runner records the first run, then twenty
warm runs, reporting wall-clock cold, p50, and nearest-rank p95 milliseconds.
The offline joint-bidder stretch-case gets one cold and one warm run because a
single production-sized PostgreSQL generation can take many minutes and write
tens of GiB of temporary data; its p50/p95 fields therefore both represent that
one warm sample. The summary records `warm_samples`, writes stable ordered TSV
output, and fails when PostgreSQL and ClickHouse bytes differ. The workloads are:

1. market totals by year and region;
2. tender participant distribution;
3. company indicator counts;
4. filtered anomalous-price count/list;
5. ordered export of one million contracts;
6. joint-bidder pair generation.

Use PostgreSQL `EXPLAIN (ANALYZE, BUFFERS, WAL, FORMAT JSON)` and ClickHouse
`system.query_log` for resource diagnosis after a timing identifies a target;
the runner deliberately does not require privileged cache or monitoring setup.

ClickHouse passes only if canonical outputs and source counts match, replay and
restart tests remain exact, resource reserves hold, and a target heavy workload
is at least twice as fast or removes a measured PostgreSQL temp/WAL limit.

## Immutable anomalous-price generations

The first shadow pilot loads the published anomalous-price read model with the
company names and trade method needed by the common filters. Extract one
consistent read-only snapshot from PostgreSQL:

```bash
PGHOST=127.0.0.1 PGDATABASE=daca PGUSER=restore_reader \
  infra/benchmark/clickhouse/extract-anomalous-generation.sh anomalous-prices.csv
```

The generation UUID is allocated by the PostgreSQL control plane. Load and
validate it in ClickHouse before marking it ready there. Pass the extractor's
SHA-256 to control-plane generation creation first:

```bash
infra/benchmark/clickhouse/load-anomalous-generation.sh load \
  "$GENERATION_ID" anomalous-prices.csv anomalous-prices.manifest.json
infra/benchmark/clickhouse/load-anomalous-generation.sh validate \
  "$GENERATION_ID" anomalous-prices.manifest.json
```

Loading is an atomic partition move. Repeating the same generation is a no-op,
including after a crash between the move and metadata write. Reusing a UUID for
different source bytes or data is rejected. The manifest records source SHA-256,
ClickHouse content hash, and row count as JSON ready for the PostgreSQL control
plane. Application reads must always include
`WHERE generation_id = ...`; activation and rollback remain PostgreSQL control
plane operations. Each year is its own immutable partition.

Production operators use `infra/production/clickhouse-anomalous-generation.sh`
with standard protected libpq (`PGHOST`, `PGDATABASE`, `PGUSER`, `PGPASSWORD`)
and existing ClickHouse client environment. Run
`prepare`, then `load`, then `shadow`; use `activate` only after parity and p95
gates pass. `rollback` immediately returns reads to PostgreSQL.

Run the disposable database integration against an isolated ClickHouse:

```bash
CLICKHOUSE_PASSWORD=benchmark \
  infra/benchmark/clickhouse/test-anomalous-generation.sh
```

## Smoke test

```bash
infra/benchmark/clickhouse/test.sh
```

The smoke test checks shell syntax, the fixed six-query suite, excluded source
tables/fields, and manifest corruption detection. It never opens a database or
network connection.
