-- Review priority of contracts, algorithm version 2: a score from 0 to 100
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
CREATE OR REPLACE TABLE ${build}.suspicious_contracts_signals
ENGINE = MergeTree
ORDER BY (subject, id, bin, factor)
AS
WITH
    -- A measure with one decimal, halves rounded up. The small addend keeps a
    -- value that is a half in decimal from falling below it in binary.
    x -> printf('%.1f', floor(x * 10 + 0.5 + 1e-9) / 10) AS one_decimal
SELECT
    'contract' AS subject,
    contract_id AS id,
    '' AS bin,
    'direct_award_concentration' AS factor,
    concat('Концентрация прямых договоров: доля поставщика ', one_decimal(max(supplier_share) * 100),
        '%, договоров ', toString(max(supplier_contract_count))) AS reason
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
        ', поставщиков ', toString(max(supplier_count)))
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
        ', сумма ', toString(toInt64(floor(max(total_sum) + 0.5))), ' ₸')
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
        '%, покрытие актами в группе ', one_decimal(max(act_coverage) * 100), '%')
FROM ${build}.payment_without_act
GROUP BY contract_id
UNION ALL
SELECT
    'contract',
    contract_id,
    '',
    'anomalous_prepayment',
    concat('Аномальная предоплата: ', one_decimal(max(prepayment_percentage)),
        '%, робастное отклонение ', one_decimal(max(robust_deviation)),
        if(max(first_payment_within_window) != 0, ', платёж в первые 15 дней', ''))
FROM ${build}.anomalous_prepayment
GROUP BY contract_id
UNION ALL
SELECT
    'supplier',
    toInt64(0),
    supplier_bin,
    'shared_supplier_contacts',
    concat('Общие контакты поставщиков: типы ', arrayStringConcat(arraySort(groupUniqArray(contact_type)), ', '),
        ', группа до ', toString(max(group_size)), ' поставщиков')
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
        ', смен победителя ', toString(max(winner_switch_count)))
FROM ${build}.joint_bidders_collusion
ARRAY JOIN joint_tender_ids AS trd_buy_id
GROUP BY trd_buy_id
