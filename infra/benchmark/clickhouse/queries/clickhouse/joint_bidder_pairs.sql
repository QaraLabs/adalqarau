TRUNCATE TABLE joint_bidder_pairs_result;
INSERT INTO joint_bidder_pairs_result
WITH memberships AS (
    SELECT DISTINCT trd_buy_id, supplier_bin
    FROM tender_participants
    WHERE supplier_bin != ''
)
SELECT left_side.supplier_bin, right_side.supplier_bin, count()
FROM memberships left_side
INNER JOIN memberships right_side ON right_side.trd_buy_id = left_side.trd_buy_id
WHERE right_side.supplier_bin > left_side.supplier_bin
GROUP BY left_side.supplier_bin, right_side.supplier_bin
HAVING count() >= 2;
SELECT toString(count()), toString(ifNull(sum(joint_tender_count), 0))
FROM joint_bidder_pairs_result;
