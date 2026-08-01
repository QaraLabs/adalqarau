# ClickHouse PoV — 2026-08-01

## Result

The synthetic smoke test passed, but the ClickHouse adoption gate did not.
There was no production-sized sanitized snapshot and no PostgreSQL comparison,
so these results do not justify changing production reads or storage.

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

## Required next gate

Create an access-controlled, sanitized, immutable snapshot of the approved
contract, participant, company/reference, and published indicator columns.
Load the same snapshot into isolated PostgreSQL and ClickHouse instances, then
run the agreed query suite with warm/cold repetitions, output checksums, peak
memory, disk usage, and p95 timings. ClickHouse is eligible only if results
match and at least one target workload is at least 2x faster or removes a
measured PostgreSQL resource limit.
