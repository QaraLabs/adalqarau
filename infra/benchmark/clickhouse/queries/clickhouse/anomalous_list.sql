WITH filtered AS (
    SELECT *
    FROM anomalous_prices
    WHERE year >= (SELECT max(year) - 2 FROM anomalous_prices)
      AND abs(coalesce(goszakup_deviation_pct, enstru_deviation_pct, toDecimal64(0, 9))) >= 20
)
SELECT toString(count() OVER ()), toString(id), toString(contract_id), toString(year),
       toString(region_id), toString(actual_price),
       ifNull(toString(enstru_deviation_pct), '\\N'),
       ifNull(toString(goszakup_deviation_pct), '\\N')
FROM filtered
ORDER BY coalesce(goszakup_deviation_pct, enstru_deviation_pct, toDecimal64(0, 9)) DESC, id
LIMIT 500;
