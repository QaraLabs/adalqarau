-- The review-priority score summarised per company: for the company page, and
-- for company search and the lists of companies, which show and sort by a
-- company's risk.
--
-- A company takes part in a scored contract as its customer or its supplier,
-- once per contract whatever its roles; an empty BIN is not a company.
-- Contracts whose level is unknown have a placeholder score and are left out.
-- A company's risk over a set of contracts is round(avg * 0.6 + max * 0.4) of
-- their scores, halves up, which is
--     (12 * sum + 8 * max * n + 10 * n) div (20 * n)
-- in integers, so no row can land on the other side of a half through
-- floating point. Scores are 0 to 100, so the risk is too.
--
-- Year 0 in every table stands for all financial years together: each role
-- row is written once for its contract's financial year and once for year 0.
-- A contract whose financial year is unknown (0) counts only in year 0, as
-- PostgreSQL counts it only when no year is chosen.
--
-- Memory: each statement either turns rows into a few rows and keeps nothing
-- between blocks, or aggregates a table by a prefix of its sorting key
-- (optimize_aggregation_in_order), so a group is complete when the next key
-- starts and the aggregation does not hold every company at once. The group
-- key must be a prefix: grouping by keys with a gap in the sorting key took
-- ClickHouse 25.8 a thousand times longer. The one join, of the trend's
-- scores with their contracts, runs in batches of contracts (batch.sql).
-- Nothing grows with the number of companies or with the length of the
-- history. run.go runs this file, then the batches, then trend.sql.

-- Each company of each scored contract of the build, under the contract's
-- financial year and under year 0.
CREATE OR REPLACE TABLE ${build}.company_risk_roles
ENGINE = MergeTree
ORDER BY (bin, year, region_id)
AS
SELECT
    arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [customer_bin, supplier_bin]))) AS bin,
    arrayJoin(if(fin_year > 0, [fin_year, toUInt16(0)], [toUInt16(0)])) AS year,
    toUInt16(region_id) AS region_id,
    toInt32(score) AS score,
    risk_level
FROM (
    SELECT customer_bin, supplier_bin, toUInt16(year) AS fin_year, region_id, score, risk_level
    FROM ${build}.suspicious_contracts
    WHERE risk_level != 'unknown'
);

-- Each company's risk over every region.
CREATE OR REPLACE TABLE ${build}.company_risk
ENGINE = MergeTree
ORDER BY (bin, year)
AS
SELECT
    bin,
    year,
    toInt32(least(100, intDiv(12 * sum(toInt64(score)) + 8 * toInt64(max(score)) * toInt64(count()) + 10 * toInt64(count()),
        20 * toInt64(count())))) AS risk_score,
    toInt64(count()) AS suspicious_contracts_count,
    toInt64(countIf(risk_level = 'high')) AS high_risk_contracts_count,
    toInt64(countIf(risk_level = 'medium')) AS medium_risk_contracts_count,
    toInt64(countIf(risk_level = 'low')) AS low_risk_contracts_count
FROM ${build}.company_risk_roles
GROUP BY bin, year
SETTINGS optimize_aggregation_in_order = 1;

-- The same per region of the contracts, with the sum and the maximum of the
-- scores, so that a reader can combine the regions it may see.
CREATE OR REPLACE TABLE ${build}.company_regional_risk
ENGINE = MergeTree
ORDER BY (bin, year, region_id)
AS
SELECT
    bin,
    year,
    region_id,
    toInt32(least(100, intDiv(12 * sum(toInt64(score)) + 8 * toInt64(max(score)) * toInt64(count()) + 10 * toInt64(count()),
        20 * toInt64(count())))) AS risk_score,
    sum(toInt64(score)) AS score_sum,
    max(score) AS score_max,
    toInt64(count()) AS contracts_count,
    toInt64(countIf(risk_level = 'high')) AS high_count,
    toInt64(countIf(risk_level = 'medium')) AS medium_count,
    toInt64(countIf(risk_level = 'low')) AS low_count
FROM ${build}.company_risk_roles
GROUP BY bin, year, region_id
SETTINGS optimize_aggregation_in_order = 1;

-- The trend: per calendar month in Kazakhstan, the latest score each contract
-- had in that month, over the month of @as_of and the five before it.
--
-- The score history holds what earlier builds published; this build's scores
-- are appended to it only when the build is published, after this step. They
-- are the newest point here, recorded at @as_of, so the trend ends with the
-- scores the tables above are computed from, as in PostgreSQL, where the
-- history is written with the scores. History recorded at or after @as_of is
-- left out, so a retried step computes the same rows. Only scores of the
-- newest algorithm version count, so a trend never mixes two definitions of
-- the score.
CREATE OR REPLACE TABLE ${build}.company_risk_trend_scores
(
    contract_id Int64,
    month Date,
    calculated_at DateTime64(3, 'UTC'),
    score Int32
)
ENGINE = MergeTree
ORDER BY (contract_id, month, calculated_at);

INSERT INTO ${build}.company_risk_trend_scores
WITH
    toDateTime64(fromUnixTimestamp(toInt64(@as_of)), 3, 'UTC') AS as_of,
    toDateTime(toStartOfMonth(toTimeZone(as_of, 'Asia/Almaty')) - INTERVAL 5 MONTH, 'Asia/Almaty') AS window_start,
    (SELECT max(v) FROM (
        SELECT max(algorithm_version) AS v FROM ${build}.suspicious_contracts
        UNION ALL
        SELECT max(algorithm_version) FROM ${base}.suspicious_contract_score_history
    )) AS version
SELECT contract_id, toStartOfMonth(toTimeZone(calculated_at, 'Asia/Almaty')), calculated_at, score
FROM ${base}.suspicious_contract_score_history
WHERE algorithm_version = version
  AND risk_level != 'unknown'
  AND calculated_at >= window_start
  AND calculated_at < as_of;

INSERT INTO ${build}.company_risk_trend_scores
WITH toDateTime64(fromUnixTimestamp(toInt64(@as_of)), 3, 'UTC') AS as_of
SELECT id, toStartOfMonth(toTimeZone(as_of, 'Asia/Almaty')), as_of, toInt32(score)
FROM ${build}.suspicious_contracts
WHERE risk_level != 'unknown';

-- Each company of each contract and month, under the contract's financial
-- year and under year 0. run.go fills it in batches; see batch.sql.
CREATE OR REPLACE TABLE ${build}.company_risk_trend_roles
(
    bin String,
    year UInt16,
    month Date,
    region_id UInt16,
    score Int32
)
ENGINE = MergeTree
ORDER BY (bin, year, month, region_id);
