-- The build registry. Rows are versioned instead of updated: the row with the
-- greatest version is the current state, so readers use FINAL. Both tables
-- stay tiny (a few rows per night).

CREATE TABLE builds (
    build_id String,
    status Enum8('open' = 1, 'published' = 2, 'dropped' = 3),
    created_at DateTime64(3, 'UTC'),
    published_at Nullable(DateTime64(3, 'UTC')),
    version UInt64
) ENGINE = ReplacingMergeTree(version)
ORDER BY build_id;

CREATE TABLE build_steps (
    build_id String,
    step LowCardinality(String),
    status Enum8('running' = 1, 'succeeded' = 2, 'failed' = 3),
    rows UInt64,
    started_at DateTime64(3, 'UTC'),
    finished_at Nullable(DateTime64(3, 'UTC')),
    error String,
    version UInt64
) ENGINE = ReplacingMergeTree(version)
ORDER BY (build_id, step);
