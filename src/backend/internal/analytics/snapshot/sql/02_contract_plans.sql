-- The current planned items of every contract, one range of contract
-- identifiers at a time, like the contracts. A deleted contract keeps its row
-- in contracts but has no children: what the source still attaches to it is
-- no longer in force. The landing tables keep it.
--
-- as_signed is the one definition of an item that counts as evidence of what a
-- contract was signed for. An item that is active and not deleted counts. So
-- does an item of a root contract that is deleted or inactive when the
-- contract was changed after it was signed, because the source then marks the
-- items of the original record as deleted. Changed means that the contract
-- has an amendment that is not deleted, or a status that says so:
--
--   450 supplementary agreement created, 455 changed
--   345 awaiting termination, 340 terminated unilaterally, 350 terminated by
--   agreement
--   456 rights transferred, 460 transferred and in force, 462, 463, and 464
--   transferred and then terminated or executed
--
-- On any other contract a deleted item was withdrawn and does not count: the
-- source deletes nothing when a contract is executed (390, 375) or expires
-- (470), and one that was not concluded (330, 461) was never signed. The names
-- are those of the public contract register.
--
-- Versions of one planned item share rootrecord_id. One contract counts one
-- version: the current one, or else the last. The copy an amendment holds is
-- an item of the amendment, so steps that read root contracts never meet it.
-- A step that reads amendments as well must read the current items instead.
CREATE OR REPLACE TABLE ${build}.contract_plans
ENGINE = MergeTree
ORDER BY (contract_id, ordinal)
EMPTY AS
SELECT * EXCEPT (ingested_at, snapshot_hash), CAST(false AS Bool) AS as_signed
FROM ${base}.contract_plan_snapshots;

INSERT INTO ${build}.contract_plans
WITH
    changed AS (
        SELECT id, snapshot_hash
        FROM ${build}.contracts
        WHERE id BETWEEN @contract_from AND @contract_to
          AND id = root_id
          AND parent_id = 0
          AND NOT deleted
          AND (
              ref_contract_status_id IN (340, 345, 350, 450, 455, 456, 460, 462, 463, 464)
              OR id IN (
                  SELECT root_id
                  FROM ${build}.contracts
                  WHERE root_id BETWEEN @contract_from AND @contract_to
                    AND id != root_id
                    AND NOT deleted
              )
          )
    ),
    -- The items of changed contracts, repeated ones taken once as below.
    changed_items AS (
        SELECT contract_id, ordinal, id, rootrecord_id, is_active AND NOT is_deleted AS is_current
        FROM ${base}.contract_plan_snapshots FINAL
        WHERE contract_id BETWEEN @contract_from AND @contract_to
          AND (contract_id, snapshot_hash) IN (SELECT id, snapshot_hash FROM changed)
        ORDER BY contract_id, ordinal DESC
        LIMIT 1 BY contract_id, id, if(id = 0, ordinal, 0)
    ),
    -- The last version of every item that has no current one.
    replaced_items AS (
        SELECT contract_id, argMax(ordinal, (id, ordinal)) AS last_ordinal
        FROM changed_items
        GROUP BY
            contract_id,
            if(rootrecord_id != 0, rootrecord_id, id),
            if(rootrecord_id = 0 AND id = 0, ordinal, 0)
        HAVING NOT max(is_current)
    )
SELECT
    * EXCEPT (ingested_at, snapshot_hash),
    (is_active AND NOT is_deleted)
        OR (contract_id, ordinal) IN (SELECT contract_id, last_ordinal FROM replaced_items) AS as_signed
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
