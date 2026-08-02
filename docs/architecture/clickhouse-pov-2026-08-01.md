# ClickHouse PoV — 2026-08-01

## Result

The production-sized read proof of value passed for four target workloads, but
the full adoption gate remains open. No production reads or storage were
changed. Market stats, company counts, anomalous lists, and ordered exports were
materially faster with byte-identical output; participant distribution improved
only modestly, and joint-bidder generation exceeded the ClickHouse memory
reserve.

## Environment

- ClickHouse `25.8.28.1` (`clickhouse/clickhouse-server:25.8-alpine`)
- Disposable container: `adalqarau-clickhouse-pov-20260801`
- Limits: 2 CPUs, 3 GiB memory, no network, anonymous data volume
- Host available for the test: 16 CPUs, 13 GiB memory, 1.6 TiB free disk

The container was created with:

```bash
docker run -d \
  --name adalqarau-clickhouse-pov-20260801 \
  --network none \
  --cpus 2 \
  --memory 3g \
  --memory-swap 3g \
  --pids-limit 1024 \
  --security-opt no-new-privileges \
  clickhouse/clickhouse-server:25.8-alpine
```

## Synthetic dataset

Two `MergeTree` tables were generated with `numbers()`:

- 3,629,932 contract-shaped rows ordered by `(year, region, id)`;
- 16,328,260 participant-shaped rows ordered by
  `(tender_id, supplier_bin)`.

Contract values deterministically varied year, month, 20 regions, 8 trade
methods, customer/supplier BINs, amount, and risk score. Participant values
deterministically varied tender and supplier BIN. This reproduces row-count
scale, not production distributions or compression.

| Operation | Time |
| --- | ---: |
| Insert contracts | 3.359 s |
| Insert participants | 2.656 s |
| Market totals by year and region | 0.126 s |
| Tender distribution by participant count | 1.163 s |
| Risk counts by supplier | 0.383 s |
| Filtered count | 0.013 s |
| Filtered ordered list | 0.041 s |
| CSV export, 1,000,000 rows | 1.294 s |
| Joint-bidder pair aggregation | 28.894 s |

The export was 84,209,010 bytes. Active parts occupied 82.46 MiB for
contracts and 149.52 MiB for participants.

## Integrity and lifecycle

Before restart, the table counts and deterministic `cityHash64` sums were:

```text
contracts:    3629932  175259668630485021
participants: 16328260 8469321937275207701
```

The values were identical after a container restart. The stopped container
and its volume remain available for inspection:

```bash
docker start adalqarau-clickhouse-pov-20260801
docker exec adalqarau-clickhouse-pov-20260801 clickhouse-client \
  --query "SELECT database, table, sum(rows) FROM system.parts WHERE database = 'pov' AND active GROUP BY database, table"
```

After validating the exact container name, remove only this disposable PoV:

```bash
docker inspect adalqarau-clickhouse-pov-20260801 --format '{{.Name}} {{.Config.Image}} {{.HostConfig.NetworkMode}}'
docker rm -v adalqarau-clickhouse-pov-20260801
```

## Production-sized comparison

The benchmark used a protected 7.3 GiB pseudonymized snapshot extracted from a
verified local PostgreSQL 18 restore. It contained 15,425,267 contracts,
31,307,457 plans, 30,355,826 tender participants, 17,923,591 published
indicator-company signals, and 4,421,711 published anomalous-price rows. A
single repeatable-read transaction generated 397,807 deterministic BIN
pseudonyms; auth, users, workflow, contacts, addresses, and free descriptions
were excluded.

Both databases ran with 4 CPUs, 4 GiB memory, no swap, and loopback-only ports.
The runner used one restart-cold candidate and 20 warm samples for read
workloads. Times are wall-clock milliseconds, including client formatting and
transfer. Canonical output was byte-identical for all five read workloads.

| Workload | PostgreSQL p50 / p95 | ClickHouse p50 / p95 | p50 speedup |
| --- | ---: | ---: | ---: |
| Market stats | 59,868 / 69,417 | 664 / 1,003 | 90.16× |
| Participant distribution | 6,658 / 6,688 | 4,775 / 5,037 | 1.39× |
| Company indicator counts | 4,187 / 4,281 | 1,081 / 1,134 | 3.87× |
| Anomalous list/count | 2,808 / 2,874 | 268 / 287 | 10.48× |
| Ordered export, 1M rows | 3,969 / 4,202 | 663 / 869 | 5.99× |

The comparable read tables occupied 12.95 GB in PostgreSQL including indexes
and 2.06 GB compressed in ClickHouse. The joint-bidder stretch-case took
1,077,595 ms cold and 1,090,957 ms warm in PostgreSQL and produced at least
73 GiB of temporary I/O in one cold run. ClickHouse exceeded its 4 GiB
container reserve during aggregation; grace-hash join, external group-by, and a
disk-backed membership staging attempt did not complete within the same limit.

The result proves value for selected read modules, but does not yet authorize
production routing. Before moving one module, implement and verify immutable
`generation_id` loading, partition hashes, repeat/out-of-order replay,
kill/restart continuation, API p95, and PostgreSQL rollback routing. Treat
joint-bidder generation as a separate design problem rather than a prerequisite
for the first read-module pilot.

The reproducible local harness for this gate lives in
[`infra/benchmark/clickhouse`](../../infra/benchmark/clickhouse/README.md). It
creates no production routing or application dependency. Its extractor uses one
read-only repeatable-read PostgreSQL snapshot, emits only approved analytical
columns with deterministic BIN pseudonyms, and excludes authentication,
workflow, contact, address, and free-text description data. Production
extraction is an explicit operator action and is never run by repository tests.
