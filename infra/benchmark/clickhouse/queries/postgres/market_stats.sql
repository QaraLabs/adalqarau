SELECT fin_year::text, region_id::text, count(*)::text,
       count(DISTINCT supplier_bin)::text, count(DISTINCT customer_bin)::text,
       trim(trailing '.' FROM trim(trailing '0' FROM sum(contract_sum)::text)),
       trim(trailing '.' FROM trim(trailing '0' FROM sum(fakt_sum)::text))
FROM benchmark.contracts
GROUP BY fin_year, region_id
ORDER BY benchmark.contracts.fin_year, benchmark.contracts.region_id;
