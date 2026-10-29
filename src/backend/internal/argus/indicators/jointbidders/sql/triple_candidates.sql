-- How many groups the inner aggregation of triples.sql holds for the year
-- @batch_year and month @batch_month: the distinct triples found from each
-- anchor, approximately. It is counted with the same expansion as there, but
-- without keeping anything per triple.
WITH
    toDecimal64(@frequent_cobidders_threshold, 4) * 10 AS threshold,
    edges AS (
        SELECT bin1 AS anchor, bin2 AS neighbor
        FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month AND permille1 >= threshold
        UNION ALL
        SELECT bin2 AS anchor, bin1 AS neighbor
        FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month AND permille2 >= threshold
    )
SELECT uniq(anchor, neighbor1, neighbor2)
FROM (
    SELECT anchor, present[i] AS neighbor1, arraySlice(present, i + 1) AS rest
    FROM (
        SELECT t.bin AS anchor, arraySort(arrayIntersect(t.members, a.neighbors)) AS present
        FROM (
            SELECT members, bin
            FROM ${build}.joint_bidders_tenders
            ARRAY JOIN members AS bin
            WHERE year = @batch_year AND month = @batch_month AND length(members) >= 3
        ) AS t
        INNER JOIN (
            SELECT anchor, groupArray(neighbor) AS neighbors
            FROM edges
            GROUP BY anchor
            HAVING length(neighbors) >= 2
        ) AS a ON a.anchor = t.bin
        WHERE length(present) >= 2
    )
    ARRAY JOIN range(1, length(present)) AS i
)
ARRAY JOIN rest AS neighbor2
SETTINGS max_block_size = 8192
