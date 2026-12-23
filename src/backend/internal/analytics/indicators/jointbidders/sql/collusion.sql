-- Groups of the collusion window: the pairs, and the triples whose three pairs
-- all pass and that themselves have at least five joint tenders making up at
-- least 70% of the tenders of each of the three suppliers.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_groups
ENGINE = MergeTree
ORDER BY (participant_count, bin1, bin2, bin3)
AS
SELECT
    toUInt8(2) AS participant_count,
    s.bin1 AS bin1,
    s.bin2 AS bin2,
    '' AS bin3,
    toUInt32(count()) AS joint,
    any(s.total1) AS total1,
    any(s.total2) AS total2,
    CAST(NULL AS Nullable(UInt32)) AS total3,
    arraySort(groupArray(t.trd_buy_id)) AS tender_ids
FROM (
    SELECT trd_buy_id, members, bin
    FROM ${build}.joint_bidders_collusion_tenders
    ARRAY JOIN members AS bin
    WHERE length(members) >= 2
) AS t
INNER JOIN ${build}.joint_bidders_collusion_pairs AS s ON s.bin1 = t.bin
WHERE has(t.members, s.bin2)
GROUP BY s.bin1, s.bin2
UNION ALL
SELECT
    toUInt8(3) AS participant_count,
    g.bin1 AS bin1,
    g.bin2 AS bin2,
    g.bin3 AS bin3,
    g.joint AS joint,
    first.total AS total1,
    second.total AS total2,
    toNullable(third.total) AS total3,
    g.tender_ids AS tender_ids
FROM (
    SELECT
        k.bin1 AS bin1,
        k.bin2 AS bin2,
        k.bin3 AS bin3,
        toUInt32(count()) AS joint,
        arraySort(groupArray(t.trd_buy_id)) AS tender_ids
    FROM (
        SELECT trd_buy_id, members, bin
        FROM ${build}.joint_bidders_collusion_tenders
        ARRAY JOIN members AS bin
        WHERE length(members) >= 3
    ) AS t
    INNER JOIN (
        -- A triple is a candidate when all three of its pairs pass.
        SELECT bin1, bin2, bin3
        FROM (
            SELECT bin1, neighbors[i] AS bin2, arraySlice(neighbors, i + 1) AS rest
            FROM (
                SELECT bin1, arraySort(groupArray(bin2)) AS neighbors
                FROM ${build}.joint_bidders_collusion_pairs
                GROUP BY bin1
                HAVING length(neighbors) >= 2
            )
            ARRAY JOIN range(1, length(neighbors)) AS i
        )
        ARRAY JOIN rest AS bin3
        WHERE (bin2, bin3) IN (SELECT bin1, bin2 FROM ${build}.joint_bidders_collusion_pairs)
    ) AS k ON k.bin1 = t.bin
    WHERE has(t.members, k.bin2) AND has(t.members, k.bin3)
    GROUP BY k.bin1, k.bin2, k.bin3
    HAVING joint >= 5
) AS g
INNER JOIN ${build}.joint_bidders_collusion_totals AS first ON first.bin = g.bin1
INNER JOIN ${build}.joint_bidders_collusion_totals AS second ON second.bin = g.bin2
INNER JOIN ${build}.joint_bidders_collusion_totals AS third ON third.bin = g.bin3
WHERE g.joint * 10 >= first.total * 7
  AND g.joint * 10 >= second.total * 7
  AND g.joint * 10 >= third.total * 7;

-- One row per group and joint tender, with who of the group won it. A winner
-- is the supplier of a root contract of the tender, of any date. The mask has
-- one bit per member of the group, so a tender several members won is told
-- apart from a tender one of them won.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_group_tenders
ENGINE = MergeTree
ORDER BY (participant_count, bin1, bin2, bin3, trd_buy_id)
AS
SELECT
    gt.participant_count AS participant_count,
    gt.bin1 AS bin1,
    gt.bin2 AS bin2,
    gt.bin3 AS bin3,
    gt.trd_buy_id AS trd_buy_id,
    any(t.tender_date) AS tender_date,
    any(t.tender_region_id) AS tender_region_id,
    groupBitOr(multiIf(
        w.supplier_bin = '', 0,
        w.supplier_bin = gt.bin1, 1,
        w.supplier_bin = gt.bin2, 2,
        w.supplier_bin = gt.bin3, 4,
        0)) AS winner_mask,
    groupUniqArrayIf(w.supplier_bin, w.supplier_bin != '' AND has([gt.bin1, gt.bin2, gt.bin3], w.supplier_bin)) AS winners,
    groupUniqArrayIf(w.customer_bin, w.supplier_bin != '' AND has([gt.bin1, gt.bin2, gt.bin3], w.supplier_bin)) AS customers
FROM (
    SELECT participant_count, bin1, bin2, bin3, trd_buy_id
    FROM ${build}.joint_bidders_collusion_groups
    ARRAY JOIN tender_ids AS trd_buy_id
) AS gt
INNER JOIN (
    SELECT trd_buy_id, tender_date, tender_region_id
    FROM ${build}.joint_bidders_collusion_tenders
    WHERE trd_buy_id IN (SELECT arrayJoin(tender_ids) FROM ${build}.joint_bidders_collusion_groups)
) AS t ON t.trd_buy_id = gt.trd_buy_id
LEFT JOIN (
    SELECT DISTINCT trd_buy_id, supplier_bin, customer_bin
    FROM ${build}.contracts
    WHERE id = root_id AND parent_id = 0 AND NOT deleted
      AND trd_buy_id IN (SELECT arrayJoin(tender_ids) FROM ${build}.joint_bidders_collusion_groups)
) AS w ON w.trd_buy_id = gt.trd_buy_id
GROUP BY gt.participant_count, gt.bin1, gt.bin2, gt.bin3, gt.trd_buy_id;

-- The market of a group is the region and family in which it has the most
-- joint tenders; ties go to the lowest region, then the lowest family.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion_markets
ENGINE = MergeTree
ORDER BY (participant_count, bin1, bin2, bin3)
AS
SELECT
    participant_count,
    bin1,
    bin2,
    bin3,
    min((-toInt64(joint_family_tenders), tender_region_id, family)) AS best,
    best.2 AS market_region_id,
    best.3 AS market_family
FROM (
    SELECT
        gt.participant_count AS participant_count,
        gt.bin1 AS bin1,
        gt.bin2 AS bin2,
        gt.bin3 AS bin3,
        gt.tender_region_id AS tender_region_id,
        f.family AS family,
        count() AS joint_family_tenders
    FROM ${build}.joint_bidders_collusion_group_tenders AS gt
    INNER JOIN ${build}.joint_bidders_collusion_families AS f ON f.trd_buy_id = gt.trd_buy_id
    GROUP BY gt.participant_count, gt.bin1, gt.bin2, gt.bin3, gt.tender_region_id, f.family
)
GROUP BY participant_count, bin1, bin2, bin3;

-- The published evidence. A group is kept only when at least two of its
-- members won joint tenders: suppliers that always lose to the same partner
-- are a different pattern.
CREATE OR REPLACE TABLE ${build}.joint_bidders_collusion
ENGINE = MergeTree
ORDER BY (participant_count, participant_bin_1, participant_bin_2, participant_bin_3)
AS
WITH
    makeDate(toUInt16(@through_year), toUInt8(@through_month), 1) AS through_month_start,
    names AS (
        SELECT bin, name_ru
        FROM ${build}.companies
        WHERE bin IN (SELECT arrayJoin([bin1, bin2, bin3]) FROM ${build}.joint_bidders_collusion_groups)
    )
SELECT
    toInt64(g.participant_count) AS participant_count,
    g.bin1 AS participant_bin_1,
    g.bin2 AS participant_bin_2,
    g.bin3 AS participant_bin_3,
    ifNull(name1.name_ru, '') AS participant_name_1,
    ifNull(name2.name_ru, '') AS participant_name_2,
    ifNull(name3.name_ru, '') AS participant_name_3,
    toDateTime(addMonths(through_month_start, -11), 'Asia/Almaty') AS period_from,
    toDateTime(addMonths(through_month_start, 1), 'Asia/Almaty') AS period_before,
    g.joint AS joint_tender_count,
    g.total1 AS participant_1_total,
    g.total2 AS participant_2_total,
    g.total3 AS participant_3_total,
    g.joint / g.total1 AS participant_1_percentage,
    g.joint / g.total2 AS participant_2_percentage,
    g.joint / g.total3 AS participant_3_percentage,
    e.distinct_winner_count AS distinct_winner_count,
    e.winner_switch_count AS winner_switch_count,
    e.distinct_customer_count AS distinct_customer_count,
    e.distinct_customer_count = 1 AS single_customer,
    g.tender_ids AS joint_tender_ids,
    m.market_region_id AS market_region_id,
    m.market_family AS market_enstru_family,
    m.market_tender_count AS market_tender_count,
    m.market_supplier_count AS market_supplier_count
FROM ${build}.joint_bidders_collusion_groups AS g
INNER JOIN (
    SELECT
        participant_count,
        bin1,
        bin2,
        bin3,
        toUInt32(length(groupUniqArrayArray(winners))) AS distinct_winner_count,
        toUInt32(length(groupUniqArrayArray(customers))) AS distinct_customer_count,
        -- Joint tenders in order of date, then identifier. A switch is a
        -- tender won by a different part of the group than the tender right
        -- before it; a tender nobody of the group won breaks the chain.
        arrayMap(x -> x.3, arraySort(groupArray((tender_date, trd_buy_id, winner_mask)))) AS masks,
        toUInt32(arrayCount(
            (current, previous) -> previous > 0 AND current > 0 AND previous != current,
            arrayPopFront(masks), arrayPopBack(masks))) AS winner_switch_count
    FROM ${build}.joint_bidders_collusion_group_tenders
    GROUP BY participant_count, bin1, bin2, bin3
    HAVING distinct_winner_count >= 2
) AS e ON e.participant_count = g.participant_count AND e.bin1 = g.bin1 AND e.bin2 = g.bin2 AND e.bin3 = g.bin3
LEFT JOIN (
    -- The size of the group's market: every tender of the window in that
    -- region buying that family, and the distinct suppliers that applied.
    SELECT
        d.participant_count AS participant_count,
        d.bin1 AS bin1,
        d.bin2 AS bin2,
        d.bin3 AS bin3,
        d.market_region_id AS market_region_id,
        d.market_family AS market_family,
        size.market_tender_count AS market_tender_count,
        size.market_supplier_count AS market_supplier_count
    FROM ${build}.joint_bidders_collusion_markets AS d
    INNER JOIN (
        SELECT
            t.tender_region_id AS region_id,
            f.family AS family,
            toUInt32(count()) AS market_tender_count,
            toUInt32(uniqExactArray(t.members)) AS market_supplier_count
        -- The tenders with their members are the wide side, so the families
        -- are the side held in memory.
        FROM (
            SELECT trd_buy_id, tender_region_id, members
            FROM ${build}.joint_bidders_collusion_tenders
            WHERE tender_region_id IN (SELECT market_region_id FROM ${build}.joint_bidders_collusion_markets)
        ) AS t
        INNER JOIN (
            SELECT trd_buy_id, family
            FROM ${build}.joint_bidders_collusion_families
            WHERE family IN (SELECT market_family FROM ${build}.joint_bidders_collusion_markets)
        ) AS f ON f.trd_buy_id = t.trd_buy_id
        WHERE (t.tender_region_id, f.family) IN (
            SELECT market_region_id, market_family FROM ${build}.joint_bidders_collusion_markets
        )
        GROUP BY t.tender_region_id, f.family
    ) AS size ON size.region_id = d.market_region_id AND size.family = d.market_family
) AS m ON m.participant_count = g.participant_count AND m.bin1 = g.bin1 AND m.bin2 = g.bin2 AND m.bin3 = g.bin3
LEFT JOIN names AS name1 ON name1.bin = g.bin1
LEFT JOIN names AS name2 ON name2.bin = g.bin2
LEFT JOIN names AS name3 ON name3.bin = g.bin3
SETTINGS join_use_nulls = 1
