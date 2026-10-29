-- One part of the triples of a period, the year @batch_year and month
-- @batch_month, after batch.sql. Triples are cut into @part_count parts by
-- the hash of their three suppliers as a set, so a triple is computed whole in
-- exactly one part; triple_candidates.sql tells how many parts are needed.
--
-- Triples: three suppliers with at least three joint tenders whose share of
-- the tenders of any of the three reaches the threshold. If the share of one
-- member reaches it, so do that member's shares with each of the other two,
-- so every triple is found from a member (the anchor) and two of its partners
-- in the pairs of batch.sql. A tender counts once for the region most of its
-- contracts are in.
INSERT INTO ${build}.joint_bidders_triples
WITH
    toDecimal64(@frequent_cobidders_threshold, 4) * 10 AS threshold,
    totals AS (
        SELECT bin, total FROM ${build}.joint_bidders_supplier_totals
        WHERE year = @batch_year AND month = @batch_month
    ),
    edges AS (
        SELECT bin1 AS anchor, bin2 AS neighbor
        FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month AND permille1 >= threshold
        UNION ALL
        SELECT bin2 AS anchor, bin1 AS neighbor
        FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month AND permille2 >= threshold
    ),
    names AS (
        SELECT bin, name_ru
        FROM ${build}.companies
        WHERE bin IN (
            SELECT arrayJoin([bin1, bin2])
            FROM ${build}.joint_bidders_pair_stats
            WHERE year = @batch_year AND month = @batch_month
        )
    )
SELECT
    toInt64(bitAnd(cityHash64(e.bin1, e.bin2, e.bin3, toUInt16(@batch_year), toUInt8(@batch_month)), 0x1FFFFFFFFFFFFF)) AS id,
    e.bin1,
    e.bin2,
    e.bin3,
    ifNull(name1.name_ru, ''),
    ifNull(name2.name_ru, ''),
    ifNull(name3.name_ru, ''),
    toUInt16(@batch_year),
    toUInt8(@batch_month),
    e.joint,
    e.total1,
    e.total2,
    e.total3,
    e.permille1 / 10,
    e.permille2 / 10,
    e.permille3 / 10,
    greatest(e.permille1, e.permille2, e.permille3) / 10,
    e.region_id,
    e.tender_ids,
    e.tender_numbers,
    e.trade_methods,
    k.distinct_winner_count,
    k.winner_switch_count,
    k.distinct_customer_count,
    k.single_customer,
    k.market_enstru_family,
    k.market_tender_count,
    k.market_supplier_count
FROM (
    SELECT
        g.bins[1] AS bin1,
        g.bins[2] AS bin2,
        g.bins[3] AS bin3,
        g.joint AS joint,
        g.region_id AS region_id,
        g.tender_ids AS tender_ids,
        g.tender_numbers AS tender_numbers,
        g.trade_methods AS trade_methods,
        first.total AS total1,
        second.total AS total2,
        third.total AS total3,
        toUInt32(intDiv(toUInt64(g.joint) * 2000 + first.total, toUInt64(first.total) * 2)) AS permille1,
        toUInt32(intDiv(toUInt64(g.joint) * 2000 + second.total, toUInt64(second.total) * 2)) AS permille2,
        toUInt32(intDiv(toUInt64(g.joint) * 2000 + third.total, toUInt64(third.total) * 2)) AS permille3
    FROM (
        -- The same triple is found once from each anchor it has, with the
        -- same tenders each time, and always in the same part.
        SELECT
            bins,
            any(joint) AS joint,
            any(region_id) AS region_id,
            any(tender_ids) AS tender_ids,
            any(tender_numbers) AS tender_numbers,
            any(trade_methods) AS trade_methods
        FROM (
            SELECT
                arraySort([anchor, neighbor1, neighbor2]) AS bins,
                toUInt32(count()) AS joint,
                sumMap([tender_region_id], [toUInt32(1)]) AS histogram,
                (histogram.1)[indexOf(histogram.2, arrayMax(histogram.2))] AS region_id,
                arraySort(groupArray(trd_buy_id)) AS tender_ids,
                arraySort(groupUniqArrayArray(tender_numbers)) AS tender_numbers,
                arraySort(groupUniqArrayArray(trade_methods)) AS trade_methods
            FROM (
                SELECT
                    trd_buy_id, tender_region_id, tender_numbers, trade_methods, anchor,
                    present[i] AS neighbor1,
                    arraySlice(present, i + 1) AS rest
                FROM (
                    SELECT
                        t.trd_buy_id AS trd_buy_id,
                        t.tender_region_id AS tender_region_id,
                        t.tender_numbers AS tender_numbers,
                        t.trade_methods AS trade_methods,
                        t.bin AS anchor,
                        arraySort(arrayIntersect(t.members, a.neighbors)) AS present
                    FROM (
                        SELECT trd_buy_id, tender_region_id, tender_numbers, trade_methods, members, bin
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
            WHERE cityHash64(arraySort([anchor, neighbor1, neighbor2])) % toUInt64(@part_count) = toUInt64(@part)
            GROUP BY anchor, neighbor1, neighbor2
            HAVING joint >= 3
        )
        GROUP BY bins
    ) AS g
    INNER JOIN totals AS first ON first.bin = g.bins[1]
    INNER JOIN totals AS second ON second.bin = g.bins[2]
    INNER JOIN totals AS third ON third.bin = g.bins[3]
    WHERE greatest(permille1, permille2, permille3) >= threshold
) AS e
LEFT JOIN names AS name1 ON name1.bin = e.bin1
LEFT JOIN names AS name2 ON name2.bin = e.bin2
LEFT JOIN names AS name3 ON name3.bin = e.bin3
LEFT JOIN (
    SELECT * FROM ${build}.joint_bidders_collusion WHERE participant_count = 3
) AS k ON k.participant_bin_1 = e.bin1 AND k.participant_bin_2 = e.bin2 AND k.participant_bin_3 = e.bin3
SETTINGS join_use_nulls = 1, max_block_size = 8192
