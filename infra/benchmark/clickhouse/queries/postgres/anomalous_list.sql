WITH filtered AS (
    SELECT *
    FROM benchmark.anomalous_prices
    WHERE year >= (SELECT max(year) - 2 FROM benchmark.anomalous_prices)
      AND abs(COALESCE(goszakup_deviation_pct, enstru_deviation_pct, 0)) >= 20
)
SELECT count(*) OVER ()::text, id::text, contract_id::text, year::text,
       region_id::text,
       trim(trailing '.' FROM trim(trailing '0' FROM actual_price::text)),
       COALESCE(trim(trailing '.' FROM trim(trailing '0' FROM enstru_deviation_pct::text)), '\\N'),
       COALESCE(trim(trailing '.' FROM trim(trailing '0' FROM goszakup_deviation_pct::text)), '\\N')
FROM filtered
ORDER BY COALESCE(filtered.goszakup_deviation_pct, filtered.enstru_deviation_pct, 0) DESC, filtered.id
LIMIT 500;
