-- Collusion evidence looks at one window: the twelve months that end with the
-- month @through_month of @through_year, in Asia/Almaty. It has its own
-- membership and its own, stricter rule, independent of the monthly pairs.
--
-- The window is computed in @part_count parts by hash, and each statement
-- runs once per part, from part 0 to @part_count - 1, before the next
-- statement starts. A tender belongs to one part and a supplier's total to
-- the part of the supplier, so every row is computed whole in one part.
--
-- A tender is in the window when a root contract of it was created there. Its
-- region is the greatest region of those contracts and its date the earliest
-- of their creation dates. Only tenders of the monthly membership count.
INSERT INTO ${build}.joint_bidders_collusion_tenders
WITH
    makeDate(toUInt16(@through_year), toUInt8(@through_month), 1) AS through_month_start,
    toDateTime(addMonths(through_month_start, -11), 'Asia/Almaty') AS period_from,
    toDateTime(addMonths(through_month_start, 1), 'Asia/Almaty') AS period_before
SELECT
    e.trd_buy_id AS trd_buy_id,
    e.tender_region_id AS tender_region_id,
    e.tender_date AS tender_date,
    p.members AS members
FROM (
    SELECT
        trd_buy_id,
        max(region_id) AS tender_region_id,
        min(assumeNotNull(crdate)) AS tender_date
    FROM ${build}.contracts
    WHERE id = root_id AND parent_id = 0 AND NOT deleted
      AND crdate >= period_from AND crdate < period_before
      AND cityHash64(trd_buy_id) % toUInt64(@part_count) = toUInt64(@part)
    GROUP BY trd_buy_id
) AS e
INNER JOIN (
    SELECT trd_buy_id, arraySort(groupUniqArray(supplier_bin)) AS members
    FROM ${build}.tender_participants
    WHERE supplier_bin != ''
      AND trd_buy_id IN (
          SELECT trd_buy_id
          FROM ${build}.joint_bidders_contract_months
          WHERE trd_buy_id IN (
              SELECT trd_buy_id
              FROM ${build}.contracts
              WHERE id = root_id AND parent_id = 0 AND NOT deleted
                AND crdate >= period_from AND crdate < period_before
                AND cityHash64(trd_buy_id) % toUInt64(@part_count) = toUInt64(@part)
          )
      )
    GROUP BY trd_buy_id
    -- The same bound as the monthly membership; see batch.sql.
    HAVING length(members) <= 200
) AS p ON p.trd_buy_id = e.trd_buy_id;

-- What each tender of the window buys: the four-character families of the
-- planned items its root contracts were signed for (as_signed, see the snapshot
-- of planned items).
INSERT INTO ${build}.joint_bidders_collusion_families
WITH window_contracts AS (
    SELECT id, trd_buy_id
    FROM ${build}.contracts
    WHERE id = root_id AND parent_id = 0 AND NOT deleted
      AND trd_buy_id IN (
          SELECT trd_buy_id
          FROM ${build}.joint_bidders_collusion_tenders
          WHERE cityHash64(trd_buy_id) % toUInt64(@part_count) = toUInt64(@part)
      )
)
SELECT DISTINCT c.trd_buy_id AS trd_buy_id, substringUTF8(p.ref_enstru_code, 1, 4) AS family
FROM ${build}.contract_plans AS p
INNER JOIN window_contracts AS c ON c.id = p.contract_id
WHERE p.contract_id IN (SELECT id FROM window_contracts)
  AND p.as_signed
  AND p.ref_enstru_code != '';

INSERT INTO ${build}.joint_bidders_collusion_totals
SELECT bin, toUInt32(count()) AS total
FROM ${build}.joint_bidders_collusion_tenders
ARRAY JOIN members AS bin
WHERE cityHash64(bin) % toUInt64(@part_count) = toUInt64(@part)
GROUP BY bin
