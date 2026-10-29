-- One card per BIN: the most recently ingested one. Indicators join it for
-- display names, so it must not multiply rows.
CREATE OR REPLACE TABLE ${build}.companies
ENGINE = MergeTree
ORDER BY bin
AS
SELECT * EXCEPT (ingested_at)
FROM ${base}.companies FINAL
ORDER BY bin, ingested_at DESC, pid DESC
LIMIT 1 BY bin
