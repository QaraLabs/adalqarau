#!/usr/bin/env bash
set -euo pipefail

if [[ $# -ne 1 ]]; then
  echo "usage: PGHOST=... PGDATABASE=... PGUSER=... $0 OUTPUT.csv" >&2
  exit 2
fi

psql_client=${PSQL_CLIENT:-psql}
output=$1
output_dir=$(dirname "$output")
install -d -m 0700 "$output_dir"
output_tmp=$(mktemp "$output_dir/.anomalous-generation.XXXXXX")
trap 'rm -f "$output_tmp"' EXIT
umask 077

PGOPTIONS="${PGOPTIONS:+$PGOPTIONS }-c default_transaction_read_only=on" "$psql_client" -X -q --set=ON_ERROR_STOP=1 --command="COPY (
WITH latest_company AS (
  SELECT DISTINCT ON (bin) bin, name_ru
  FROM company
  WHERE bin <> ''
  ORDER BY bin, year DESC, pid DESC
)
SELECT ap.id, ap.contract_id, ap.contract_plan_id, ap.year, ap.month, ap.region_id,
       ap.customer_bin, ap.supplier_bin,
       replace(replace(COALESCE(customer.name_ru, ''), E'\n', ' '), E'\r', ' ') AS customer_name,
       replace(replace(COALESCE(supplier.name_ru, ''), E'\n', ' '), E'\r', ' ') AS supplier_name,
       replace(replace(COALESCE(contract.fakt_trade_name, ''), E'\n', ' '), E'\r', ' ') AS trade_method_name,
       ap.ref_enstru_code,
       replace(replace(ap.ref_enstru_name, E'\n', ' '), E'\r', ' ') AS ref_enstru_name,
       ap.ref_units_code,
       round(ap.actual_price, 9)::numeric(38, 9) AS actual_price,
       round(ap.compared_price, 9)::numeric(38, 9) AS compared_price,
       round(ap.enstru_median_price, 9)::numeric(38, 9) AS enstru_median_price,
       round(ap.enstru_deviation_pct, 9)::numeric(38, 9) AS enstru_deviation_pct,
       round(ap.goszakup_median_price, 9)::numeric(38, 9) AS goszakup_median_price,
       round(ap.goszakup_deviation_pct, 9)::numeric(38, 9) AS goszakup_deviation_pct,
       ap.compared_unit_code, ap.compared_to_source,
       replace(replace(ap.compared_to, E'\n', ' '), E'\r', ' ') AS compared_to
FROM indicators.anomalous_prices ap
LEFT JOIN contracts contract ON contract.id = ap.contract_id
LEFT JOIN latest_company customer ON customer.bin = ap.customer_bin
LEFT JOIN latest_company supplier ON supplier.bin = ap.supplier_bin
WHERE ap.hidden = false
ORDER BY ap.year, ap.id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\\N')" >"$output_tmp"

header='id,contract_id,contract_plan_id,year,month,region_id,customer_bin,supplier_bin,customer_name,supplier_name,trade_method_name,ref_enstru_code,ref_enstru_name,ref_units_code,actual_price,compared_price,enstru_median_price,enstru_deviation_pct,goszakup_median_price,goszakup_deviation_pct,compared_unit_code,compared_to_source,compared_to'
[[ $(head -n 1 "$output_tmp" | tr -d '\r') == "$header" && $(wc -l <"$output_tmp") -gt 1 ]] || {
  echo "refusing to publish an empty anomalous price generation" >&2
  exit 1
}
mv "$output_tmp" "$output"
printf 'anomalous generation extracted\t%s\t%s\n' "$output" "$(sha256sum "$output" | cut -d' ' -f1)"
