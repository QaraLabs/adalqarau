-- Customer and supplier pairs whose payments in one calendar year, region,
-- and trade method concentrate in December: the December share of the amount
-- paid is at least @december_share_threshold, over at least
-- @min_payment_count payments worth at least @min_total_sum in total.
--
-- A payment counts when it is positive, belongs to a root contract of the
-- one-year purchase type, and is dated from the year 2000 up to, but not
-- including, the instant @as_of_exclusive (Unix seconds; the API passes the
-- start of the next day in Asia/Almaty, so payments entered with a future
-- date are left out). Year and month are those of the payment in Asia/Almaty.
--
-- The step works from narrow rows to wide ones to stay small in memory:
-- counted payments, then their totals per contract and year with the group
-- each belongs to, and only then the groups that qualify. The first two
-- helpers are made of single contracts and are computed one range of
-- contracts at a time; the groups are aggregated in the order they are
-- stored.

-- Helper: every counted payment.
CREATE OR REPLACE TABLE ${build}.seasonal_year_end_spike_base
ENGINE = MergeTree
ORDER BY (contract_id, ordinal)
AS
SELECT
    contract_id,
    ordinal,
    -- The snapshot keeps only payments that have a date.
    assumeNotNull(pay_date) AS pay_date,
    pay_sum,
    toYear(toTimeZone(assumeNotNull(pay_date), 'Asia/Almaty')) AS year,
    toMonth(toTimeZone(assumeNotNull(pay_date), 'Asia/Almaty')) = 12 AS in_december
FROM ${build}.contract_payments
WHERE contract_id BETWEEN @contract_from AND @contract_to
  AND pay_sum > 0
  AND pay_date >= toDateTime('2000-01-01 00:00:00', 'Asia/Almaty')
  AND pay_date < fromUnixTimestamp(toInt64(@as_of_exclusive))
  AND contract_id IN (
      SELECT id
      FROM ${build}.contracts
      WHERE id BETWEEN @contract_from AND @contract_to
        AND id = root_id
        AND parent_id = 0
        AND ref_contract_year_type_id = 1
        AND ref_contract_type_id = 1
  );

-- Helper: what each contract was paid in each year, with the group the
-- contract belongs to. Contracts are the streamed side of the join because
-- their rows are wide; the totals are a few numbers per contract.
CREATE OR REPLACE TABLE ${build}.seasonal_year_end_spike_contracts
ENGINE = MergeTree
ORDER BY (evidence_key, contract_id)
AS
SELECT
    -- The same key PostgreSQL stored, so a group keeps its identity.
    lower(hex(MD5(concat(
        c.customer_bin, '|', c.supplier_bin, '|', toString(c.region_id), '|',
        toString(p.year), '|', c.fakt_trade_name
    )))) AS evidence_key,
    c.customer_bin AS customer_bin,
    c.supplier_bin AS supplier_bin,
    c.region_id AS region_id,
    p.year AS year,
    c.fakt_trade_name AS fakt_trade_name,
    c.id AS contract_id,
    c.contract_number_sys AS contract_number_sys,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    p.payment_sum AS payment_sum,
    p.december_sum AS december_sum,
    p.payment_count AS payment_count,
    p.december_payment_count AS december_payment_count
FROM ${build}.contracts AS c
INNER JOIN (
    SELECT
        contract_id,
        year,
        toDecimal128(sum(pay_sum), 2) AS payment_sum,
        toDecimal128(sumIf(pay_sum, in_december), 2) AS december_sum,
        count() AS payment_count,
        countIf(in_december) AS december_payment_count
    FROM ${build}.seasonal_year_end_spike_base
    WHERE contract_id BETWEEN @contract_from AND @contract_to
    GROUP BY contract_id, year
) AS p ON p.contract_id = c.id
WHERE c.id BETWEEN @contract_from AND @contract_to
-- Both sides are stored by contract and are merged in that order. Within a
-- range the totals are few enough to aggregate in memory; aggregating them
-- in order took two hundred times as long.
SETTINGS join_algorithm = 'full_sorting_merge';

-- One row per qualifying group. Names, the contracts behind the group, and
-- their tender references are stored on the row so that reads never join.
-- Groups are tested on their key alone first, so that names and lists are
-- built only for the few that qualify.
CREATE OR REPLACE TABLE ${build}.seasonal_year_end_spike
ENGINE = MergeTree
ORDER BY evidence_key
AS
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(g.evidence_key), 11)) AS id,
    g.evidence_key AS evidence_key,
    g.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    g.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    g.year AS year,
    g.region_id AS region_id,
    g.fakt_trade_name AS fakt_trade_name,
    toFloat64(g.total) AS total_sum,
    toFloat64(g.december) AS december_sum,
    toFloat64(toDecimal128(g.december, 12) / g.total) AS december_share,
    -- What an average month of the rest of the year received.
    toFloat64(g.total - g.december) / 11 AS average_month_sum,
    g.payments AS payment_count,
    g.december_payments AS december_payment_count,
    g.contracts AS contract_count,
    g.contract_ids AS contract_ids,
    g.trd_buy_ids AS trd_buy_ids,
    g.trd_buy_number_annos AS trd_buy_number_annos
FROM (
    SELECT
        evidence_key,
        any(customer_bin) AS customer_bin,
        any(supplier_bin) AS supplier_bin,
        any(region_id) AS region_id,
        any(year) AS year,
        any(fakt_trade_name) AS fakt_trade_name,
        toDecimal128(sum(payment_sum), 2) AS total,
        toDecimal128(sum(december_sum), 2) AS december,
        sum(payment_count) AS payments,
        sum(december_payment_count) AS december_payments,
        count() AS contracts,
        arraySort(groupArray(contract_id)) AS contract_ids,
        arraySort(groupUniqArrayIf(trd_buy_id, trd_buy_id != 0)) AS trd_buy_ids,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS trd_buy_number_annos
    FROM ${build}.seasonal_year_end_spike_contracts
    WHERE evidence_key IN (
        SELECT evidence_key
        FROM ${build}.seasonal_year_end_spike_contracts
        GROUP BY evidence_key
        HAVING sum(payment_sum) >= toDecimal128(@min_total_sum, 2)
           AND sum(payment_count) >= @min_payment_count
           -- The share is compared without dividing, in exact decimal
           -- arithmetic, so a group exactly at the threshold is included.
           AND toDecimal128(sum(december_sum), 2) >= toDecimal128(@december_share_threshold, 6) * toDecimal128(sum(payment_sum), 2)
    )
    GROUP BY evidence_key
) AS g
LEFT JOIN ${build}.companies AS customer ON customer.bin = g.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = g.supplier_bin
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000;

-- Evidence: every counted payment of a qualifying group, with its contract
-- and what that contract was paid in the group.
CREATE OR REPLACE TABLE ${build}.seasonal_year_end_spike_payments
ENGINE = MergeTree
ORDER BY (evidence_key, contract_id, ordinal)
AS
SELECT
    c.evidence_key AS evidence_key,
    c.region_id AS region_id,
    c.year AS year,
    c.contract_id AS contract_id,
    c.contract_number_sys AS contract_number_sys,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    toFloat64(c.payment_sum) AS contract_payment_sum,
    b.ordinal AS ordinal,
    b.pay_date AS pay_date,
    toFloat64(b.pay_sum) AS pay_sum,
    b.in_december AS in_december
FROM ${build}.seasonal_year_end_spike_base AS b
INNER JOIN (
    SELECT *
    FROM ${build}.seasonal_year_end_spike_contracts
    WHERE evidence_key IN (SELECT evidence_key FROM ${build}.seasonal_year_end_spike)
) AS c ON c.contract_id = b.contract_id AND c.year = b.year
