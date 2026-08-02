SELECT id::text, COALESCE(trd_buy_id::text, '\\N'), fin_year::text, month::text,
       region_id::text, COALESCE(trade_method_id::text, '\\N'), trade_method_name,
       trim(trailing '.' FROM trim(trailing '0' FROM contract_sum::text)),
       trim(trailing '.' FROM trim(trailing '0' FROM fakt_sum::text)), customer_bin, supplier_bin,
       COALESCE(to_char(event_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"'), '\\N')
FROM benchmark.contracts
ORDER BY benchmark.contracts.id
LIMIT 1000000;
