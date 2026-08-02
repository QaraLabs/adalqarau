WITH tender_counts AS (
    SELECT trd_buy_id, count(DISTINCT supplier_bin) AS participant_count
    FROM benchmark.tender_participants
    GROUP BY trd_buy_id
)
SELECT participant_count::text, count(*)::text
FROM tender_counts
GROUP BY participant_count
ORDER BY tender_counts.participant_count;
