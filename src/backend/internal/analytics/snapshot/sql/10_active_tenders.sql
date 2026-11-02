-- The tenders as of their synchronizations: each tender's row in the latest
-- complete generation that holds it, unless a later generation covered its
-- publication date and no longer returned it.
CREATE OR REPLACE TABLE ${build}.active_tenders
ENGINE = MergeTree
ORDER BY id
AS
SELECT tender.* EXCEPT (ingested_at)
FROM (
    SELECT *
    FROM ${base}.active_tender_snapshots FINAL
    WHERE generation IN (SELECT generation FROM ${base}.active_tender_generations)
    ORDER BY id, generation DESC
    LIMIT 1 BY id
) AS tender
LEFT JOIN (
    SELECT earlier.generation AS generation, min(later.window_start) AS window_start
    FROM ${base}.active_tender_generations AS earlier FINAL
    CROSS JOIN ${base}.active_tender_generations AS later FINAL
    WHERE later.generation > earlier.generation
    GROUP BY earlier.generation
) AS covered ON covered.generation = tender.generation
WHERE covered.generation = 0 OR tender.published_at < covered.window_start;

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
