SELECT participant_bin_1, participant_bin_2, joint_tender_count::text
FROM benchmark.joint_bidder_pairs_result
ORDER BY participant_bin_1, participant_bin_2;
