-- Each company's trend over every region. period is the first instant of the
-- month in Kazakhstan.
CREATE OR REPLACE TABLE ${build}.company_risk_trend
ENGINE = MergeTree
ORDER BY (bin, year, period)
AS
SELECT
    bin,
    year,
    toDateTime64(toDateTime(month, 'Asia/Almaty'), 3, 'UTC') AS period,
    toInt32(least(100, intDiv(12 * sum(toInt64(score)) + 8 * toInt64(max(score)) * toInt64(count()) + 10 * toInt64(count()),
        20 * toInt64(count())))) AS risk_score,
    toInt64(count()) AS contracts_count
FROM ${build}.company_risk_trend_roles
GROUP BY bin, year, month
SETTINGS optimize_aggregation_in_order = 1;

-- The same per region.
CREATE OR REPLACE TABLE ${build}.company_regional_risk_trend
ENGINE = MergeTree
ORDER BY (bin, year, region_id, period)
AS
SELECT
    bin,
    year,
    region_id,
    toDateTime64(toDateTime(month, 'Asia/Almaty'), 3, 'UTC') AS period,
    toInt32(least(100, intDiv(12 * sum(toInt64(score)) + 8 * toInt64(max(score)) * toInt64(count()) + 10 * toInt64(count()),
        20 * toInt64(count())))) AS risk_score,
    sum(toInt64(score)) AS score_sum,
    max(score) AS score_max,
    toInt64(count()) AS contracts_count
FROM ${build}.company_risk_trend_roles
GROUP BY bin, year, month, region_id
SETTINGS optimize_aggregation_in_order = 1;
