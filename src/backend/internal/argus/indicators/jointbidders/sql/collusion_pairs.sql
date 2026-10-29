-- Pairs of the collusion window: at least five joint tenders that are at least
-- 70% of the tenders of both suppliers. A window holds too many candidate
-- pairs to count at once, so each run counts the pairs whose first supplier
-- falls in one part; a pair is counted whole in exactly one part.
INSERT INTO ${build}.joint_bidders_collusion_pairs
SELECT p.bin1, p.bin2, p.joint, first.total, second.total
FROM (
    SELECT bin1, bin2, toUInt32(count()) AS joint
    FROM (
        SELECT members[i] AS bin1, arraySlice(members, i + 1) AS rest
        FROM ${build}.joint_bidders_collusion_tenders
        ARRAY JOIN range(1, length(members)) AS i
        WHERE cityHash64(members[i]) % toUInt64(@part_count) = toUInt64(@part)
    )
    ARRAY JOIN rest AS bin2
    GROUP BY bin1, bin2
    HAVING joint >= 5
) AS p
INNER JOIN ${build}.joint_bidders_collusion_totals AS first ON first.bin = p.bin1
INNER JOIN ${build}.joint_bidders_collusion_totals AS second ON second.bin = p.bin2
-- joint / total >= 0.70, compared without dividing.
WHERE p.joint * 10 >= first.total * 7
  AND p.joint * 10 >= second.total * 7
SETTINGS max_block_size = 8192
