-- How many tenders had each number of participants, over every tender with
-- participants, whatever its year; a tender with @max_participants or more
-- falls in the last bucket. A tender is direct when any of its contracts, of
-- any year, is direct; a tender without contracts is not. Each tender counts
-- once in the distribution of all tenders and, unless it is direct, once in
-- the distribution without direct procurement.
--
-- Both sides of the join are sorted by tender, so it merges them without a
-- hash table. Only the buckets are grouped.
CREATE OR REPLACE TABLE ${build}.participant_distribution
ENGINE = MergeTree
ORDER BY (exclude_direct_procurement, participant_count)
AS
SELECT
    exclude_direct_procurement,
    participant_count,
    tender_count,
    if(participant_count >= toUInt64(@max_participants),
        toString(toUInt64(@max_participants)) || '+',
        toString(participant_count)) AS label,
    sum(tender_count) OVER (PARTITION BY exclude_direct_procurement) AS total_tenders
FROM (
    SELECT
        arrayJoin(if(d.trd_buy_id = 0, [false, true], [false])) AS exclude_direct_procurement,
        least(t.participant_count, toUInt64(@max_participants)) AS participant_count,
        count() AS tender_count
    FROM ${build}.tender_competition_tenders AS t
    LEFT ANY JOIN ${build}.tender_competition_direct AS d ON d.trd_buy_id = t.trd_buy_id
    GROUP BY exclude_direct_procurement, participant_count
)
SETTINGS join_algorithm = 'full_sorting_merge';
