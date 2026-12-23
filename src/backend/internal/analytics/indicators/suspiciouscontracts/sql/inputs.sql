-- One row per scored contract with everything the score reads. Scored are
-- root contracts that are not deleted and are in a status in which review can
-- still prevent harm.
--
-- Like the pairs, this is the query for the contracts of financial year
-- @year, and run.go fills ${build}.suspicious_contracts_inputs from it one
-- year at a time.
WITH candidates AS (
    SELECT *
    FROM ${build}.contracts
    WHERE fin_year = @year
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
      AND ref_contract_status_id IN (190, 290, 310, 345, 450, 455)
)
SELECT
    c.id AS id,
    c.contract_number_sys AS contract_number,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno,
    c.customer_bin AS customer_bin,
    customer.name_ru AS customer_name,
    customer.pid AS customer_pid,
    c.supplier_bin AS supplier_bin,
    supplier.name_ru AS supplier_name,
    supplier.pid AS supplier_pid,
    c.contract_sum AS contract_sum,
    c.fakt_trade_name AS fakt_trade_name,
    c.ref_contract_status_id AS status_id,
    c.region_id AS region_id,
    c.fin_year AS year,
    ifNull(c.crdate, c.last_update_date) AS contract_date,
    c.last_update_date AS last_update_date,
    -- Bidders count only for methods in which suppliers compete.
    CAST(c.fakt_trade_name, 'String') IN (
        'Запрос ценовых предложений',
        'Запрос ценовых предложений (не ГЗ new)',
        'Открытый конкурс',
        'Конкурс по приобретению товаров, связанных с обеспечением питания воспитанников и обучающихся',
        'Конкурс с использованием рейтингово-балльной системы',
        'Тендер',
        'Аукцион',
        'Аукцион (не ГЗ)',
        'Конкурс по приобретению услуг по организации питания воспитанников и обучающихся'
    ) AS competitive_method,
    toInt32(tender.bidder_count) AS bidder_count,
    -- Other root contracts of the same customer and supplier in the year, or
    -- -1 when a party or the year is unknown.
    if(c.customer_bin != '' AND c.supplier_bin != '' AND c.fin_year > 0,
        greatest(toInt32(pair.root_count) - 1, 0), -1) AS siblings_count,
    -- The greater share of the pair, or 0 when a party is unknown: contracts
    -- without a BIN are not contracts of one and the same party.
    if(c.customer_bin != '' AND c.supplier_bin != '',
        greatest(pair.customer_share, pair.supplier_share), 0.) AS concentration,
    composition.contract_id != 0 AS has_composition,
    composition.dumping_percentage AS dumping_percentage,
    composition.sum_increase_percentage AS sum_increase_percentage,
    composition.first_increase_days AS first_increase_days,
    arraySort(arrayConcat(contract_signals.signals, supplier_signals.signals, tender_signals.signals)) AS signals,
    tender.participant_bins AS participant_bins,
    tender.participant_names AS participant_names,
    tender.participant_pids AS participant_pids,
    toInt64(tender.participant_total) AS participant_total
FROM candidates AS c
LEFT JOIN (
    -- Who applied to the tender, one entry per BIN, by name. The list is
    -- capped at 500; `participant_total` tells when it was.
    SELECT
        trd_buy_id,
        countIf(supplier_bin != '') AS bidder_count,
        count() AS participant_total,
        arraySlice(arraySort(groupArray((supplier_name, supplier_bin, pid))), 1, 500) AS listed,
        arrayMap(x -> x.2, listed) AS participant_bins,
        arrayMap(x -> x.1, listed) AS participant_names,
        arrayMap(x -> x.3, listed) AS participant_pids
    FROM (
        SELECT
            p.trd_buy_id AS trd_buy_id,
            p.supplier_bin AS supplier_bin,
            p.supplier_name AS supplier_name,
            company.pid AS pid
        FROM (
            SELECT
                trd_buy_id,
                supplier_bin,
                if(max(supplier_name) != '', max(supplier_name), supplier_bin) AS supplier_name
            FROM ${build}.tender_participants
            WHERE trd_buy_id IN (SELECT trd_buy_id FROM candidates WHERE trd_buy_id != 0)
            GROUP BY trd_buy_id, supplier_bin
        ) AS p
        LEFT JOIN ${build}.companies AS company ON company.bin = p.supplier_bin
    )
    GROUP BY trd_buy_id
) AS tender ON tender.trd_buy_id = c.trd_buy_id
LEFT JOIN (
    SELECT *
    FROM ${build}.suspicious_contracts_pairs
    WHERE fin_year = @year
      AND (customer_bin, supplier_bin) IN (SELECT customer_bin, supplier_bin FROM candidates)
) AS pair ON pair.customer_bin = c.customer_bin AND pair.supplier_bin = c.supplier_bin AND pair.fin_year = c.fin_year
LEFT JOIN ${build}.suspicious_contracts_compositions AS composition ON composition.contract_id = c.id
LEFT JOIN (
    SELECT id, groupArray((factor, reason, detail)) AS signals
    FROM ${build}.suspicious_contracts_signals
    WHERE subject = 'contract'
    GROUP BY id
) AS contract_signals ON contract_signals.id = c.id
LEFT JOIN (
    SELECT bin, groupArray((factor, reason, detail)) AS signals
    FROM ${build}.suspicious_contracts_signals
    WHERE subject = 'supplier'
    GROUP BY bin
) AS supplier_signals ON supplier_signals.bin = c.supplier_bin
LEFT JOIN (
    SELECT id, groupArray((factor, reason, detail)) AS signals
    FROM ${build}.suspicious_contracts_signals
    WHERE subject = 'tender'
    GROUP BY id
) AS tender_signals ON tender_signals.id = c.trd_buy_id
LEFT JOIN ${build}.companies AS customer ON customer.bin = c.customer_bin
LEFT JOIN ${build}.companies AS supplier ON supplier.bin = c.supplier_bin
-- Rows carry names, reasons, and bidder lists, so memory follows the number
-- of threads and the size of the blocks read and written.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 32768, min_insert_block_size_bytes = 33554432
