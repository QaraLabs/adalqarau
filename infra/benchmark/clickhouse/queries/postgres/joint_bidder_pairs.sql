TRUNCATE benchmark.joint_bidder_pairs_result;
INSERT INTO benchmark.joint_bidder_pairs_result (
    participant_bin_1, participant_bin_2, joint_tender_count
)
WITH memberships AS (
    SELECT DISTINCT trd_buy_id, supplier_bin
    FROM benchmark.tender_participants
    WHERE supplier_bin <> ''
)
SELECT left_side.supplier_bin, right_side.supplier_bin, count(*)
FROM memberships left_side
JOIN memberships right_side
  ON right_side.trd_buy_id = left_side.trd_buy_id
 AND right_side.supplier_bin > left_side.supplier_bin
GROUP BY left_side.supplier_bin, right_side.supplier_bin
HAVING count(*) >= 2;
SELECT count(*)::text, COALESCE(sum(joint_tender_count), 0)::text
FROM benchmark.joint_bidder_pairs_result;
