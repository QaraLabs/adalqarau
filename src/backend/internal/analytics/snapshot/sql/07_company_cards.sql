-- Every card the source holds for a BIN, one per source identifier. A company
-- can have several, for example one per registration year, and their contact
-- details may differ. Names are read from `companies`; steps that need every
-- contact detail read this table.
CREATE OR REPLACE TABLE ${build}.company_cards
ENGINE = MergeTree
ORDER BY (bin, pid)
AS
SELECT * EXCEPT (ingested_at)
FROM ${base}.companies FINAL
