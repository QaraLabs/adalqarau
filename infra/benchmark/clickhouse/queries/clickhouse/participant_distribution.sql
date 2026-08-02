WITH tender_counts AS (
    SELECT trd_buy_id, uniqExact(supplier_bin) AS participant_count
    FROM tender_participants
    GROUP BY trd_buy_id
)
SELECT toString(participant_count), toString(count())
FROM tender_counts
GROUP BY participant_count
ORDER BY participant_count;
