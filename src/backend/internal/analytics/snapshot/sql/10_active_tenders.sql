-- The tenders as of their synchronizations: each tender's row in the latest
-- complete generation that holds it, unless a later generation covered its
-- publication date and no longer returned it. Every generation repeats every
-- tender, so the rows are chosen from narrow columns first and only the chosen
-- ones are read in full; sorting the wide rows of all generations does not fit
-- in memory.
CREATE OR REPLACE TABLE ${build}.active_tenders
ENGINE = MergeTree
ORDER BY id
AS
SELECT * EXCEPT (ingested_at)
FROM ${base}.active_tender_snapshots FINAL
WHERE (generation, id) IN (
    SELECT latest.latest_generation, latest.id
    FROM (
        SELECT
            id,
            max(generation) AS latest_generation,
            argMax(published_at, generation) AS latest_published_at
        FROM ${base}.active_tender_snapshots FINAL
        WHERE generation IN (SELECT generation FROM ${base}.active_tender_generations)
        GROUP BY id
    ) AS latest
    LEFT JOIN (
        SELECT earlier.generation AS generation, min(later.window_start) AS window_start
        FROM ${base}.active_tender_generations AS earlier FINAL
        CROSS JOIN ${base}.active_tender_generations AS later FINAL
        WHERE later.generation > earlier.generation
        GROUP BY earlier.generation
    ) AS covered ON covered.generation = latest.latest_generation
    WHERE covered.generation = 0 OR latest.latest_published_at < covered.window_start
);

-- The items of those rows, with the region of their tender so that they are
-- scoped like it.
CREATE OR REPLACE TABLE ${build}.active_tender_items
ENGINE = MergeTree
ORDER BY (tender_id, ordinal)
AS
SELECT item.* EXCEPT (generation, ingested_at), tender.customer_region_id AS customer_region_id
FROM ${base}.active_tender_item_snapshots AS item FINAL
INNER JOIN ${build}.active_tenders AS tender
    ON tender.id = item.tender_id AND tender.generation = item.generation
WHERE item.generation IN (SELECT DISTINCT generation FROM ${build}.active_tenders)
