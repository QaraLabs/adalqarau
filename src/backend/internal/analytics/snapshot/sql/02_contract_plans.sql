-- The current planned items of every contract, one range of contract
-- identifiers at a time, like the contracts. A deleted contract keeps its row
-- in contracts but has no children: what the source still attaches to it is
-- no longer in force. The landing tables keep it.
CREATE OR REPLACE TABLE ${build}.contract_plans
ENGINE = MergeTree
ORDER BY (contract_id, ordinal)
EMPTY AS
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_plan_snapshots;

INSERT INTO ${build}.contract_plans
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_plan_snapshots FINAL
WHERE contract_id BETWEEN @contract_from AND @contract_to
  AND (contract_id, snapshot_hash) IN (
      SELECT id, snapshot_hash
      FROM ${build}.contracts
      WHERE id BETWEEN @contract_from AND @contract_to
        AND NOT deleted
  )
-- A planned item is identified by (contract, id); if the source repeats one
-- inside a snapshot, its last copy wins. Items without an identifier (id 0)
-- cannot be told to be copies and are told apart by their position. LIMIT BY
-- remembers every key it has seen, which is another reason to copy one range
-- at a time.
ORDER BY contract_id, ordinal DESC
LIMIT 1 BY contract_id, id, if(id = 0, ordinal, 0)
-- Rows here are wide (free-text descriptions), so memory follows the number
-- of threads and the block size, not the table size. Two threads and small
-- blocks keep the copy under 1 GiB on real data, where the defaults took 1.9.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;
