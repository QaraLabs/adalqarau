-- One part of a period: the year @batch_year and month @batch_month. Every
-- statement reads and writes only that period; triples.sql then finds its
-- triples. A dense period does not fit in memory at once, so it is cut into
-- @part_count parts by hash, and each statement runs once per part, from part
-- 0 to @part_count - 1, before the next statement starts. A tender belongs to
-- one part, a supplier's total to the part of the supplier, and a pair to the
-- part of its first supplier, so every row is computed whole in exactly one
-- part.

-- Members of the period's tenders. A tender with more than 200 distinct
-- suppliers is left out of the indicator altogether: it would add up to
-- 19 900 pairs each, and an application list that long says nothing about
-- who bids together.
INSERT INTO ${build}.joint_bidders_tenders
SELECT
    toUInt16(@batch_year) AS year,
    toUInt8(@batch_month) AS month,
    c.trd_buy_id,
    p.members,
    c.regions,
    c.tender_region_id,
    c.trade_methods,
    c.tender_numbers
FROM (
    SELECT
        trd_buy_id,
        -- sumMap returns the regions in ascending order with their counts, so
        -- the first greatest count belongs to the lowest region.
        sumMap([region_id], [toUInt32(1)]) AS histogram,
        histogram.1 AS regions,
        regions[indexOf(histogram.2, arrayMax(histogram.2))] AS tender_region_id,
        arraySort(groupUniqArray(toString(fakt_trade_name))) AS trade_methods,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS tender_numbers
    FROM ${build}.joint_bidders_contract_months
    WHERE year = @batch_year AND month = @batch_month
      AND cityHash64(trd_buy_id) % toUInt64(@part_count) = toUInt64(@part)
    GROUP BY trd_buy_id
) AS c
INNER JOIN (
    SELECT trd_buy_id, arraySort(groupUniqArray(supplier_bin)) AS members
    FROM ${build}.tender_participants
    WHERE supplier_bin != ''
      AND trd_buy_id IN (
          SELECT trd_buy_id
          FROM ${build}.joint_bidders_contract_months
          WHERE year = @batch_year AND month = @batch_month
            AND cityHash64(trd_buy_id) % toUInt64(@part_count) = toUInt64(@part)
      )
    GROUP BY trd_buy_id
    HAVING length(members) <= 200
) AS p ON p.trd_buy_id = c.trd_buy_id;

INSERT INTO ${build}.joint_bidders_supplier_totals
SELECT toUInt16(@batch_year), toUInt8(@batch_month), bin, toUInt32(count())
FROM ${build}.joint_bidders_tenders
ARRAY JOIN members AS bin
WHERE year = @batch_year AND month = @batch_month
  AND cityHash64(bin) % toUInt64(@part_count) = toUInt64(@part)
GROUP BY bin;

-- Pairs with at least three joint tenders whose share of either supplier's
-- tenders reaches the threshold. Each tender is expanded into its pairs in two
-- steps and small blocks; expanding a block of tenders at once does not fit
-- in memory. The share is rounded half up to one decimal place in integers:
-- round(joint / total * 100, 1) * 10 = floor((joint * 2000 + total) / (total * 2)).
INSERT INTO ${build}.joint_bidders_pair_stats
SELECT
    toUInt16(@batch_year),
    toUInt8(@batch_month),
    p.bin1,
    p.bin2,
    p.joint,
    first.total,
    second.total,
    toUInt32(intDiv(toUInt64(p.joint) * 2000 + first.total, toUInt64(first.total) * 2)) AS permille1,
    toUInt32(intDiv(toUInt64(p.joint) * 2000 + second.total, toUInt64(second.total) * 2)) AS permille2
FROM (
    SELECT bin1, bin2, toUInt32(count()) AS joint
    FROM (
        SELECT members[i] AS bin1, arraySlice(members, i + 1) AS rest
        FROM ${build}.joint_bidders_tenders
        ARRAY JOIN range(1, length(members)) AS i
        WHERE year = @batch_year AND month = @batch_month
          AND cityHash64(members[i]) % toUInt64(@part_count) = toUInt64(@part)
    )
    ARRAY JOIN rest AS bin2
    GROUP BY bin1, bin2
    HAVING joint >= 3
) AS p
INNER JOIN (
    SELECT bin, total FROM ${build}.joint_bidders_supplier_totals
    WHERE year = @batch_year AND month = @batch_month
) AS first ON first.bin = p.bin1
INNER JOIN (
    SELECT bin, total FROM ${build}.joint_bidders_supplier_totals
    WHERE year = @batch_year AND month = @batch_month
) AS second ON second.bin = p.bin2
WHERE greatest(permille1, permille2) >= toDecimal64(@frequent_cobidders_threshold, 4) * 10
SETTINGS max_block_size = 8192;

-- The published pairs, with their evidence: the joint tenders, the region
-- most of them have a contract in (the lowest identifier on a tie; a tender
-- counts once for each region of its contracts), the trade methods and tender
-- numbers readers filter by, and the collusion evidence of the pair if any.
INSERT INTO ${build}.joint_bidders_pairs
WITH names AS (
    SELECT bin, name_ru
    FROM ${build}.companies
    WHERE bin IN (
        SELECT arrayJoin([bin1, bin2])
        FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month
          AND cityHash64(bin1) % toUInt64(@part_count) = toUInt64(@part)
    )
)
SELECT
    toInt64(bitAnd(cityHash64(e.bin1, e.bin2, e.year, e.month), 0x1FFFFFFFFFFFFF)) AS id,
    e.bin1,
    e.bin2,
    ifNull(name1.name_ru, ''),
    ifNull(name2.name_ru, ''),
    e.year,
    e.month,
    e.joint,
    e.total1,
    e.total2,
    e.permille1 / 10,
    e.permille2 / 10,
    greatest(e.permille1, e.permille2) / 10,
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
        s.year AS year,
        s.month AS month,
        s.bin1 AS bin1,
        s.bin2 AS bin2,
        toUInt32(count()) AS joint,
        any(s.total1) AS total1,
        any(s.total2) AS total2,
        any(s.permille1) AS permille1,
        any(s.permille2) AS permille2,
        sumMap(t.regions, arrayMap(region -> toUInt32(1), t.regions)) AS histogram,
        (histogram.1)[indexOf(histogram.2, arrayMax(histogram.2))] AS region_id,
        arraySort(groupArray(t.trd_buy_id)) AS tender_ids,
        arraySort(groupUniqArrayArray(t.tender_numbers)) AS tender_numbers,
        arraySort(groupUniqArrayArray(t.trade_methods)) AS trade_methods
    FROM (
        SELECT trd_buy_id, members, regions, tender_numbers, trade_methods, bin
        FROM ${build}.joint_bidders_tenders
        ARRAY JOIN members AS bin
        WHERE year = @batch_year AND month = @batch_month AND length(members) >= 2
          AND cityHash64(bin) % toUInt64(@part_count) = toUInt64(@part)
    ) AS t
    INNER JOIN (
        SELECT * FROM ${build}.joint_bidders_pair_stats
        WHERE year = @batch_year AND month = @batch_month
          AND cityHash64(bin1) % toUInt64(@part_count) = toUInt64(@part)
    ) AS s ON s.bin1 = t.bin
    WHERE has(t.members, s.bin2)
    GROUP BY s.year, s.month, s.bin1, s.bin2
) AS e
LEFT JOIN names AS name1 ON name1.bin = e.bin1
LEFT JOIN names AS name2 ON name2.bin = e.bin2
LEFT JOIN (
    SELECT * FROM ${build}.joint_bidders_collusion WHERE participant_count = 2
) AS k ON k.participant_bin_1 = e.bin1 AND k.participant_bin_2 = e.bin2
SETTINGS join_use_nulls = 1, max_block_size = 8192
