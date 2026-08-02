SELECT company_bin, indicator, toString(count())
FROM indicator_signals
GROUP BY company_bin, indicator
ORDER BY company_bin, indicator;
