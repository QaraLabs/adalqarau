-- The review-priority score of each contract across builds. The scoring
-- module appends a row when a build is published and the contract's score,
-- level, or algorithm changed since its latest row, or its latest row is from
-- an earlier calendar month in Kazakhstan, so a contract has at least one row
-- per month. Rows are never updated or deleted.
CREATE TABLE suspicious_contract_score_history (
    contract_id Int64,
    calculated_at DateTime64(3, 'UTC'),
    build_id String,
    region_id UInt16,
    score Int32,
    risk_level LowCardinality(String),
    algorithm_version Int32
) ENGINE = MergeTree
ORDER BY (contract_id, calculated_at);
