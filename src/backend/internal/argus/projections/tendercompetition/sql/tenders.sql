-- One batch of tenders: those whose identifier hashes to @bucket of
-- @bucket_count. Counting distinct suppliers holds a set per tender, so a
-- batch holds the tenders of about a fixed number of participants however
-- many there are in all.
INSERT INTO ${build}.tender_competition_tenders
SELECT
    trd_buy_id,
    uniqExact(supplier_bin) AS participant_count
FROM ${build}.tender_participants
WHERE cityHash64(trd_buy_id) % @bucket_count = @bucket
GROUP BY trd_buy_id;
