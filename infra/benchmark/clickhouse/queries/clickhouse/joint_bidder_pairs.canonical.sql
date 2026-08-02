SELECT participant_bin_1, participant_bin_2, toString(joint_tender_count)
FROM joint_bidder_pairs_result
ORDER BY participant_bin_1, participant_bin_2;
