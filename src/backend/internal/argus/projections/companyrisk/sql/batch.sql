-- One batch of the trend's contracts: those whose identifier hashes to
-- @bucket of @bucket_count. The year, the region, and the parties are the
-- contract's current ones, also for months in which they were different.
--
-- The contracts of the batch are held in a hash table, so a batch holds
-- about a fixed number of contracts however many have a score in the window.
-- The scores are read in the order of the table and their latest score in a
-- month is taken as each contract ends, without holding the others.
INSERT INTO ${build}.company_risk_trend_roles
SELECT
    arrayJoin(arrayDistinct(arrayFilter(b -> b != '', [c.customer_bin, c.supplier_bin]))) AS bin,
    arrayJoin(if(c.fin_year > 0, [c.fin_year, toUInt16(0)], [toUInt16(0)])) AS year,
    s.month AS month,
    toUInt16(c.region_id) AS region_id,
    s.score AS score
FROM (
    SELECT contract_id, month, argMax(score, calculated_at) AS score
    FROM ${build}.company_risk_trend_scores
    WHERE cityHash64(contract_id) % @bucket_count = @bucket
    GROUP BY contract_id, month
) AS s
INNER JOIN (
    SELECT id, toUInt16(fin_year) AS fin_year, region_id, customer_bin, supplier_bin
    FROM ${build}.contracts
    WHERE id IN (
        SELECT contract_id
        FROM ${build}.company_risk_trend_scores
        WHERE cityHash64(contract_id) % @bucket_count = @bucket
    )
) AS c ON c.id = s.contract_id
SETTINGS join_algorithm = 'hash', optimize_aggregation_in_order = 1;
