-- Payments that count: a payment needs a date and a non-zero sum, and a
-- contract that is not deleted (see 02_contract_plans.sql). The source
-- repeats a payment when it resends a contract; the last copy of an
-- identified payment wins, and payments without an identifier are told apart
-- by their date.
CREATE OR REPLACE TABLE ${build}.contract_payments
ENGINE = MergeTree
ORDER BY (contract_id, ordinal)
EMPTY AS
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_payment_snapshots;

INSERT INTO ${build}.contract_payments
SELECT * EXCEPT (ingested_at, snapshot_hash)
FROM ${base}.contract_payment_snapshots FINAL
WHERE contract_id BETWEEN @contract_from AND @contract_to
  AND (contract_id, snapshot_hash) IN (
      SELECT id, snapshot_hash
      FROM ${build}.contracts
      WHERE id BETWEEN @contract_from AND @contract_to
        AND NOT deleted
  )
  AND pay_date IS NOT NULL
  AND pay_sum != 0
ORDER BY contract_id, ordinal DESC
LIMIT 1 BY contract_id, id, if(id = 0, toString(pay_date), '');
