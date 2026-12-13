-- The current snapshot of every contract: the one with the greatest
-- (last_update_date, ingested_at).
--
-- Contracts are copied one range of identifiers at a time. Choosing the
-- current snapshots builds a set of (id, snapshot_hash), and that set grows
-- with the number of contracts; a range keeps it to the size of one batch
-- (see snapshot.go). Aggregating in primary-key order keeps the choice itself
-- flat regardless of how much history the landing table holds.
CREATE OR REPLACE TABLE ${build}.contracts
ENGINE = MergeTree
ORDER BY id
EMPTY AS
SELECT * EXCEPT (ingested_at)
FROM ${base}.contract_snapshots;

-- Lightweight minmax skipping indexes accelerate per-year, amendment-root,
-- tender, and collusion-window scans on contracts while keeping ORDER BY id
-- intact for full_sorting_merge joins and contract-range batching.
ALTER TABLE ${build}.contracts
    ADD INDEX idx_fin_year fin_year TYPE minmax GRANULARITY 1,
    ADD INDEX idx_root_id root_id TYPE minmax GRANULARITY 1,
    ADD INDEX idx_trd_buy_id trd_buy_id TYPE minmax GRANULARITY 1,
    ADD INDEX idx_crdate crdate TYPE minmax GRANULARITY 1;

INSERT INTO ${build}.contracts
SELECT * EXCEPT (ingested_at)
FROM ${base}.contract_snapshots FINAL
WHERE id BETWEEN @contract_from AND @contract_to
  AND (id, snapshot_hash) IN (
      SELECT id, argMax(snapshot_hash, (last_update_date, ingested_at))
      FROM ${base}.contract_snapshots
      WHERE id BETWEEN @contract_from AND @contract_to
      GROUP BY id
  )
-- Contract rows carry addresses and names; see 02_contract_plans.sql. The
-- setting for aggregation in order has to be given here: inside the IN
-- subquery it is not applied.
SETTINGS optimize_aggregation_in_order = 1, max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;
