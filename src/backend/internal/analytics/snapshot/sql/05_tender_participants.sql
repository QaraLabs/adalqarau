-- A tender's current participants belong to its most recently ingested
-- snapshot. A tender whose latest snapshot is empty contributes no rows.
-- Tenders are copied one range of identifiers at a time, for the same reason
-- as contracts.
CREATE OR REPLACE TABLE ${build}.tender_participants
ENGINE = MergeTree
ORDER BY (trd_buy_id, ordinal)
EMPTY AS
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.tender_participant_snapshots;

INSERT INTO ${build}.tender_participants
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.tender_participant_snapshots FINAL
WHERE trd_buy_id BETWEEN @tender_from AND @tender_to
  AND (trd_buy_id, snapshot_hash) IN (
      SELECT trd_buy_id, argMax(snapshot_hash, ingested_at)
      FROM ${base}.tender_snapshots
      WHERE trd_buy_id BETWEEN @tender_from AND @tender_to
      GROUP BY trd_buy_id
  )
SETTINGS optimize_aggregation_in_order = 1;
