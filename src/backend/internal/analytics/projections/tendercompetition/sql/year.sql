-- Tenders of financial year @year: those with a contract of that year. A
-- tender with contracts of several years counts in each of them, and is
-- direct in a year when one of its contracts of that year is direct. A tender
-- without participants counts as having one.
--
-- The average is rounded half away from zero to four decimals, as PostgreSQL
-- stores it; the sum and count are integers, so the rounding is exact. A year
-- without tenders that are not direct gets an average of 1.
--
-- The tenders of one year are grouped at a time; the participant counts are
-- merged in tender order, without a hash table of every tender.
INSERT INTO ${build}.tender_competition
SELECT
    exclude_direct_procurement,
    toUInt16(@year) AS fin_year,
    if(total_tenders = 0, 1, intDiv(participants * 20000 + total_tenders, total_tenders * 2) / 10000) AS avg_participants,
    total_tenders
FROM (
    SELECT
        sum(ifNull(p.participant_count, 1)) AS all_participants,
        count() AS all_tenders,
        sumIf(ifNull(p.participant_count, 1), NOT y.has_direct) AS non_direct_participants,
        countIf(NOT y.has_direct) AS non_direct_tenders
    FROM (
        SELECT
            trd_buy_id,
            max(fakt_trade_name IN (
                'Из одного источника по несостоявшимся закупкам',
    'Из одного источника по несостоявшимся закупкам не ГЗ',
    'Из одного источника путем прямого заключения договора',
    'Из одного источника путем прямого заключения договора (не ГЗ)',
    'Из одного источника путем прямого заключения договора по питанию обучающихся'
            )) AS has_direct
        FROM ${build}.contracts AS c
        WHERE c.fin_year = @year AND c.trd_buy_id > 0
        GROUP BY trd_buy_id
    ) AS y
    LEFT ANY JOIN ${build}.tender_competition_tenders AS p ON p.trd_buy_id = y.trd_buy_id
)
ARRAY JOIN
    [false, true] AS exclude_direct_procurement,
    [all_participants, non_direct_participants] AS participants,
    [all_tenders, non_direct_tenders] AS total_tenders
-- A year whose contracts have no tender has no rows.
WHERE all_tenders > 0
SETTINGS join_algorithm = 'full_sorting_merge', join_use_nulls = 1;
