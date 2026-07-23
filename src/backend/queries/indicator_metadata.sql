-- name: GetAcceleratedPaymentsLastUpdatedAt :one
SELECT MAX(c.last_update_date)::timestamptz
FROM indicators.accelerated_payments ap
JOIN contracts c ON c.id = ap.id;

-- name: GetSuperDumpingLastUpdatedAt :one
SELECT MAX(last_contract_date)::timestamptz
FROM indicators.super_dumping;

-- name: GetMinimalDumpingLastUpdatedAt :one
SELECT MAX(COALESCE(last_contract_date, created_at))::timestamptz
FROM indicators.minimal_dumping;

-- name: GetContractSumIncreaseLastUpdatedAt :one
SELECT MAX(last_contract_date)::timestamptz
FROM indicators.contract_sum_increase;

-- name: GetContractFragmentationLastUpdatedAt :one
SELECT MAX(c.last_update_date)::timestamptz
FROM indicators.contract_fragmentation cf
CROSS JOIN LATERAL jsonb_array_elements(cf.contracts) AS item(contract_data)
JOIN contracts c ON c.id = (item.contract_data ->> 'id')::bigint;

-- name: GetAnomalousPricesLastUpdatedAt :one
SELECT MAX(c.last_update_date)::timestamptz
FROM indicators.anomalous_prices ap
JOIN contracts c ON c.id = ap.contract_id;

-- name: GetPartnershipIntensityLastUpdatedAt :one
SELECT MAX(updated_at)::timestamptz
FROM partnerships.partnership_intensity_years;

-- name: GetJointBiddersLastUpdatedAt :one
SELECT MAX(updated_at)::timestamptz
FROM (
    SELECT updated_at FROM partnerships.joint_bidders_2_active
    UNION ALL
    SELECT updated_at FROM partnerships.joint_bidders_3_active
) AS updates;

-- name: GetAnalyticsLastUpdatedAt :one
SELECT MAX(updated_at)::timestamptz
FROM analytics_company_indicator_counts;

-- name: GetIndicatorAnalyticsLastUpdatedAt :one
SELECT MAX(updated_at)::timestamptz
FROM analytics_indicators_by_year
WHERE indicator = sqlc.arg('indicator');
