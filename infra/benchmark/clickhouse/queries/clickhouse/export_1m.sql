SELECT toString(id), ifNull(toString(trd_buy_id), '\\N'), toString(fin_year), toString(month),
       toString(region_id), ifNull(toString(trade_method_id), '\\N'), trade_method_name,
       toString(contract_sum), toString(fakt_sum), customer_bin, supplier_bin,
       ifNull(formatDateTime(event_at, '%Y-%m-%dT%H:%i:%S.%fZ', 'UTC'), '\\N')
FROM contracts
ORDER BY id
LIMIT 1000000;
