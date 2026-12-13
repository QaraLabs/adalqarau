-- The register as of its latest complete synchronization. An entry belongs to
-- the regions where its company has a contract: a caller restricted to some
-- regions sees only entries of companies it can otherwise see.
CREATE OR REPLACE TABLE ${build}.rnu_entries
ENGINE = MergeTree
ORDER BY (supplier_bin, source_entry_id)
AS
SELECT
    entry.* EXCEPT (generation, ingested_at),
    company_regions.regions AS regions
FROM ${base}.rnu_entry_snapshots AS entry FINAL
LEFT JOIN (
    SELECT bin, groupUniqArray(region) AS regions
    FROM (
        SELECT customer_bin AS bin, toInt64(region_id) AS region
        FROM ${build}.contracts
        WHERE NOT deleted
        UNION ALL
        SELECT supplier_bin AS bin, toInt64(region_id) AS region
        FROM ${build}.contracts
        WHERE NOT deleted
    )
    WHERE bin IN (
        SELECT supplier_bin
        FROM ${base}.rnu_entry_snapshots
        WHERE generation = (SELECT max(generation) FROM ${base}.rnu_generations)
    )
    GROUP BY bin
) AS company_regions ON company_regions.bin = entry.supplier_bin
WHERE entry.generation = (SELECT max(generation) FROM ${base}.rnu_generations)
