-- The current acts of contracts that are not deleted; see 02_contract_plans.sql.
CREATE OR REPLACE TABLE ${build}.contract_acts
ENGINE = MergeTree
ORDER BY (contract_id, ordinal)
EMPTY AS
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_act_snapshots;

INSERT INTO ${build}.contract_acts
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_act_snapshots FINAL
WHERE contract_id BETWEEN @contract_from AND @contract_to
  AND (contract_id, snapshot_hash) IN (
      SELECT id, snapshot_hash
      FROM ${build}.contracts
      WHERE id BETWEEN @contract_from AND @contract_to
        AND NOT deleted
  );
