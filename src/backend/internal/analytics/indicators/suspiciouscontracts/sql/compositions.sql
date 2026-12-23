-- Contracts signed far below plan whose sum then grew early: a super-dumping
-- contract with a reported sum increase of at least 15 percent, whose first
-- amendment above the original sum came no later than 120 days after the
-- contract, to the same time of day in Asia/Almaty: a second later is too
-- late. The increase taken is that of the chain's most recent final
-- amendment. The number of days shown is that between the two calendar dates.
CREATE OR REPLACE TABLE ${build}.suspicious_contracts_compositions
ENGINE = MergeTree
ORDER BY contract_id
AS
WITH
    dumped AS (
        SELECT id, dumping_percentage
        FROM ${build}.super_dumping
        WHERE dumping_percentage >= 20
    ),
    increases AS (
        SELECT
            first_id,
            -- The most recent final amendment; one without a date counts as
            -- the most recent, as PostgreSQL orders it.
            argMax(contract_sum_diff_percent,
                (isNull(last_contract_date), assumeNotNull(last_contract_date), last_id)) AS sum_increase_percentage
        FROM ${build}.contract_sum_increase
        WHERE contract_sum_diff_percent >= 15
          AND first_id IN (SELECT id FROM dumped)
        GROUP BY first_id
    ),
    first_increases AS (
        SELECT
            child.root_id AS root_id,
            any(root.crdate) AS root_date,
            min(child.crdate) AS first_increase_date
        FROM ${build}.contracts AS child
        INNER JOIN (
            SELECT id, contract_sum, assumeNotNull(crdate) AS crdate
            FROM ${build}.contracts
            WHERE id IN (SELECT first_id FROM increases)
              AND crdate IS NOT NULL
        ) AS root ON root.id = child.root_id
        WHERE child.root_id IN (SELECT first_id FROM increases)
          AND child.id != child.root_id
          AND NOT child.deleted
          AND child.contract_sum > root.contract_sum
          AND child.crdate >= root.crdate
        GROUP BY child.root_id
    )
SELECT
    dumped.id AS contract_id,
    dumped.dumping_percentage AS dumping_percentage,
    increases.sum_increase_percentage AS sum_increase_percentage,
    assumeNotNull(first_increases.first_increase_date) AS first_increase_date,
    toInt32(dateDiff('day',
        toDate(toTimeZone(first_increases.root_date, 'Asia/Almaty')),
        toDate(toTimeZone(assumeNotNull(first_increases.first_increase_date), 'Asia/Almaty')))) AS first_increase_days
FROM dumped
INNER JOIN increases ON increases.first_id = dumped.id
INNER JOIN first_increases ON first_increases.root_id = dumped.id
WHERE first_increases.first_increase_date <= addDays(toTimeZone(first_increases.root_date, 'Asia/Almaty'), 120)
