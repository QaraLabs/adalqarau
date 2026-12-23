-- Each catalogue code once, with the unit of its earliest planned item: the
-- unit its reference prices are collected in.
CREATE OR REPLACE TABLE ${build}.enstru_codes
ENGINE = MergeTree
ORDER BY ref_enstru_code
AS
SELECT plan.ref_enstru_code AS ref_enstru_code, argMin(plan.ref_units_code, plan.id) AS ref_units_code
FROM ${build}.contract_plans AS plan
WHERE plan.ref_enstru_code != '' AND plan.ref_units_code != ''
GROUP BY plan.ref_enstru_code
SETTINGS max_threads = 2;

-- Prices of current planned items per code, unit, region, and day. This reads
-- amendments as well, so it takes the items in force: as_signed would count an
-- item for the original contract and again for the amendment that copied it.
-- An average over any set of regions and days is two sums. Rows of a key can
-- repeat across contract ranges, which the sums do not notice.
CREATE OR REPLACE TABLE ${build}.plan_prices
ENGINE = MergeTree
ORDER BY (ref_enstru_code, ref_units_code, created_on, region_id)
AS
SELECT
    plan.ref_enstru_code AS ref_enstru_code,
    plan.ref_units_code AS ref_units_code,
    toDateTime(toStartOfDay(assumeNotNull(plan.date_create), 'Asia/Almaty'), 'UTC') AS created_on,
    contract.region_id AS region_id,
    sum(toFloat64(plan.price)) AS price_sum,
    toInt64(count()) AS price_count
FROM ${build}.contract_plans AS plan
INNER JOIN ${build}.contracts AS contract ON contract.id = plan.contract_id
WHERE plan.contract_id BETWEEN @contract_from AND @contract_to
  AND contract.id BETWEEN @contract_from AND @contract_to
  AND plan.ref_enstru_code != '' AND plan.ref_units_code != ''
  AND plan.price > 0 AND plan.is_active AND NOT plan.is_deleted
  AND plan.date_create IS NOT NULL
  AND NOT contract.deleted
GROUP BY ref_enstru_code, ref_units_code, created_on, region_id
SETTINGS max_threads = 2;
