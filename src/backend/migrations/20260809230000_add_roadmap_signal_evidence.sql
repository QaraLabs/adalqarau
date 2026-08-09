-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION indicators.contract_roadmap_signals(
    target_contract_id BIGINT,
    target_tender_id BIGINT,
    target_supplier_bin TEXT
) RETURNS JSONB
LANGUAGE SQL
STABLE
AS $$
SELECT COALESCE(JSONB_AGG(item.signal ORDER BY item.signal ->> 'factor'), '[]'::jsonb)
FROM (
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'direct_award_concentration',
        'reason', FORMAT(
            'Концентрация прямых договоров: доля поставщика %s%%, договоров %s',
            ROUND(MAX(d.supplier_share) * 100, 1), MAX(d.supplier_contract_count)
        )
    ) AS signal
    FROM indicators.direct_award_concentration d
    WHERE d.hidden = false AND d.contract_ids @> ARRAY[target_contract_id]
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'repeated_need',
        'reason', FORMAT(
            'Повторная оплата одной потребности: договоров %s, поставщиков %s',
            MAX(r.contract_count), MAX(r.supplier_count)
        )
    )
    FROM indicators.repeated_need r
    WHERE r.hidden = false AND r.contract_ids @> ARRAY[target_contract_id]
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'multi_supplier_fragmentation',
        'reason', FORMAT(
            'Дробление между поставщиками: договоров %s, поставщиков %s, сумма %s ₸',
            MAX(f.contract_count), MAX(f.supplier_count), ROUND(MAX(f.total_sum), 0)
        )
    )
    FROM indicators.multi_supplier_fragmentation f
    WHERE f.hidden = false AND f.contract_ids @> ARRAY[target_contract_id]
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'payment_without_act',
        'reason', FORMAT(
            'Оплата без сведений об акте: оплачено %s%%, покрытие актами в группе %s%%',
            ROUND(MAX(p.paid_share) * 100, 1), ROUND(MAX(p.act_coverage) * 100, 1)
        )
    )
    FROM indicators.payment_without_act p
    WHERE p.hidden = false AND p.contract_id = target_contract_id
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'shared_supplier_contacts',
        'reason', FORMAT(
            'Общие контакты поставщиков: типы %s, группа до %s поставщиков',
            STRING_AGG(DISTINCT s.contact_type, ', ' ORDER BY s.contact_type), MAX(s.group_size)
        )
    )
    FROM indicators.shared_supplier_contacts s
    WHERE s.hidden = false AND s.supplier_bin = target_supplier_bin
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'anomalous_prepayment',
        'reason', FORMAT(
            'Аномальная предоплата: %s%%, робастное отклонение %s%s',
            ROUND(MAX(a.prepayment_percentage), 1), ROUND(MAX(a.robust_deviation), 1),
            CASE WHEN BOOL_OR(a.first_payment_within_15_days) THEN ', платёж в первые 15 дней' ELSE '' END
        )
    )
    FROM indicators.anomalous_prepayment a
    WHERE a.hidden = false AND a.contract_id = target_contract_id
    HAVING COUNT(*) > 0

    UNION ALL
    SELECT JSONB_BUILD_OBJECT(
        'factor', 'collusive_competition',
        'reason', FORMAT(
            'Устойчивая группа участников: совместных тендеров %s, победителей %s, смен победителя %s',
            MAX(c.joint_tender_count), MAX(c.distinct_winner_count), MAX(c.winner_switch_count)
        )
    )
    FROM partnerships.joint_bidders_collusion_active c
    WHERE c.joint_tender_ids @> ARRAY[target_tender_id]
    HAVING COUNT(*) > 0
) item;
$$;
-- +goose StatementEnd

-- +goose Down
DROP FUNCTION IF EXISTS indicators.contract_roadmap_signals(BIGINT, BIGINT, TEXT);
