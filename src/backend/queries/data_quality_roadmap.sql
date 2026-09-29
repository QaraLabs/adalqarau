-- name: ProcessPaymentWithoutAct :one
WITH acts_presence AS MATERIALIZED (
    SELECT DISTINCT COALESCE(NULLIF(c.root_id, 0), c.id) AS root_id
    FROM acts a
    INNER JOIN contracts c ON c.id = a.contract_id
    WHERE a.is_deleted = 0
), method_coverage AS MATERIALIZED (
    SELECT
        c.fin_year,
        c.fakt_trade_name,
        COUNT(*)::integer AS coverage_contract_count,
        COUNT(a.root_id)::integer AS coverage_act_contract_count,
        COUNT(a.root_id)::numeric / NULLIF(COUNT(*), 0) AS act_coverage
    FROM contracts c
    LEFT JOIN acts_presence a ON a.root_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.deleted = 0
    GROUP BY c.fin_year, c.fakt_trade_name
    HAVING COUNT(*) >= sqlc.arg('min_cell_contracts')::bigint
        AND COUNT(a.root_id)::numeric / NULLIF(COUNT(*), 0)
            >= sqlc.arg('act_coverage_threshold')::numeric
), payments AS MATERIALIZED (
    SELECT
        contract_id,
        MIN(pay_date) FILTER (WHERE pay_date IS NOT NULL AND pay_sum > 0)
            AS first_payment_date,
        SUM(pay_sum) AS paid_sum
    FROM contract_payments
    GROUP BY contract_id
), valid AS MATERIALIZED (
    SELECT
        md5(CONCAT_WS('|', 'payment_without_act', c.id)) AS evidence_key,
        c.id AS contract_id,
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        c.region_id,
        c.fakt_trade_name,
        COALESCE(tru.code, '') AS ref_enstru_code,
        COALESCE(tru.name, '') AS ref_enstru_name,
        COALESCE(tru.unit, '') AS ref_units_code,
        c.contract_sum,
        p.paid_sum,
        p.paid_sum / NULLIF(c.contract_sum, 0) AS paid_share,
        p.first_payment_date,
        EXTRACT(EPOCH FROM (p.first_payment_date - COALESCE(c.sign_date, c.crdate))) / 86400.0
            AS first_payment_days,
        mc.act_coverage,
        mc.coverage_contract_count,
        mc.coverage_act_contract_count,
        jsonb_build_object(
            'contract_id', c.id,
            'first_payment_days', EXTRACT(EPOCH FROM (p.first_payment_date - COALESCE(c.sign_date, c.crdate))) / 86400.0,
            'paid_share', p.paid_sum / NULLIF(c.contract_sum, 0),
            'act_coverage', mc.act_coverage,
            'coverage_contract_count', mc.coverage_contract_count,
            'coverage_act_contract_count', mc.coverage_act_contract_count
        ) AS evidence
    FROM contracts c
    INNER JOIN payments p ON p.contract_id = c.id
    INNER JOIN method_coverage mc
        ON mc.fin_year = c.fin_year
        AND mc.fakt_trade_name = c.fakt_trade_name
    LEFT JOIN acts_presence a ON a.root_id = c.id
    LEFT JOIN LATERAL (
        SELECT MIN(TRIM(cp.ref_enstru_code)) code,
            MIN(COALESCE(NULLIF(cp.desc_ru, ''), NULLIF(cp.extra_desc_ru, ''), '')) name,
            MIN(COALESCE(cp.ref_units_code, '')) unit
        FROM contract_plans cp
        WHERE cp.contract_id = c.id
            AND COALESCE(cp.is_deleted, 0) = 0
            AND COALESCE(cp.is_active, 1) <> 0
            AND TRIM(COALESCE(cp.ref_enstru_code, '')) <> ''
        HAVING COUNT(DISTINCT (
            TRIM(cp.ref_enstru_code), COALESCE(cp.ref_units_code, '')
        )) = 1
    ) tru ON true
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.deleted = 0
        AND c.contract_sum >= sqlc.arg('minimum_contract_sum')::numeric
        AND p.paid_sum > 0
        AND a.root_id IS NULL
        AND (
            (
                p.first_payment_date IS NOT NULL
                AND COALESCE(c.sign_date, c.crdate) IS NOT NULL
                AND p.first_payment_date >= COALESCE(c.sign_date, c.crdate)
                AND p.first_payment_date <= COALESCE(c.sign_date, c.crdate)
                    + make_interval(days => sqlc.arg('early_payment_days')::int)
            )
            OR p.paid_sum >= c.contract_sum * sqlc.arg('paid_share_threshold')::numeric
        )
), hidden AS (
    UPDATE indicators.payment_without_act d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
), inserted AS (
    INSERT INTO indicators.payment_without_act (
        evidence_key,
        evidence,
        contract_id,
        customer_bin,
        supplier_bin,
        fin_year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        contract_sum,
        paid_sum,
        paid_share,
        first_payment_date,
        first_payment_days,
        act_coverage,
        coverage_contract_count,
        coverage_act_contract_count,
        hidden,
        calculated_at
    )
    SELECT
        evidence_key,
        evidence,
        contract_id,
        customer_bin,
        supplier_bin,
        fin_year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_enstru_name,
        ref_units_code,
        contract_sum,
        paid_sum,
        paid_share,
        first_payment_date,
        first_payment_days,
        act_coverage,
        coverage_contract_count,
        coverage_act_contract_count,
        false,
        NOW()
    FROM valid
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_id = EXCLUDED.contract_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        fin_year = EXCLUDED.fin_year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        ref_units_code = EXCLUDED.ref_units_code,
        contract_sum = EXCLUDED.contract_sum,
        paid_sum = EXCLUDED.paid_sum,
        paid_share = EXCLUDED.paid_share,
        first_payment_date = EXCLUDED.first_payment_date,
        first_payment_days = EXCLUDED.first_payment_days,
        act_coverage = EXCLUDED.act_coverage,
        coverage_contract_count = EXCLUDED.coverage_contract_count,
        coverage_act_contract_count = EXCLUDED.coverage_act_contract_count,
        hidden = false,
        calculated_at = NOW()
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetPaymentWithoutActLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.payment_without_act
WHERE hidden = false;

-- name: ProcessSharedSupplierContacts :one
WITH supplier_bins AS MATERIALIZED (
    SELECT DISTINCT supplier_bin
    FROM contracts
    WHERE supplier_bin <> ''
        AND id = root_id
        AND parent_id = 0
), supplier_addresses AS MATERIALIZED (
    SELECT DISTINCT ON (supplier_bin)
        supplier_bin,
        TRIM(supplier_legal_address) AS legal_address
    FROM contracts
    WHERE supplier_bin <> ''
        AND supplier_legal_address <> ''
        AND id = root_id
        AND parent_id = 0
    ORDER BY supplier_bin, COALESCE(last_update_date, crdate) DESC, id DESC
), contacts AS MATERIALIZED (
    SELECT
        co.bin AS supplier_bin,
        'email'::text AS contact_type,
        LOWER(TRIM(co.email)) AS normalized_contact
    FROM supplier_bins s
    INNER JOIN company co ON co.bin = s.supplier_bin
    WHERE TRIM(co.email) <> ''
    UNION ALL
    SELECT
        co.bin AS supplier_bin,
        'phone'::text AS contact_type,
        REGEXP_REPLACE(co.phone, '[^0-9]', '', 'g') AS normalized_contact
    FROM supplier_bins s
    INNER JOIN company co ON co.bin = s.supplier_bin
    WHERE LENGTH(REGEXP_REPLACE(co.phone, '[^0-9]', '', 'g')) IN (10, 11)
    UNION ALL
    SELECT
        co.bin AS supplier_bin,
        'domain'::text AS contact_type,
        LOWER(SPLIT_PART(SPLIT_PART(REGEXP_REPLACE(
            REGEXP_REPLACE(TRIM(domain_source), '^[a-z][a-z0-9+.-]*://', '', 'i'),
            '^www\.', '', 'i'
        ), '/', 1), ':', 1)) AS normalized_contact
    FROM supplier_bins s
    INNER JOIN company co ON co.bin = s.supplier_bin
    CROSS JOIN LATERAL (VALUES
        (co.website),
        (SPLIT_PART(co.email, '@', 2))
    ) AS domains(domain_source)
    WHERE TRIM(domain_source) <> ''
    UNION ALL
    SELECT
        a.supplier_bin,
        'address'::text AS contact_type,
        LOWER(REGEXP_REPLACE(a.legal_address, '\s+', ' ', 'g')) AS normalized_contact
    FROM supplier_addresses a
), contact_groups AS MATERIALIZED (
    SELECT
        contact_type,
        normalized_contact,
        ARRAY_AGG(DISTINCT supplier_bin ORDER BY supplier_bin) AS supplier_bins
    FROM contacts
    GROUP BY contact_type, normalized_contact
    HAVING COUNT(DISTINCT supplier_bin) BETWEEN 2 AND 10
), valid_pairs AS MATERIALIZED (
    SELECT DISTINCT
        cg.contact_type,
        cg.normalized_contact,
        member.supplier_bin,
        related.related_supplier_bin
    FROM contact_groups cg
    CROSS JOIN LATERAL UNNEST(cg.supplier_bins) AS member(supplier_bin)
    CROSS JOIN LATERAL UNNEST(cg.supplier_bins) AS related(related_supplier_bin)
    WHERE member.supplier_bin <> related.related_supplier_bin
        AND cg.contact_type <> 'address'
    UNION ALL
    SELECT DISTINCT
        cg.contact_type,
        cg.normalized_contact,
        member.supplier_bin,
        related.related_supplier_bin
    FROM contact_groups cg
    CROSS JOIN LATERAL UNNEST(cg.supplier_bins) AS member(supplier_bin)
    CROSS JOIN LATERAL UNNEST(cg.supplier_bins) AS related(related_supplier_bin)
    WHERE member.supplier_bin <> related.related_supplier_bin
        AND cg.contact_type = 'address'
        AND (
            EXISTS (
                SELECT 1
                FROM tender_participants a
                INNER JOIN tender_participants b ON b.trd_buy_id = a.trd_buy_id
                WHERE a.supplier_bin = member.supplier_bin
                    AND b.supplier_bin = related.related_supplier_bin
            )
            OR EXISTS (
                SELECT 1
                FROM contracts a
                INNER JOIN contracts b ON b.customer_bin = a.customer_bin
                WHERE a.supplier_bin = member.supplier_bin
                    AND b.supplier_bin = related.related_supplier_bin
                    AND a.customer_bin <> ''
                    AND a.id = a.root_id
                    AND a.parent_id = 0
                    AND b.id = b.root_id
                    AND b.parent_id = 0
            )
        )
), group_shapes AS MATERIALIZED (
    SELECT
        contact_type,
        normalized_contact,
        supplier_bin,
        ARRAY_AGG(related_supplier_bin ORDER BY related_supplier_bin) AS related_supplier_bins,
        COUNT(*)::integer + 1 AS group_size
    FROM valid_pairs
    GROUP BY contact_type, normalized_contact, supplier_bin
), valid AS MATERIALIZED (
    SELECT
        md5(CONCAT_WS('|', 'shared_supplier_contacts', gs.contact_type,
            md5(gs.normalized_contact), gs.supplier_bin)) AS evidence_key,
        gs.supplier_bin,
        ARRAY[gs.supplier_bin] || gs.related_supplier_bins AS supplier_bins,
        TO_JSONB(gs.related_supplier_bins) AS related_supplier_bins,
        gs.contact_type,
        gs.group_size,
        jsonb_build_object(
            'contact_type', gs.contact_type,
            'group_size', gs.group_size
        ) AS evidence
    FROM group_shapes gs
), hidden AS (
    UPDATE indicators.shared_supplier_contacts d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
), inserted AS (
    INSERT INTO indicators.shared_supplier_contacts (
        evidence_key,
        evidence,
        supplier_bin,
        supplier_bins,
        related_supplier_bins,
        contact_type,
        group_size,
        hidden,
        calculated_at
    )
    SELECT
        evidence_key,
        evidence,
        supplier_bin,
        supplier_bins,
        related_supplier_bins,
        contact_type,
        group_size,
        false,
        NOW()
    FROM valid
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        supplier_bin = EXCLUDED.supplier_bin,
        supplier_bins = EXCLUDED.supplier_bins,
        related_supplier_bins = EXCLUDED.related_supplier_bins,
        contact_type = EXCLUDED.contact_type,
        group_size = EXCLUDED.group_size,
        hidden = false,
        calculated_at = NOW()
    RETURNING id, supplier_bins
), final_signal_suppliers AS MATERIALIZED (
    SELECT
        inserted.id AS signal_id,
        group_suppliers.supplier_bin
    FROM inserted
    CROSS JOIN LATERAL UNNEST(inserted.supplier_bins) group_suppliers(supplier_bin)
), unique_supplier_bins AS MATERIALIZED (
    SELECT DISTINCT supplier_bin
    FROM final_signal_suppliers
), supplier_dimensions AS MATERIALIZED (
    SELECT
        c.supplier_bin,
        c.id AS contract_id,
        c.fin_year AS year,
        c.region_id,
        jsonb_build_array(
            c.fakt_trade_name,
            COALESCE(EXTRACT(MONTH FROM c.crdate)::integer, 0)
        ) AS method_month_pair
    FROM contracts c
    INNER JOIN unique_supplier_bins suppliers USING (supplier_bin)
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND c.fin_year > 0
        AND c.region_id > 0
), desired_dimensions AS MATERIALIZED (
    SELECT
        final_signal_suppliers.signal_id,
        supplier_dimensions.year,
        supplier_dimensions.region_id,
        ARRAY_AGG(
            DISTINCT supplier_dimensions.contract_id
            ORDER BY supplier_dimensions.contract_id
        ) AS contract_ids,
        jsonb_agg(
            DISTINCT supplier_dimensions.method_month_pair
            ORDER BY supplier_dimensions.method_month_pair
        ) AS method_month_pairs
    FROM final_signal_suppliers
    INNER JOIN supplier_dimensions USING (supplier_bin)
    GROUP BY final_signal_suppliers.signal_id, supplier_dimensions.year,
        supplier_dimensions.region_id
), reconciled_dimensions AS (
    INSERT INTO indicators.shared_supplier_contact_dimensions (
        signal_id,
        year,
        region_id,
        contract_ids,
        method_month_pairs
    )
    SELECT signal_id, year, region_id, contract_ids, method_month_pairs
    FROM desired_dimensions
    ON CONFLICT (signal_id, year, region_id) DO UPDATE SET
        contract_ids = EXCLUDED.contract_ids,
        method_month_pairs = EXCLUDED.method_month_pairs
    WHERE shared_supplier_contact_dimensions.contract_ids
            IS DISTINCT FROM EXCLUDED.contract_ids
        OR shared_supplier_contact_dimensions.method_month_pairs
            IS DISTINCT FROM EXCLUDED.method_month_pairs
    RETURNING signal_id
), removed_dimensions AS (
    DELETE FROM indicators.shared_supplier_contact_dimensions dimensions
    WHERE NOT EXISTS (
        SELECT 1
        FROM desired_dimensions desired
        WHERE desired.signal_id = dimensions.signal_id
            AND desired.year = dimensions.year
            AND desired.region_id = dimensions.region_id
    )
    RETURNING signal_id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetSharedSupplierContactsLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.shared_supplier_contacts
WHERE hidden = false;

-- name: ProcessAnomalousPrepayments :one
WITH plan_items AS MATERIALIZED (
    SELECT
        c.id AS contract_id,
        cp.id AS contract_plan_id,
        c.customer_bin,
        c.supplier_bin,
        c.fin_year,
        c.region_id,
        c.fakt_trade_name,
        TRIM(cp.ref_enstru_code) AS ref_enstru_code,
        COALESCE(cp.ref_units_code, '') AS ref_units_code,
        COALESCE(NULLIF(cp.amount, 0), NULLIF(cp.sum1, 0), cp.price * cp.count::numeric, 0)
            AS plan_amount,
        cp.prepayment AS prepayment_percentage,
        COALESCE(c.sign_date, c.crdate) AS crdate
    FROM contracts c
    INNER JOIN contract_plans cp ON cp.contract_id = c.id
    WHERE c.id = c.root_id
        AND c.parent_id = 0
        AND COALESCE(cp.is_deleted, 0) = 0
        AND COALESCE(cp.is_active, 1) <> 0
        AND TRIM(cp.ref_enstru_code) <> ''
        AND cp.prepayment > 0
), group_medians AS MATERIALIZED (
    SELECT
        fin_year,
        fakt_trade_name,
        ref_enstru_code,
        COUNT(*)::integer AS group_size,
        MAX(prepayment_percentage) AS group_max_prepayment,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY prepayment_percentage)::numeric
            AS group_median_prepayment
    FROM plan_items
    GROUP BY fin_year, fakt_trade_name, ref_enstru_code
    HAVING COUNT(*) >= sqlc.arg('min_group_size')::bigint
        AND MAX(prepayment_percentage) >= sqlc.arg('minimum_prepayment')::numeric
), group_stats AS MATERIALIZED (
    SELECT
        gm.fin_year,
        gm.fakt_trade_name,
        gm.ref_enstru_code,
        gm.group_size,
        gm.group_max_prepayment,
        gm.group_median_prepayment,
        PERCENTILE_CONT(0.5) WITHIN GROUP (
            ORDER BY ABS(pi.prepayment_percentage - gm.group_median_prepayment)
        )::numeric AS group_mad_prepayment
    FROM group_medians gm
    INNER JOIN plan_items pi
        ON pi.fin_year = gm.fin_year
        AND pi.fakt_trade_name = gm.fakt_trade_name
        AND pi.ref_enstru_code = gm.ref_enstru_code
    GROUP BY gm.fin_year, gm.fakt_trade_name, gm.ref_enstru_code,
        gm.group_size, gm.group_max_prepayment, gm.group_median_prepayment
), first_payments AS MATERIALIZED (
    SELECT
        contract_id,
        MIN(pay_date) FILTER (WHERE pay_date IS NOT NULL AND pay_sum > 0)
            AS first_payment_date
    FROM contract_payments
    GROUP BY contract_id
), scored AS MATERIALIZED (
    SELECT
        pi.*,
        gs.group_size,
        gs.group_max_prepayment,
        gs.group_median_prepayment,
        gs.group_mad_prepayment,
        (pi.prepayment_percentage - gs.group_median_prepayment)
            / NULLIF(1.4826 * gs.group_mad_prepayment, 0) AS robust_deviation,
        fp.first_payment_date >= pi.crdate
            AND fp.first_payment_date <= pi.crdate
                + make_interval(days => sqlc.arg('early_payment_days')::int)
            AS first_payment_within_15_days
    FROM plan_items pi
    INNER JOIN group_stats gs
        ON gs.fin_year = pi.fin_year
        AND gs.fakt_trade_name = pi.fakt_trade_name
        AND gs.ref_enstru_code = pi.ref_enstru_code
    LEFT JOIN first_payments fp ON fp.contract_id = pi.contract_id
), valid AS MATERIALIZED (
    SELECT
        md5(CONCAT_WS('|', 'anomalous_prepayment', contract_id, contract_plan_id,
            fin_year, fakt_trade_name, ref_enstru_code)) AS evidence_key,
        contract_id,
        contract_plan_id,
        customer_bin,
        supplier_bin,
        fin_year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        prepayment_percentage,
        plan_amount,
        group_size,
        group_max_prepayment,
        group_median_prepayment,
        group_mad_prepayment,
        robust_deviation,
        COALESCE(first_payment_within_15_days, false) AS first_payment_within_15_days,
        jsonb_build_object(
            'contract_id', contract_id,
            'contract_plan_id', contract_plan_id,
            'prepayment_percentage', prepayment_percentage,
            'group_size', group_size,
            'group_max_prepayment', group_max_prepayment,
            'group_median_prepayment', group_median_prepayment,
            'group_mad_prepayment', group_mad_prepayment,
            'robust_deviation', robust_deviation,
            'first_payment_within_15_days', COALESCE(first_payment_within_15_days, false)
        ) AS evidence
    FROM scored
    WHERE prepayment_percentage >= sqlc.arg('minimum_prepayment')::numeric
        AND robust_deviation >= sqlc.arg('minimum_robust_deviation')::numeric
), hidden AS (
    UPDATE indicators.anomalous_prepayment d
    SET hidden = true
    WHERE d.hidden = false
        AND NOT EXISTS (SELECT 1 FROM valid v WHERE v.evidence_key = d.evidence_key)
    RETURNING d.id
), inserted AS (
    INSERT INTO indicators.anomalous_prepayment (
        evidence_key,
        evidence,
        contract_id,
        contract_plan_id,
        customer_bin,
        supplier_bin,
        fin_year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        prepayment_percentage,
        plan_amount,
        group_size,
        group_max_prepayment,
        group_median_prepayment,
        group_mad_prepayment,
        robust_deviation,
        first_payment_within_15_days,
        hidden,
        calculated_at
    )
    SELECT
        evidence_key,
        evidence,
        contract_id,
        contract_plan_id,
        customer_bin,
        supplier_bin,
        fin_year,
        region_id,
        fakt_trade_name,
        ref_enstru_code,
        ref_units_code,
        prepayment_percentage,
        plan_amount,
        group_size,
        group_max_prepayment,
        group_median_prepayment,
        group_mad_prepayment,
        robust_deviation,
        first_payment_within_15_days,
        false,
        NOW()
    FROM valid
    ON CONFLICT (evidence_key) DO UPDATE SET
        evidence = EXCLUDED.evidence,
        contract_id = EXCLUDED.contract_id,
        contract_plan_id = EXCLUDED.contract_plan_id,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        fin_year = EXCLUDED.fin_year,
        region_id = EXCLUDED.region_id,
        fakt_trade_name = EXCLUDED.fakt_trade_name,
        ref_enstru_code = EXCLUDED.ref_enstru_code,
        ref_units_code = EXCLUDED.ref_units_code,
        prepayment_percentage = EXCLUDED.prepayment_percentage,
        plan_amount = EXCLUDED.plan_amount,
        group_size = EXCLUDED.group_size,
        group_max_prepayment = EXCLUDED.group_max_prepayment,
        group_median_prepayment = EXCLUDED.group_median_prepayment,
        group_mad_prepayment = EXCLUDED.group_mad_prepayment,
        robust_deviation = EXCLUDED.robust_deviation,
        first_payment_within_15_days = EXCLUDED.first_payment_within_15_days,
        hidden = false,
        calculated_at = NOW()
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM valid)::bigint AS processed_count,
    (SELECT COUNT(*) FROM hidden)::bigint AS hidden_count,
    (SELECT COUNT(*) FROM inserted)::bigint AS upserted_count;

-- name: GetAnomalousPrepaymentLastUpdated :one
SELECT MAX(calculated_at)::timestamptz
FROM indicators.anomalous_prepayment
WHERE hidden = false;
