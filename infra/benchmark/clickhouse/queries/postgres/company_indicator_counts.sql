SELECT company_bin, indicator, count(*)::text
FROM benchmark.indicator_signals
GROUP BY company_bin, indicator
ORDER BY company_bin, indicator;
