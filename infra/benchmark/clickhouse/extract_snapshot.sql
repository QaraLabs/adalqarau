\set ON_ERROR_STOP on

CREATE TEMP TABLE benchmark_source_signals (
    indicator text,
    signal_id bigint,
    year integer,
    month integer,
    region_id integer,
    company_bin text
);

CREATE TEMP TABLE benchmark_bin_map (
    bin text,
    pseudo_bin text
);
CREATE UNIQUE INDEX ON benchmark_bin_map (bin);

BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;

INSERT INTO benchmark_source_signals
SELECT 'contract_sum_increase'::text AS indicator, source.id AS signal_id,
       source.year, COALESCE(EXTRACT(MONTH FROM source.last_contract_date)::int, 0) AS month,
       source.region_id, role.bin AS company_bin
FROM indicators.contract_sum_increase source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'partnership_intensity', source.id, source.year, 0, source.region_id, role.bin
FROM partnerships.partnership_intensity_years source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'accelerated_payments', source.id, source.year,
       COALESCE(EXTRACT(MONTH FROM source.crdate)::int, 0), source.region_id, role.bin
FROM indicators.accelerated_payments source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'super_dumping', source.id, source.year,
       COALESCE(EXTRACT(MONTH FROM source.last_contract_date)::int, 0), source.region_id, role.bin
FROM indicators.super_dumping source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'minimal_dumping', source.id, source.year,
       COALESCE(EXTRACT(MONTH FROM source.last_contract_date)::int, 0), source.region_id, role.bin
FROM indicators.minimal_dumping source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'joint_bidders_2', source.id, source.year, source.month, source.region_id, role.bin
FROM partnerships.joint_bidders_2_active source
CROSS JOIN LATERAL unnest(ARRAY[source.participant_bin_1, source.participant_bin_2]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'joint_bidders_3', source.id, source.year, source.month, source.region_id, role.bin
FROM partnerships.joint_bidders_3_active source
CROSS JOIN LATERAL unnest(ARRAY[source.participant_bin_1, source.participant_bin_2, source.participant_bin_3]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'joint_bidders_4', source.id, source.year, source.month, source.region_id, role.bin
FROM partnerships.joint_bidders_4_years source
CROSS JOIN LATERAL unnest(ARRAY[source.participant_bin_1, source.participant_bin_2, source.participant_bin_3, source.participant_bin_4]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'anomalous_prices', source.id, source.year, source.month, source.region_id, role.bin
FROM indicators.anomalous_prices source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'contract_fragmentation', source.id, source.year, source.month_start, source.region_id, role.bin
FROM indicators.contract_fragmentation source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'seasonal_year_end_spike', source.id, source.year, 12, source.region_id, role.bin
FROM indicators.seasonal_year_end_spike source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'duplicate_plan_costs', source.id, source.year, 0, source.region_id, role.bin
FROM indicators.duplicate_plan_costs source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> ''
UNION ALL
SELECT 'unit_quantity_anomalies', source.id, source.year, 0, source.region_id, role.bin
FROM indicators.unit_quantity_anomalies source
CROSS JOIN LATERAL unnest(ARRAY[source.customer_bin, source.supplier_bin]) role(bin)
WHERE source.hidden = false AND role.bin <> '';

INSERT INTO benchmark_bin_map
WITH bins AS (
    SELECT customer_bin AS bin FROM contracts WHERE customer_bin <> ''
    UNION SELECT supplier_bin FROM contracts WHERE supplier_bin <> ''
    UNION SELECT supplier_bin FROM tender_participants WHERE supplier_bin <> ''
    UNION SELECT bin FROM company WHERE bin <> ''
    UNION SELECT company_bin FROM benchmark_source_signals
)
SELECT bin, lpad(dense_rank() OVER (ORDER BY bin)::text, 12, '0') AS pseudo_bin
FROM bins;

COPY (
    SELECT c.id, c.trd_buy_id, c.fin_year,
           COALESCE(EXTRACT(MONTH FROM c.crdate)::int, 0) AS month,
           c.region_id, c.trade_method_id, COALESCE(tm.name, '') AS trade_method_name,
           round(c.contract_sum, 9)::numeric(38, 9) AS contract_sum,
           round(c.fakt_sum, 9)::numeric(38, 9) AS fakt_sum,
           COALESCE(customer.pseudo_bin, '') AS customer_bin,
           COALESCE(supplier.pseudo_bin, '') AS supplier_bin,
           CASE WHEN c.crdate IS NULL THEN NULL
                ELSE to_char(c.crdate AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') END AS event_at
    FROM contracts c
    LEFT JOIN ref_trade_methods tm ON tm.id = c.trade_method_id
    LEFT JOIN benchmark_bin_map customer ON customer.bin = c.customer_bin
    LEFT JOIN benchmark_bin_map supplier ON supplier.bin = c.supplier_bin
    ORDER BY c.id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g contracts.csv

COPY (
    SELECT cp.id, cp.contract_id,
           round(cp.price, 9)::numeric(38, 9) AS price,
           round(cp.amount, 9)::numeric(38, 9) AS amount
    FROM contract_plans cp
    ORDER BY cp.contract_id, cp.id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g contract_plans.csv

COPY (SELECT contract_id, type_act FROM acts ORDER BY contract_id, type_act)
TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g acts.csv

COPY (
    SELECT contract_id,
           CASE WHEN pay_date IS NULL THEN NULL
                ELSE to_char(pay_date AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"') END AS pay_date,
           round(pay_sum, 9)::numeric(38, 9) AS pay_sum
    FROM contract_payments
    ORDER BY contract_id, pay_date
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g contract_payments.csv

COPY (
    SELECT tp.id, tp.trd_buy_id, COALESCE(mapping.pseudo_bin, '') AS supplier_bin
    FROM tender_participants tp
    LEFT JOIN benchmark_bin_map mapping ON mapping.bin = tp.supplier_bin
    ORDER BY tp.trd_buy_id, supplier_bin, tp.id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g tender_participants.csv

COPY (
    SELECT DISTINCT ON (mapping.pseudo_bin)
           mapping.pseudo_bin AS bin, 'company-' || mapping.pseudo_bin AS name
    FROM company source
    JOIN benchmark_bin_map mapping ON mapping.bin = source.bin
    ORDER BY mapping.pseudo_bin, source.year DESC, source.pid DESC
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g companies.csv

COPY (
    SELECT region_id, array_to_string(values, ' | ') AS name
    FROM regions ORDER BY region_id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g regions.csv

COPY (SELECT id, name FROM ref_trade_methods ORDER BY id)
TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g trade_methods.csv

COPY (
    SELECT source.indicator, source.signal_id, source.year, source.month,
           source.region_id, mapping.pseudo_bin AS company_bin
    FROM benchmark_source_signals source
    JOIN benchmark_bin_map mapping ON mapping.bin = source.company_bin
    ORDER BY source.indicator, source.signal_id, mapping.pseudo_bin
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g indicator_signals.csv

COPY (
    SELECT source.id, source.contract_id, source.contract_plan_id,
           source.year, source.month, source.region_id,
           COALESCE(customer.pseudo_bin, '') AS customer_bin,
           COALESCE(supplier.pseudo_bin, '') AS supplier_bin,
           source.ref_enstru_code,
           round(source.actual_price, 9)::numeric(38, 9) AS actual_price,
           round(source.enstru_deviation_pct, 9)::numeric(38, 9) AS enstru_deviation_pct,
           round(source.goszakup_deviation_pct, 9)::numeric(38, 9) AS goszakup_deviation_pct
    FROM indicators.anomalous_prices source
    LEFT JOIN benchmark_bin_map customer ON customer.bin = source.customer_bin
    LEFT JOIN benchmark_bin_map supplier ON supplier.bin = source.supplier_bin
    WHERE source.hidden = false
    ORDER BY source.id
) TO STDOUT WITH (FORMAT csv, HEADER true, NULL '\N')
\g anomalous_prices.csv

COPY (
    SELECT dataset, row_count FROM (
        SELECT 'acts'::text AS dataset, count(*)::bigint AS row_count FROM acts
        UNION ALL SELECT 'anomalous_prices', count(*) FROM indicators.anomalous_prices WHERE hidden = false
        UNION ALL SELECT 'companies', count(DISTINCT bin) FROM company WHERE bin <> ''
        UNION ALL SELECT 'contract_payments', count(*) FROM contract_payments
        UNION ALL SELECT 'contract_plans', count(*) FROM contract_plans
        UNION ALL SELECT 'contracts', count(*) FROM contracts
        UNION ALL SELECT 'indicator_signals', count(*) FROM benchmark_source_signals
        UNION ALL SELECT 'regions', count(*) FROM regions
        UNION ALL SELECT 'tender_participants', count(*) FROM tender_participants
        UNION ALL SELECT 'trade_methods', count(*) FROM ref_trade_methods
    ) counts ORDER BY dataset
) TO STDOUT WITH (FORMAT text)
\g snapshot_counts.tsv

COPY (
    SELECT 'postgres_version'::text, current_setting('server_version')
    UNION ALL
    SELECT 'snapshot_utc', to_char(transaction_timestamp() AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS.US"Z"')
) TO STDOUT WITH (FORMAT text)
\g snapshot_metadata.tsv

COMMIT;
