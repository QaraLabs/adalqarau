-- Appends the build's scores to the score history; see
-- chdb/schema/0004_score_history.sql for when a contract gets a row. Running
-- it twice for one build adds nothing: rows of this build are skipped.
--
-- The latest row of every contract is joined with a join that spills to disk,
-- because the history grows with every month the product runs.
INSERT INTO ${base}.suspicious_contract_score_history
SELECT
    c.id,
    @published_at,
    @build_id,
    c.region_id,
    toInt32(c.score),
    c.risk_level,
    toInt32(c.algorithm_version)
FROM ${build}.suspicious_contracts AS c
LEFT JOIN (
    SELECT
        contract_id,
        argMax(score, calculated_at) AS last_score,
        argMax(risk_level, calculated_at) AS last_level,
        argMax(algorithm_version, calculated_at) AS last_version,
        max(calculated_at) AS last_at,
        countIf(build_id = @build_id) AS from_this_build
    FROM ${base}.suspicious_contract_score_history
    GROUP BY contract_id
) AS h ON h.contract_id = c.id
WHERE h.from_this_build = 0
  AND (
      h.contract_id = 0
      OR h.last_score != toInt32(c.score)
      OR h.last_level != c.risk_level
      OR h.last_version != toInt32(c.algorithm_version)
      OR toStartOfMonth(toTimeZone(h.last_at, 'Asia/Almaty'))
         < toStartOfMonth(toTimeZone(@published_at, 'Asia/Almaty'))
  )
SETTINGS join_algorithm = 'grace_hash', optimize_aggregation_in_order = 1
