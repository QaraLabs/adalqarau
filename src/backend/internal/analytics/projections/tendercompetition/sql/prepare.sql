-- The number of distinct suppliers that applied to each tender, for every
-- tender with participants. module.go fills it in batches; see tenders.sql.
CREATE OR REPLACE TABLE ${build}.tender_competition_tenders
(
    trd_buy_id Int64,
    participant_count UInt64
)
ENGINE = MergeTree
ORDER BY trd_buy_id;

-- Tenders with a contract of a direct procurement method: a single source
-- after a failed procurement or by direct conclusion. A tender appears once
-- per such contract; the statements below only ask whether it appears.
-- Nothing is grouped, so memory does not grow with the history.
CREATE OR REPLACE TABLE ${build}.tender_competition_direct
ENGINE = MergeTree
ORDER BY trd_buy_id
AS
SELECT trd_buy_id
FROM ${build}.contracts
WHERE trd_buy_id > 0
  AND fakt_trade_name IN (
    'Из одного источника по несостоявшимся закупкам',
    'Из одного источника по несостоявшимся закупкам не ГЗ',
    'Из одного источника путем прямого заключения договора',
    'Из одного источника путем прямого заключения договора (не ГЗ)',
    'Из одного источника путем прямого заключения договора по питанию обучающихся'
  );

CREATE OR REPLACE TABLE ${build}.tender_competition
(
    exclude_direct_procurement Bool,
    fin_year UInt16,
    avg_participants Float64,
    total_tenders UInt64
)
ENGINE = MergeTree
ORDER BY (exclude_direct_procurement, fin_year);
