-- The score. Each weighted factor has a value from 0 to 100 and may be
-- unavailable, which is different from zero: the evidence is missing. The
-- score is the sum of value times weight over the available factors, divided
-- by the sum of all four weights, so missing evidence cannot inflate what
-- remains. It is rounded to a whole number, halves up. The shares add up to
-- at most one, so it cannot leave 0 to 100. Arithmetic is in double precision
-- in the order written: a score a half short of a whole number depends on it.
CREATE OR REPLACE TABLE ${build}.suspicious_contracts
ENGINE = MergeTree
ORDER BY id
AS
WITH
    toFloat64(@weight_low_competition) AS weight_competition,
    toFloat64(@weight_fragmentation_risk) AS weight_recurrence,
    toFloat64(@weight_link_concentration) AS weight_concentration,
    toFloat64(@weight_dumping_early_sum_increase) AS weight_composition,
    if(weight_competition > 0, weight_competition, 0.)
        + if(weight_recurrence > 0, weight_recurrence, 0.)
        + if(weight_concentration > 0, weight_concentration, 0.)
        + if(weight_composition > 0, weight_composition, 0.) AS configured_weight,
    -- Rounds a number that is not negative to a whole one, halves up.
    x -> if(x - floor(x) >= 0.5, floor(x) + 1, floor(x)) AS round_half_up,
    x -> round_half_up(x * 100) / 100 AS two_decimals,
    -- The share of a factor in the score; nothing when it is unavailable.
    (weight, available) -> if(available AND weight > 0 AND configured_weight > 0, weight / configured_weight, 0.) AS share_of,
    (factor, share, value, contribution, available) -> concat(
        '{"factor":"', factor,
        '","weight":', toString(two_decimals(share)),
        ',"value":', toString(value),
        ',"contribution":', toString(two_decimals(contribution)),
        ',"available":', if(available, 'true', 'false'), '}') AS factor_json,
    -- A reason without its wording; see reason_details in module.go.
    -- The driver reads braces around a colon in one line as a parameter.
    (code, numbers) -> concat(
        '{"code":"', code,
        '","numbers":', toJSONString(numbers), '}') AS detail_json
SELECT
    id,
    toString(id) AS id_text,
    contract_number,
    trd_buy_id,
    toString(trd_buy_id) AS trd_buy_id_text,
    trd_buy_number_anno,
    customer_bin,
    customer_name,
    customer_pid,
    supplier_bin,
    supplier_name,
    supplier_pid,
    toFloat64(contract_sum) AS contract_sum,
    fakt_trade_name,
    status_id,
    region_id,
    year,
    contract_date,
    last_update_date,
    toInt32(round_half_up(
        competition_contribution + recurrence_contribution + concentration_contribution + composition_contribution
    )) AS score,
    multiIf(
        NOT (competition_available OR recurrence_available OR concentration_available OR composition_available), 'unknown',
        score >= @threshold_high, 'high',
        score >= @threshold_medium, 'medium',
        'low') AS risk_level,
    toInt32(4) AS algorithm_version,
    if(notEmpty(found_reasons), found_reasons, [if(
        competition_available OR recurrence_available OR concentration_available OR composition_available,
        ('Явные риск-факторы не выявлены', detail_json('no_risk_factors', map())),
        ('Недостаточно данных для оценки риска', detail_json('insufficient_data', map())))]) AS shown_reasons,
    arrayMap(x -> x.1, shown_reasons) AS top_reasons,
    concat('[', arrayStringConcat(arrayMap(x -> x.2, shown_reasons), ','), ']') AS reason_details,
    concat('[', arrayStringConcat(arrayConcat([
        factor_json('low_competition', competition_share, competition_value, competition_contribution, competition_available),
        -- Retired: a contract's executed amount says nothing about market
        -- price. The entry stays for readers of the breakdown.
        factor_json('price_deviation', 0., 0, 0., false),
        factor_json('fragmentation_risk', recurrence_share, recurrence_value, recurrence_contribution, recurrence_available),
        factor_json('link_concentration', concentration_share, concentration_value, concentration_contribution, concentration_available),
        factor_json('dumping_early_sum_increase', composition_share, composition_value, composition_contribution, composition_available)
    ], arrayMap(x -> factor_json(x.1, 0., 100, 0., true), signals)), ','), ']') AS factor_breakdown,
    participant_count,
    siblings_count,
    concentration,
    if(composition_available, dumping_percentage, 0.) AS dumping_percentage,
    if(composition_available, sum_increase_percentage, 0.) AS sum_increase_percentage,
    if(composition_available, first_increase_days, 0) AS first_increase_days,
    arrayMap(x -> x.1, signals) AS signal_factors,
    participant_bins,
    participant_names,
    participant_pids,
    participant_total
FROM (
    SELECT
        *,
        share_of(weight_competition, competition_available) AS competition_share,
        share_of(weight_recurrence, recurrence_available) AS recurrence_share,
        share_of(weight_concentration, concentration_available) AS concentration_share,
        share_of(weight_composition, composition_available) AS composition_share,
        competition_share * competition_value AS competition_contribution,
        recurrence_share * recurrence_value AS recurrence_contribution,
        concentration_share * concentration_value AS concentration_contribution,
        composition_share * composition_value AS composition_contribution,
        -- Contribution, position in the breakdown, reason, availability, value.
        [
            (competition_contribution, 1, competition_reason, competition_available, competition_value),
            (recurrence_contribution, 3, recurrence_reason, recurrence_available, recurrence_value),
            (concentration_contribution, 4, concentration_reason, concentration_available, concentration_value),
            (composition_contribution, 5, composition_reason, composition_available, composition_value)
        ] AS weighted,
        -- Up to three reasons: weighted factors by contribution, then those
        -- that have a value but no weight, then signals of other indicators.
        arraySlice(arrayDistinct(arrayConcat(
            arrayMap(x -> x.3, arraySort(x -> (-x.1, x.2), arrayFilter(x -> x.4 AND x.1 > 0, weighted))),
            arrayMap(x -> x.3, arrayFilter(x -> x.4 AND x.5 > 0 AND x.1 <= 0, weighted)),
            arrayMap(x -> (x.2, x.3), signals)
        )), 1, 3) AS found_reasons
    FROM (
        SELECT
            *,
            -- Low competition: distinct bidders of a tender held by a
            -- competitive method. No captured bidder is missing evidence.
            if(competitive_method, bidder_count, 0) AS participant_count,
            trd_buy_id > 0 AND participant_count > 0 AS competition_available,
            toInt32(multiIf(participant_count = 1, 100, participant_count = 2, 70, participant_count = 3, 40, 0)) AS competition_value,
            multiIf(
                participant_count <= 1, 'Единственный участник закупки',
                participant_count = 2, 'Очень низкая конкуренция: 2 участника',
                'Сниженная конкуренция среди участников') AS competition_text,
            (competition_text, detail_json('low_competition', map(
                'participant_count', toFloat64(participant_count)))) AS competition_reason,

            -- Repeated contracts of the same customer and supplier in the
            -- year: recurrence, not a finding of unlawful splitting.
            siblings_count >= 0 AS recurrence_available,
            toInt32(multiIf(siblings_count >= 5, 100, siblings_count >= 3, 70, siblings_count >= 2, 40, 0)) AS recurrence_value,
            if(siblings_count + 1 <= 2,
                'Признаков дробления закупки не обнаружено',
                concat('Повторные договоры заказчика и поставщика: ', toString(siblings_count + 1), ' за год')) AS recurrence_text,
            (recurrence_text, detail_json('fragmentation_risk', map(
                'contract_count', toFloat64(siblings_count + 1)))) AS recurrence_reason,

            -- Relationship concentration. `concentration` is the greater of
            -- the pair's shares, from 0 to 1, and the bands are 40, 60, and
            -- 80 percent of it. Version 2 compared the share with 40, 60, and
            -- 80 as if it were a percentage, so the factor was available but
            -- never contributed; version 3 compares it on its own scale.
            -- Version 4 leaves pairs with an unknown party out; see inputs.sql.
            concentration > 0 AS concentration_available,
            toInt32(multiIf(concentration >= 0.8, 100, concentration >= 0.6, 70, concentration >= 0.4, 40, 0)) AS concentration_value,
            if(concentration <= 0,
                'Высокая концентрация связей не выявлена',
                printf('Высокая концентрация связки заказчик-поставщик: %.1f%%', concentration * 100)) AS concentration_text,
            (concentration_text, detail_json('link_concentration', map(
                'share', concentration))) AS concentration_reason,

            -- Discount followed by early growth of the sum.
            has_composition AND dumping_percentage >= 20 AND sum_increase_percentage >= 15
                AND first_increase_days >= 0 AND first_increase_days <= 120 AS composition_available,
            toInt32(if(composition_available, 100, 0)) AS composition_value,
            printf('Демпинг %.1f%%, рост суммы %.1f%% через %d дн.',
                dumping_percentage, sum_increase_percentage, first_increase_days) AS composition_text,
            (composition_text, detail_json('dumping_early_sum_increase', map(
                'discount_percentage', toFloat64(dumping_percentage),
                'increase_percentage', toFloat64(sum_increase_percentage),
                'days', toFloat64(first_increase_days)))) AS composition_reason
        FROM ${build}.suspicious_contracts_inputs
    )
)
-- Rows carry names, reasons, and bidder lists, so memory follows the number
-- of threads and the size of the blocks read and written.
SETTINGS max_threads = 2, max_block_size = 8192,
    min_insert_block_size_rows = 32768, min_insert_block_size_bytes = 33554432
