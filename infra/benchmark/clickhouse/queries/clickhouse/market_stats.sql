SELECT toString(fin_year), toString(region_id), toString(count()),
       toString(uniqExact(supplier_bin)), toString(uniqExact(customer_bin)),
       toString(sum(contract_sum)), toString(sum(fakt_sum))
FROM contracts
GROUP BY fin_year, region_id
ORDER BY fin_year, region_id;
