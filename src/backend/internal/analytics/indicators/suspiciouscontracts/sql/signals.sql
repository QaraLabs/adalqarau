-- Review priority of contracts, algorithm version 3: a score from 0 to 100
-- that orders root contracts for human review, the factors it is made of, and
-- the reasons shown with it. A score is not a finding.
--
-- The files of this directory run in the order run.go gives them. The first
-- four load what the score reads: signals of other indicators, the
-- discount-then-growth evidence, how often a customer and a supplier contract
-- with each other, and one row per contract with all of it. The last computes
-- the score from that row without any further join.

-- Signals of other indicators that concern a contract, its supplier, or its
-- tender. They are context: they carry no weight, are listed in the factor
-- breakdown, and their reasons fill the reasons shown when weighted factors
-- leave room. One row per subject and indicator; several rows of an indicator
-- for the same subject are summarised by the greatest value of each measure.
--
-- `detail` says the same as `reason` without its wording, as JSON: see
-- the column reason_details in module.go.
CREATE OR REPLACE TABLE ${build}.suspicious_contracts_signals
ENGINE = MergeTree
ORDER BY (subject, id, bin, factor)
AS
WITH
    -- A measure with one decimal, halves rounded up. The small addend keeps a
    -- value that is a half in decimal from falling below it in binary.
    x -> printf('%.1f', floor(x * 10 + 0.5 + 1e-9) / 10) AS one_decimal,
    -- The driver reads braces around a colon in one line as a parameter.
    (code, numbers) -> concat(
        '{"code":"', code,
        '","numbers":', toJSONString(numbers), '}') AS detail_json
SELECT
    'contract' AS subject,
    contract_id AS id,
    '' AS bin,
    'direct_award_concentration' AS factor,
    concat('Концентрация прямых договоров: доля поставщика ', one_decimal(max(supplier_share) * 100),
        '%, договоров ', toString(max(supplier_contract_count))) AS reason,
    detail_json('direct_award_concentration', map(
        'share', toFloat64(max(supplier_share)),
        'contract_count', toFloat64(max(supplier_contract_count)))) AS detail
FROM ${build}.direct_award_concentration
ARRAY JOIN contract_ids AS contract_id
GROUP BY contract_id
UNION ALL
SELECT
    'contract',
    contract_id,
    '',
    'repeated_need',
    concat('Повторная оплата одной потребности: договоров ', toString(max(contract_count)),
        ', поставщиков ', toString(max(supplier_count))),
    detail_json('repeated_need', map(
        'contract_count', toFloat64(max(contract_count)),
        'supplier_count', toFloat64(max(supplier_count))))
FROM ${build}.repeated_need
ARRAY JOIN contract_ids AS contract_id
GROUP BY contract_id
UNION ALL
SELECT
    'contract',
    contract_id,
    '',
    'multi_supplier_fragmentation',
    concat('Дробление между поставщиками: договоров ', toString(max(contract_count)),
        ', поставщиков ', toString(max(supplier_count)),
        ', сумма ', toString(toInt64(floor(max(total_sum) + 0.5))), ' ₸'),
    detail_json('multi_supplier_fragmentation', map(
        'contract_count', toFloat64(max(contract_count)),
        'supplier_count', toFloat64(max(supplier_count)),
        'sum', toFloat64(max(total_sum))))
FROM ${build}.multi_supplier_fragmentation
ARRAY JOIN contract_ids AS contract_id
GROUP BY contract_id
UNION ALL
SELECT
    'contract',
    contract_id,
    '',
    'payment_without_act',
    concat('Оплата без сведений об акте: оплачено ', one_decimal(max(paid_share) * 100),
        '%, покрытие актами в группе ', one_decimal(max(act_coverage) * 100), '%'),
    detail_json('payment_without_act', map(
        'share', toFloat64(max(paid_share)),
        'act_coverage', toFloat64(max(act_coverage))))
FROM ${build}.payment_without_act
GROUP BY contract_id
UNION ALL
SELECT
    'supplier',
    toInt64(0),
    supplier_bin,
    'shared_supplier_contacts',
    concat('Общие контакты поставщиков: типы ', arrayStringConcat(arraySort(groupUniqArray(contact_type)), ', '),
        ', группа до ', toString(max(group_size)), ' поставщиков'),
    -- The only reason that names something beside numbers.
    concat('{"code":"shared_supplier_contacts","numbers":{"supplier_count":', toString(max(group_size)),
        '},"contact_types":', toJSONString(arraySort(groupUniqArray(CAST(contact_type, 'String')))), '}')
FROM ${build}.shared_supplier_contacts
GROUP BY supplier_bin
UNION ALL
SELECT
    'tender',
    trd_buy_id,
    '',
    'collusive_competition',
    concat('Устойчивая группа участников: совместных тендеров ', toString(max(joint_tender_count)),
        ', победителей ', toString(max(distinct_winner_count)),
        ', смен победителя ', toString(max(winner_switch_count))),
    detail_json('collusive_competition', map(
        'tender_count', toFloat64(max(joint_tender_count)),
        'winner_count', toFloat64(max(distinct_winner_count)),
        'winner_switch_count', toFloat64(max(winner_switch_count))))
FROM ${build}.joint_bidders_collusion
ARRAY JOIN joint_tender_ids AS trd_buy_id
GROUP BY trd_buy_id
