-- The contract side of the membership for the contracts @contract_from to
-- @contract_to that are not deleted; see prepare.sql. Only the tenders of the
-- range's contracts are looked up among participants, so memory follows the
-- range and not the history.
INSERT INTO ${build}.joint_bidders_contract_months
SELECT
    fin_year AS year,
    toUInt8(ifNull(toMonth(toTimeZone(crdate, 'Asia/Almaty')), 0)) AS month,
    trd_buy_id,
    region_id,
    fakt_trade_name,
    trd_buy_number_anno
FROM ${build}.contracts
WHERE id BETWEEN @contract_from AND @contract_to
  AND fin_year BETWEEN 2016 AND toUInt16(@through_year)
  AND NOT deleted
  AND trd_buy_id > 0
  AND trd_buy_id IN (
      SELECT trd_buy_id
      FROM ${build}.tender_participants
      WHERE supplier_bin != ''
        AND trd_buy_id IN (
            SELECT trd_buy_id
            FROM ${build}.contracts
            WHERE id BETWEEN @contract_from AND @contract_to
              AND NOT deleted
        )
  )
SETTINGS max_threads = 2
