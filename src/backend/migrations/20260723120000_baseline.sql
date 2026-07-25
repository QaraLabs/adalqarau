-- +goose Up
-- +goose StatementBegin

DO $$
DECLARE
    unexpected_relation TEXT;
BEGIN
    IF EXISTS (
        SELECT 1
        FROM public.goose_db_version
        WHERE is_applied
          AND version_id <> 0
    ) THEN
        RAISE EXCEPTION 'baseline can only initialize a fresh database';
    END IF;

    IF to_regnamespace('indicators') IS NOT NULL
       OR to_regnamespace('partnerships') IS NOT NULL THEN
        RAISE EXCEPTION 'baseline refuses existing application schemas';
    END IF;

    SELECT format('%I.%I', namespace.nspname, relation.relname)
    INTO unexpected_relation
    FROM pg_catalog.pg_class relation
    INNER JOIN pg_catalog.pg_namespace namespace ON namespace.oid = relation.relnamespace
    WHERE namespace.nspname = 'public'
      AND relation.relkind IN ('r', 'p', 'v', 'm', 'S', 'f')
      AND relation.relname NOT IN ('goose_db_version', 'goose_db_version_id_seq')
    ORDER BY 1
    LIMIT 1;

    IF unexpected_relation IS NOT NULL THEN
        RAISE EXCEPTION 'baseline refuses nonempty database: found %', unexpected_relation;
    END IF;
END
$$;

DO $$
DECLARE
    set_role_target TEXT;
BEGIN
    IF EXISTS (
        SELECT 1 FROM pg_catalog.pg_roles WHERE rolname = 'adalqarau_pg_observer'
    ) THEN
        SELECT granted_role.rolname
        INTO set_role_target
        FROM pg_catalog.pg_roles member_role
        CROSS JOIN pg_catalog.pg_roles granted_role
        WHERE member_role.rolname = 'adalqarau_pg_observer'
          AND granted_role.oid <> member_role.oid
          AND pg_catalog.pg_has_role(member_role.oid, granted_role.oid, 'SET')
        ORDER BY granted_role.rolname
        LIMIT 1;

        IF set_role_target IS NOT NULL THEN
            RAISE EXCEPTION 'adalqarau_pg_observer can SET ROLE to unrelated role %', set_role_target;
        END IF;
    ELSE
        CREATE ROLE adalqarau_pg_observer
            NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT
            NOREPLICATION NOBYPASSRLS;
    END IF;
END
$$;

ALTER ROLE adalqarau_pg_observer
    NOLOGIN NOSUPERUSER NOCREATEDB NOCREATEROLE NOINHERIT
    NOREPLICATION NOBYPASSRLS;
REVOKE pg_read_all_stats FROM adalqarau_pg_observer;

SET LOCAL check_function_bodies = false;
SET LOCAL row_security = off;

CREATE SCHEMA indicators;

CREATE SCHEMA partnerships;

CREATE EXTENSION IF NOT EXISTS pg_stat_statements WITH SCHEMA public;

COMMENT ON EXTENSION pg_stat_statements IS 'track planning and execution statistics of all SQL statements executed';

CREATE EXTENSION IF NOT EXISTS pg_trgm WITH SCHEMA public;

COMMENT ON EXTENSION pg_trgm IS 'text similarity measurement and index searching based on trigrams';

CREATE FUNCTION indicators.process_anomalous_prices(p_year integer, p_min_price numeric, p_threshold numeric) RETURNS TABLE(hidden_count bigint, upserted_count bigint)
    LANGUAGE sql
    AS $$
WITH quantity_pattern AS (
    SELECT '(?i)([0-9][0-9[:space:].,]*[0-9]|[0-9])[[:space:]]*(экземпляр|экземпляров|экз\.?|штук|шт\.?|дана|данасы)' AS pattern
),
enstru_medians AS (
    SELECT ref_enstru_code, ref_units_code, year, median_price
    FROM enstru_price_data
    WHERE median_price > 0
        AND jsonb_array_length(data) >= 3
        AND (p_year IS NULL OR year = p_year)
),
goszakup_medians AS (
    SELECT
        cp.ref_enstru_code,
        cp.ref_units_code,
        c.fin_year AS year,
        PERCENTILE_CONT(0.5) WITHIN GROUP (ORDER BY cp.price) AS median_price
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price > 0
        AND c.id = c.root_id
        AND (p_year IS NULL OR c.fin_year = p_year)
    GROUP BY cp.ref_enstru_code, cp.ref_units_code, c.fin_year
    HAVING COUNT(*) >= 3
),
items AS (
    SELECT
        cp.id AS plan_id,
        cp.contract_id,
        cp.ref_enstru_code,
        CASE
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL AND NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL
            THEN TRIM(cp.desc_ru) || ' — ' || TRIM(cp.extra_desc_ru)
            WHEN NULLIF(TRIM(cp.desc_ru), '') IS NOT NULL THEN TRIM(cp.desc_ru)
            WHEN NULLIF(TRIM(cp.extra_desc_ru), '') IS NOT NULL THEN TRIM(cp.extra_desc_ru)
            ELSE ''
        END AS ref_enstru_name,
        cp.ref_units_code,
        cp.price AS actual_price,
        COALESCE(cp.amount, cp.sum1, cp.price, 0) AS amount,
        cp.count AS item_count,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.fin_year AS year,
        COALESCE(EXTRACT(MONTH FROM c.crdate)::INTEGER, 0) AS month
    FROM contract_plans cp
    INNER JOIN contracts c ON cp.contract_id = c.id
    WHERE cp.ref_enstru_code IS NOT NULL
        AND cp.ref_units_code IS NOT NULL
        AND cp.price >= p_min_price
        AND c.id = c.root_id
        AND (p_year IS NULL OR c.fin_year = p_year)
),
normalized AS (
    SELECT
        items.*,
        CASE
            WHEN items.item_count = 1
                AND items.ref_units_code IN ('796', '839', '704')
                AND items.amount > 0
                AND qm.quantity_match IS NOT NULL
                AND NULLIF(regexp_replace(qm.quantity_match[1], '[^0-9]', '', 'g'), '')::numeric BETWEEN 2 AND 500000
            THEN NULLIF(regexp_replace(qm.quantity_match[1], '[^0-9]', '', 'g'), '')::numeric
            ELSE NULL
        END AS extracted_qty
    FROM items
    CROSS JOIN quantity_pattern qp
    LEFT JOIN LATERAL regexp_match(LOWER(items.ref_enstru_name), qp.pattern) AS qm(quantity_match) ON true
),
compared AS (
    SELECT
        n.*,
        CASE WHEN n.extracted_qty IS NOT NULL AND n.ref_units_code IN ('839', '704') THEN '796' ELSE n.ref_units_code END AS compared_unit_code,
        CASE WHEN n.extracted_qty IS NOT NULL THEN n.amount / n.extracted_qty ELSE n.actual_price END AS compared_price,
        CASE WHEN n.extracted_qty IS NOT NULL THEN 'effective compared price from description' ELSE 'actual price' END AS compared_to
    FROM normalized n
),
price_comparison AS (
    SELECT
        c.plan_id,
        c.contract_id,
        c.ref_enstru_code,
        c.ref_enstru_name,
        c.ref_units_code,
        c.actual_price,
        c.compared_price,
        c.compared_unit_code,
        c.compared_to,
        em.median_price AS enstru_median_price,
        gm.median_price AS goszakup_median_price,
        CASE WHEN em.median_price > 0 THEN ABS((c.compared_price - em.median_price) * 100.0 / em.median_price) ELSE NULL END AS enstru_deviation_pct,
        CASE WHEN gm.median_price > 0 THEN ABS((c.compared_price - gm.median_price) * 100.0 / gm.median_price) ELSE NULL END AS goszakup_deviation_pct,
        CASE WHEN gm.median_price > 0 THEN 'goszakup' WHEN em.median_price > 0 THEN 'enstru' ELSE NULL END AS compared_to_source,
        c.customer_bin,
        c.supplier_bin,
        c.region_id,
        c.year,
        c.month
    FROM compared c
    LEFT JOIN enstru_medians em
        ON c.ref_enstru_code = em.ref_enstru_code
        AND c.compared_unit_code = em.ref_units_code
        AND c.year = em.year
    LEFT JOIN goszakup_medians gm
        ON c.ref_enstru_code = gm.ref_enstru_code
        AND c.compared_unit_code = gm.ref_units_code
        AND c.year = gm.year
    WHERE (em.median_price > 0 AND ABS((c.compared_price - em.median_price) * 100.0 / em.median_price) >= p_threshold)
        OR (gm.median_price > 0 AND ABS((c.compared_price - gm.median_price) * 100.0 / gm.median_price) >= p_threshold)
),
hidden AS (
    UPDATE indicators.anomalous_prices ap
    SET hidden = true
    WHERE hidden = false
        AND NOT EXISTS (
            SELECT 1 FROM price_comparison pc
            WHERE pc.contract_id = ap.contract_id
                AND pc.plan_id = ap.contract_plan_id
        )
    RETURNING ap.id
),
inserted AS (
    INSERT INTO indicators.anomalous_prices (
        contract_id, contract_plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, compared_price, compared_unit_code, compared_to_source, compared_to,
        enstru_median_price, enstru_deviation_pct,
        goszakup_median_price, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, hidden
    )
    SELECT
        contract_id, plan_id, ref_enstru_code, ref_enstru_name, ref_units_code,
        actual_price, compared_price, compared_unit_code, compared_to_source, compared_to,
        enstru_median_price, enstru_deviation_pct,
        goszakup_median_price, goszakup_deviation_pct,
        customer_bin, supplier_bin, region_id, year, month, false
    FROM price_comparison
    ON CONFLICT (contract_id, contract_plan_id) DO UPDATE SET
        actual_price = EXCLUDED.actual_price,
        compared_price = EXCLUDED.compared_price,
        compared_unit_code = EXCLUDED.compared_unit_code,
        compared_to_source = EXCLUDED.compared_to_source,
        compared_to = EXCLUDED.compared_to,
        ref_enstru_name = EXCLUDED.ref_enstru_name,
        enstru_median_price = EXCLUDED.enstru_median_price,
        enstru_deviation_pct = EXCLUDED.enstru_deviation_pct,
        goszakup_median_price = EXCLUDED.goszakup_median_price,
        goszakup_deviation_pct = EXCLUDED.goszakup_deviation_pct,
        customer_bin = EXCLUDED.customer_bin,
        supplier_bin = EXCLUDED.supplier_bin,
        region_id = EXCLUDED.region_id,
        year = EXCLUDED.year,
        month = EXCLUDED.month,
        hidden = false
    RETURNING id
)
SELECT
    (SELECT COUNT(*) FROM hidden) AS hidden_count,
    (SELECT COUNT(*) FROM inserted) AS upserted_count;
$$;

CREATE FUNCTION partnerships.abort_joint_bidders_recalculation(target_run_id bigint, abort_reason text) RETURNS boolean
    LANGUAGE plpgsql
    AS $$
DECLARE aborted_generation BIGINT;
BEGIN
 PERFORM pg_advisory_xact_lock(4724891851170);
 UPDATE partnerships.joint_bidders_recalculation_runs SET status='aborted',failure_reason=abort_reason,
  retained_until=NOW()+INTERVAL '7 days',updated_at=NOW()
 WHERE id=target_run_id AND status IN('building','failed') RETURNING generation INTO aborted_generation;
 IF aborted_generation IS NULL THEN RETURN false;END IF;
 UPDATE partnerships.joint_bidders_recalculation_request SET
  requested_generation=GREATEST(requested_generation+1,aborted_generation+1),
  request_reason='replacement requested after abort: '||abort_reason,requested_at=NOW(),capacity_attested_at=NULL
 WHERE singleton;
 RETURN true;
END $$;

CREATE FUNCTION partnerships.attest_joint_bidders_capacity() RETURNS boolean
    LANGUAGE plpgsql
    AS $$
DECLARE allowed BOOLEAN;
BEGIN
 PERFORM pg_advisory_xact_lock(4724891851170);
 SELECT pg_database_size(current_database())+request.packet_fixed_overhead_bytes+100000*request.packet_wal_bytes_per_output_row+request.min_free_space_bytes<=request.staging_capacity_bytes
  AND LEAST(request.packet_input_row_limit,50000)*2*request.packet_temp_bytes_per_input_row+request.packet_fixed_overhead_bytes<=LEAST(
   CASE WHEN current_setting('temp_file_limit')='-1' THEN 1073741824 ELSE pg_size_bytes(current_setting('temp_file_limit')) END,
   COALESCE(request.packet_temp_capacity_bytes,9223372036854775807))
  AND request.packet_fixed_overhead_bytes+100000*request.packet_wal_bytes_per_output_row<=LEAST(
   pg_size_bytes(current_setting('max_wal_size')),COALESCE(request.packet_wal_capacity_bytes,9223372036854775807))
 INTO allowed FROM partnerships.joint_bidders_recalculation_request request WHERE request.singleton;
 IF allowed AND NOT EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_runs WHERE status='building') THEN
  UPDATE partnerships.joint_bidders_recalculation_request SET capacity_attested_at=NOW() WHERE singleton;
  RETURN true;
 END IF;
 UPDATE partnerships.joint_bidders_recalculation_request SET capacity_attested_at=NULL WHERE singleton;
 RETURN false;
END $$;

CREATE FUNCTION partnerships.guard_joint_bidders_staging_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE old_run_id BIGINT;new_run_id BIGINT;old_year INTEGER;new_year INTEGER;old_month INTEGER;new_month INTEGER;combination SMALLINT;
BEGIN
 old_run_id:=CASE WHEN TG_OP='INSERT' THEN NULL ELSE OLD.run_id END;new_run_id:=CASE WHEN TG_OP='DELETE' THEN NULL ELSE NEW.run_id END;
 old_year:=CASE WHEN TG_OP='INSERT' THEN NULL ELSE OLD.year END;new_year:=CASE WHEN TG_OP='DELETE' THEN NULL ELSE NEW.year END;
 old_month:=CASE WHEN TG_OP='INSERT' THEN NULL ELSE OLD.month END;new_month:=CASE WHEN TG_OP='DELETE' THEN NULL ELSE NEW.month END;
 IF EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_runs run WHERE run.id IN(old_run_id,new_run_id) AND run.status<>'building')
 THEN RAISE EXCEPTION 'joint bidder staging for terminal run is immutable';END IF;
 IF TG_OP='UPDATE' AND (old_run_id,old_year,old_month) IS DISTINCT FROM(new_run_id,new_year,new_month)
 THEN RAISE EXCEPTION 'joint bidder staging rows cannot relocate between runs or batches';END IF;
 IF TG_TABLE_NAME IN('joint_bidders_snapshot_packets','joint_bidders_pair_packets_20260723010000','joint_bidders_pair_finalize','joint_bidders_pair_finalize_batches','joint_bidders_snapshot_batches','joint_bidders_recalculation_batches','joint_bidders_triple_finalize_batches')
    AND TG_OP IN('UPDATE','DELETE') THEN RAISE EXCEPTION 'joint bidder completed packet metadata is immutable';END IF;
 IF TG_TABLE_NAME='joint_bidders_tender_membership_snapshot' AND EXISTS(
  SELECT 1 FROM partnerships.joint_bidders_snapshot_batches batch WHERE (batch.run_id,batch.year,batch.month) IN
   ((old_run_id,old_year,old_month),(new_run_id,new_year,new_month)))
 THEN RAISE EXCEPTION 'completed joint bidder snapshot batch is immutable';END IF;
 combination:=CASE WHEN TG_TABLE_NAME IN('joint_bidders_2_shadow','joint_bidders_triple_anchor_edges','joint_bidders_pair_aggregates','joint_bidders_supplier_totals','joint_bidders_pair_finalize') THEN 2 WHEN TG_TABLE_NAME='joint_bidders_3_shadow' THEN 3 ELSE NULL END;
 IF combination IS NOT NULL AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches batch
  WHERE batch.combination_size=combination AND (batch.run_id,batch.year,batch.month) IN
   ((old_run_id,old_year,old_month),(new_run_id,new_year,new_month)))
 THEN RAISE EXCEPTION 'completed joint bidder shadow batch is immutable';END IF;
 IF TG_TABLE_NAME='joint_bidders_triple_packets_20260723010000' AND TG_OP IN('UPDATE','DELETE') THEN
  IF TG_OP='DELETE' OR OLD.publication_validated OR NOT NEW.publication_validated OR
   (OLD.run_id,OLD.year,OLD.month,OLD.packet_number,OLD.anchor_bin,OLD.first_neighbor_1,OLD.first_neighbor_2,
    OLD.last_neighbor_1,OLD.last_neighbor_2,OLD.subrange_last_tender_id,OLD.candidate_count,OLD.input_row_count,
    OLD.candidate_checksum,OLD.output_row_count,OLD.output_checksum) IS DISTINCT FROM
   (NEW.run_id,NEW.year,NEW.month,NEW.packet_number,NEW.anchor_bin,NEW.first_neighbor_1,NEW.first_neighbor_2,
    NEW.last_neighbor_1,NEW.last_neighbor_2,NEW.subrange_last_tender_id,NEW.candidate_count,NEW.input_row_count,
    NEW.candidate_checksum,NEW.output_row_count,NEW.output_checksum)
  THEN RAISE EXCEPTION 'joint bidder packet metadata is immutable';END IF;
 END IF;
 IF TG_TABLE_NAME='joint_bidders_pair_finalize_progress' AND TG_OP IN('UPDATE','DELETE') THEN
  IF TG_OP='DELETE' OR NEW.scope<OLD.scope OR NEW.scope>OLD.scope+1 OR NEW.packet_count<OLD.packet_count OR NEW.packet_count>OLD.packet_count+1 OR
   NEW.pair_row_count<OLD.pair_row_count OR NEW.anchor_row_count<OLD.anchor_row_count OR
   (NEW.scope=OLD.scope AND NEW.packet_count=OLD.packet_count+1 AND (NEW.last_bin_1,NEW.last_bin_2)<=(OLD.last_bin_1,OLD.last_bin_2)) OR
   (NEW.scope=OLD.scope+1 AND (NEW.packet_count<>OLD.packet_count OR NEW.last_bin_1 IS NOT NULL OR NEW.last_bin_2 IS NOT NULL))
  THEN RAISE EXCEPTION 'joint bidder pair finalization progress transition is invalid';END IF;
 END IF;
 IF TG_TABLE_NAME='joint_bidders_publication_progress' THEN
  IF current_setting('adalqarau.joint_bidders_internal_write',true) IS DISTINCT FROM COALESCE(new_run_id,old_run_id)::text THEN RAISE EXCEPTION 'joint bidder publication progress requires controlled writer';END IF;
  IF TG_OP='INSERT' AND (NEW.packet_count<>0 OR NEW.processed_key_count<>0 OR NEW.checksum<>0 OR NEW.completed OR NEW.last_bin_1 IS NOT NULL OR NEW.last_bin_2 IS NOT NULL OR NEW.last_bin_3 IS NOT NULL) THEN RAISE EXCEPTION 'joint bidder publication progress must start empty';END IF;
  IF TG_OP='DELETE' OR (TG_OP='UPDATE' AND (OLD.completed OR NEW.packet_count<>OLD.packet_count+1 OR NEW.processed_key_count<OLD.processed_key_count OR NEW.processed_key_count>OLD.processed_key_count+5000 OR (OLD.packet_count>0 AND (NEW.last_bin_1,NEW.last_bin_2,COALESCE(NEW.last_bin_3,''))<=(OLD.last_bin_1,OLD.last_bin_2,COALESCE(OLD.last_bin_3,''))))) THEN RAISE EXCEPTION 'joint bidder publication progress transition is immutable';END IF;
 END IF;
 RETURN CASE WHEN TG_OP='DELETE' THEN OLD ELSE NEW END;
END $$;

CREATE FUNCTION partnerships.joint_bidders_merge_counts(left_value jsonb, right_value jsonb) RETURNS jsonb
    LANGUAGE sql IMMUTABLE PARALLEL SAFE
    AS $$
 SELECT COALESCE(jsonb_object_agg(key,total),'{}'::jsonb) FROM (
  SELECT key,SUM(value::bigint) total FROM (
   SELECT key,value FROM jsonb_each_text(COALESCE(left_value,'{}'::jsonb))
   UNION ALL SELECT key,value FROM jsonb_each_text(COALESCE(right_value,'{}'::jsonb))
  ) values_to_merge GROUP BY key
 ) merged
$$;

CREATE FUNCTION partnerships.joint_bidders_unrank_pair(participant_count integer, candidate_ordinal bigint) RETURNS TABLE(member_1 integer, member_2 integer)
    LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
DECLARE total_candidates BIGINT;candidates_before BIGINT;low_value INTEGER;high_value INTEGER;middle_value INTEGER;
BEGIN total_candidates:=participant_count::bigint*(participant_count-1)/2;
 IF participant_count<2 OR candidate_ordinal<0 OR candidate_ordinal>=total_candidates THEN RETURN; END IF;
 low_value:=1;high_value:=participant_count-1;WHILE low_value<=high_value LOOP middle_value:=(low_value+high_value)/2;
 candidates_before:=total_candidates-(participant_count-middle_value+1)::bigint*(participant_count-middle_value)/2;
 IF candidates_before<=candidate_ordinal THEN member_1:=middle_value;low_value:=middle_value+1;ELSE high_value:=middle_value-1;END IF;END LOOP;
 candidates_before:=total_candidates-(participant_count-member_1+1)::bigint*(participant_count-member_1)/2;
 member_2:=member_1+1+(candidate_ordinal-candidates_before)::integer;RETURN NEXT;END $$;

CREATE FUNCTION partnerships.joint_bidders_unrank_triple(participant_count integer, candidate_ordinal bigint) RETURNS TABLE(member_1 integer, member_2 integer, member_3 integer)
    LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE
    AS $$
DECLARE
    total_candidates BIGINT;
    candidates_before BIGINT;
    remaining BIGINT;
    low_value INTEGER;
    high_value INTEGER;
    middle_value INTEGER;
BEGIN
    total_candidates := participant_count::bigint * (participant_count - 1) * (participant_count - 2) / 6;
    IF participant_count < 3 OR candidate_ordinal < 0 OR candidate_ordinal >= total_candidates THEN
        RETURN;
    END IF;

    low_value := 1;
    high_value := participant_count - 2;
    WHILE low_value <= high_value LOOP
        middle_value := (low_value + high_value) / 2;
        candidates_before := total_candidates -
            (participant_count - middle_value + 1)::bigint *
            (participant_count - middle_value) *
            (participant_count - middle_value - 1) / 6;
        IF candidates_before <= candidate_ordinal THEN
            member_1 := middle_value;
            low_value := middle_value + 1;
        ELSE
            high_value := middle_value - 1;
        END IF;
    END LOOP;

    candidates_before := total_candidates -
        (participant_count - member_1 + 1)::bigint *
        (participant_count - member_1) *
        (participant_count - member_1 - 1) / 6;
    remaining := candidate_ordinal - candidates_before;
    low_value := member_1 + 1;
    high_value := participant_count - 1;
    WHILE low_value <= high_value LOOP
        middle_value := (low_value + high_value) / 2;
        candidates_before := (participant_count - member_1)::bigint *
            (participant_count - member_1 - 1) / 2 -
            (participant_count - middle_value + 1)::bigint *
            (participant_count - middle_value) / 2;
        IF candidates_before <= remaining THEN
            member_2 := middle_value;
            low_value := middle_value + 1;
        ELSE
            high_value := middle_value - 1;
        END IF;
    END LOOP;

    candidates_before := (participant_count - member_1)::bigint *
        (participant_count - member_1 - 1) / 2 -
        (participant_count - member_2 + 1)::bigint *
        (participant_count - member_2) / 2;
    member_3 := member_2 + 1 + (remaining - candidates_before)::integer;
    RETURN NEXT;
END
$$;

CREATE FUNCTION public.claim_e2e_test_suite_owner(requested_run_id uuid, requested_actor_id integer, requested_ttl interval) RETURNS uuid[]
    LANGUAGE plpgsql
    AS $$
DECLARE
    current_owner e2e_test_suite_owner%ROWTYPE;
    owner_found BOOLEAN;
    recoverable_runs UUID[];
    observed_at TIMESTAMPTZ := clock_timestamp();
BEGIN
    IF requested_run_id IS NULL OR requested_actor_id IS NULL OR
       requested_ttl < INTERVAL '30 seconds' OR requested_ttl > INTERVAL '10 minutes' THEN
        RAISE EXCEPTION 'invalid e2e suite owner request';
    END IF;
    IF NOT EXISTS (
        SELECT 1
        FROM e2e_test_credentials
        WHERE app_user_id = requested_actor_id
          AND enabled
    ) THEN
        RAISE EXCEPTION 'e2e suite owner principal is unavailable';
    END IF;

    SELECT *
    INTO current_owner
    FROM e2e_test_suite_owner
    WHERE singleton
    FOR UPDATE;
    owner_found := FOUND;
    IF owner_found AND current_owner.owner_run_id <> requested_run_id AND
       current_owner.expires_at > observed_at THEN
        RAISE EXCEPTION 'another e2e suite owner is live' USING ERRCODE = '55P03';
    END IF;

    SELECT COALESCE(array_agg(r.run_id ORDER BY r.started_at), ARRAY[]::UUID[])
    INTO recoverable_runs
    FROM e2e_test_runs r
    WHERE r.app_user_id = requested_actor_id
      AND r.state <> 'finished'
      AND (
          r.state = 'recovery_required'
          OR r.expires_at <= observed_at
          OR r.heartbeat_at <= observed_at - requested_ttl
          OR (owner_found AND r.run_id = current_owner.owner_run_id AND
              current_owner.expires_at <= observed_at)
      );

    IF EXISTS (
        SELECT 1
        FROM e2e_test_runs r
        WHERE r.app_user_id = requested_actor_id
          AND r.state <> 'finished'
          AND NOT (r.run_id = ANY(recoverable_runs))
          AND r.run_id <> requested_run_id
    ) THEN
        RAISE EXCEPTION 'an unfinished e2e run is not demonstrably abandoned'
            USING ERRCODE = '55P03';
    END IF;

    INSERT INTO e2e_test_suite_owner (
        singleton,
        owner_run_id,
        app_user_id,
        acquired_at,
        heartbeat_at,
        expires_at
    ) VALUES (
        TRUE,
        requested_run_id,
        requested_actor_id,
        observed_at,
        observed_at,
        observed_at + requested_ttl
    )
    ON CONFLICT (singleton) DO UPDATE
    SET owner_run_id = EXCLUDED.owner_run_id,
        app_user_id = EXCLUDED.app_user_id,
        acquired_at = EXCLUDED.acquired_at,
        heartbeat_at = EXCLUDED.heartbeat_at,
        expires_at = EXCLUDED.expires_at;

    RETURN recoverable_runs;
END;
$$;

CREATE FUNCTION public.complete_e2e_run_recovery(requested_run_id uuid, requested_actor_id integer) RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(4995147045613917516);
    IF EXISTS (
        SELECT 1 FROM e2e_test_run_leases WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM e2e_test_sessions WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM e2e_indicator_rollback_journal WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM e2e_suspicious_rollback_journal WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM indicator_events WHERE e2e_run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM suspicious_contract_verdicts WHERE e2e_run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM suspicious_contract_verdict_history WHERE e2e_run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM indicator_feedback WHERE e2e_run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM unload_requests WHERE e2e_run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM e2e_company_reports WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1
        FROM e2e_test_objects
        WHERE run_id = requested_run_id
          AND state <> 'deleted'
    ) THEN
        RAISE EXCEPTION 'e2e recovery left owned business state';
    END IF;

    UPDATE e2e_test_runs
    SET state = 'finished',
        finished_at = COALESCE(finished_at, NOW()),
        cleanup_error = NULL
    WHERE run_id = requested_run_id
      AND app_user_id = requested_actor_id
      AND state = 'recovery_required';
    IF NOT FOUND THEN
        RAISE EXCEPTION 'e2e run recovery state changed unexpectedly';
    END IF;
END;
$$;

CREATE FUNCTION public.e2e_begin_indicator_mutation(requested_run_id uuid, requested_indicator integer) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    actor_id INTEGER;
BEGIN
    actor_id := e2e_begin_mutation(requested_run_id);
    IF requested_run_id IS NULL THEN
        PERFORM set_config('adalqarau.e2e_indicator', '', TRUE);
        RETURN NULL;
    END IF;
    PERFORM set_config('adalqarau.e2e_indicator', requested_indicator::TEXT, TRUE);
    RETURN actor_id;
END;
$$;

CREATE FUNCTION public.e2e_begin_mutation(requested_run_id uuid) RETURNS integer
    LANGUAGE plpgsql
    AS $$
DECLARE
    actor_id INTEGER;
BEGIN
    IF requested_run_id IS NULL THEN
        PERFORM set_config('adalqarau.e2e_run_id', '', TRUE);
        PERFORM set_config('adalqarau.e2e_actor_id', '', TRUE);
        RETURN NULL;
    END IF;

    PERFORM pg_advisory_xact_lock_shared(4995147045613917516);
    SELECT r.app_user_id
    INTO actor_id
    FROM e2e_test_runs r
    JOIN e2e_test_credentials c ON c.app_user_id = r.app_user_id
    WHERE r.run_id = requested_run_id
      AND r.state = 'active'
      AND r.expires_at > clock_timestamp()
      AND c.enabled
    FOR SHARE OF r, c;

    IF actor_id IS NULL THEN
        RAISE EXCEPTION 'e2e mutation requires an active principal run';
    END IF;

    PERFORM set_config('adalqarau.e2e_run_id', requested_run_id::TEXT, TRUE);
    PERFORM set_config('adalqarau.e2e_actor_id', actor_id::TEXT, TRUE);
    RETURN actor_id;
END;
$$;

CREATE FUNCTION public.e2e_jsonb_merge_missing(existing_fields jsonb, new_fields jsonb) RETURNS jsonb
    LANGUAGE sql IMMUTABLE
    AS $$
    SELECT COALESCE(existing_fields, '{}'::JSONB) || COALESCE(
        (
            SELECT jsonb_object_agg(item.key, item.value)
            FROM jsonb_each(COALESCE(new_fields, '{}'::JSONB)) item
            WHERE NOT COALESCE(existing_fields, '{}'::JSONB) ? item.key
        ),
        '{}'::JSONB
    );
$$;

CREATE FUNCTION public.enforce_e2e_principal_singleton_binding() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF EXISTS (
        SELECT 1
        FROM users u
        WHERE u.provider = 'e2e'
          AND NOT EXISTS (
              SELECT 1
              FROM e2e_test_credentials c
              WHERE c.app_user_id = u.id
          )
    ) OR EXISTS (
        SELECT 1
        FROM e2e_test_credentials c
        JOIN users u ON u.id = c.app_user_id
        WHERE u.provider <> 'e2e'
           OR u.google_sub IS NOT NULL
           OR u.google_email IS NOT NULL
    ) THEN
        RAISE EXCEPTION 'the singleton e2e principal binding is incomplete';
    END IF;
    RETURN NULL;
END;
$$;

CREATE FUNCTION public.heartbeat_e2e_test_suite_owner(requested_run_id uuid, requested_actor_id integer, requested_ttl interval) RETURNS boolean
    LANGUAGE plpgsql
    AS $$
DECLARE
    observed_at TIMESTAMPTZ := clock_timestamp();
BEGIN
    IF requested_ttl < INTERVAL '30 seconds' OR requested_ttl > INTERVAL '10 minutes' THEN
        RETURN FALSE;
    END IF;
    UPDATE e2e_test_suite_owner
    SET heartbeat_at = observed_at,
        expires_at = observed_at + requested_ttl
    WHERE singleton
      AND owner_run_id = requested_run_id
      AND app_user_id = requested_actor_id
      AND expires_at > observed_at;
    RETURN FOUND;
END;
$$;

CREATE FUNCTION public.invalidate_e2e_recovery_caches() RETURNS void
    LANGUAGE plpgsql
    AS $$
BEGIN
    DELETE FROM indicator_response_cache;
    DELETE FROM app_kv_store WHERE kv_key LIKE 'daca:%';
END;
$$;

CREATE FUNCTION public.journal_e2e_indicator_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    run_setting TEXT := current_setting('adalqarau.e2e_run_id', TRUE);
    actor_setting TEXT := current_setting('adalqarau.e2e_actor_id', TRUE);
    indicator_setting TEXT := current_setting('adalqarau.e2e_indicator', TRUE);
    old_row JSONB;
    new_row JSONB;
    before_fields JSONB;
    after_fields JSONB;
    baseline_event BIGINT;
    existing_baseline BIGINT;
    journal_exists BOOLEAN;
    target_joint_bidder_arity SMALLINT := CASE TG_TABLE_NAME
        WHEN 'joint_bidders_2_years' THEN 2
        WHEN 'joint_bidders_2_workflow' THEN 2
        WHEN 'joint_bidders_3_years' THEN 3
        WHEN 'joint_bidders_3_workflow' THEN 3
    END;
BEGIN
    IF run_setting IS NULL OR run_setting = '' THEN
        RETURN NEW;
    END IF;
    IF actor_setting IS NULL OR actor_setting = '' OR
       indicator_setting IS NULL OR indicator_setting = '' THEN
        RAISE EXCEPTION 'incomplete e2e indicator mutation context';
    END IF;
    IF indicator_setting::INTEGER = 7 AND target_joint_bidder_arity IS NULL THEN
        RAISE EXCEPTION 'joint-bidder e2e mutation has no explicit arity';
    END IF;

    SELECT j.baseline_event_id
    INTO existing_baseline
    FROM e2e_indicator_rollback_journal j
    WHERE j.run_id = run_setting::UUID
      AND j.relation_name = TG_RELID
      AND j.entity_id = OLD.id;
    journal_exists := FOUND;

    IF journal_exists AND EXISTS (
        SELECT 1
        FROM indicator_events e
        WHERE e.indicator = indicator_setting::INTEGER
          AND e.indicator_id = OLD.id
          AND (indicator_setting::INTEGER <> 7 OR e.joint_bidder_arity = target_joint_bidder_arity)
          AND (existing_baseline IS NULL OR e.id > existing_baseline)
          AND e.e2e_run_id IS DISTINCT FROM run_setting::UUID
    ) THEN
        RAISE EXCEPTION 'indicator ownership changed after the e2e baseline';
    END IF;

    old_row := to_jsonb(OLD) - 'id';
    new_row := to_jsonb(NEW) - 'id';
    SELECT
        COALESCE(jsonb_object_agg(old_item.key, old_item.value), '{}'::JSONB),
        COALESCE(jsonb_object_agg(new_item.key, new_item.value), '{}'::JSONB)
    INTO before_fields, after_fields
    FROM jsonb_each(old_row) old_item
    JOIN jsonb_each(new_row) new_item USING (key)
    WHERE old_item.value IS DISTINCT FROM new_item.value;

    SELECT MAX(e.id)
    INTO baseline_event
    FROM indicator_events e
    WHERE e.indicator = indicator_setting::INTEGER
      AND e.indicator_id = OLD.id
      AND (indicator_setting::INTEGER <> 7 OR e.joint_bidder_arity = target_joint_bidder_arity);

    INSERT INTO e2e_indicator_rollback_journal (
        run_id,
        e2e_actor_id,
        relation_name,
        indicator,
        entity_id,
        before_fields,
        expected_after_fields,
        baseline_event_id
    ) VALUES (
        run_setting::UUID,
        actor_setting::INTEGER,
        TG_RELID,
        indicator_setting::INTEGER,
        OLD.id,
        before_fields,
        after_fields,
        baseline_event
    )
    ON CONFLICT (run_id, relation_name, entity_id) DO UPDATE
    SET before_fields = e2e_jsonb_merge_missing(
            e2e_indicator_rollback_journal.before_fields,
            EXCLUDED.before_fields
        ),
        expected_after_fields = e2e_indicator_rollback_journal.expected_after_fields ||
            EXCLUDED.expected_after_fields,
        updated_at = NOW();

    RETURN NEW;
END;
$$;

CREATE FUNCTION public.journal_e2e_suspicious_mutation() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    run_setting TEXT := current_setting('adalqarau.e2e_run_id', TRUE);
    actor_setting TEXT := current_setting('adalqarau.e2e_actor_id', TRUE);
    before_fields JSONB := '{}'::JSONB;
    after_fields JSONB;
    baseline_history BIGINT;
    existed_before BOOLEAN := TG_OP = 'UPDATE';
BEGIN
    IF run_setting IS NULL OR run_setting = '' THEN
        RETURN NEW;
    END IF;
    IF actor_setting IS NULL OR actor_setting = '' THEN
        RAISE EXCEPTION 'incomplete e2e suspicious-contract mutation context';
    END IF;

    IF EXISTS (
        SELECT 1
        FROM e2e_suspicious_rollback_journal j
        JOIN suspicious_contract_verdict_history h
          ON h.contract_id = j.contract_id
         AND h.id > COALESCE(j.baseline_history_id, 0)
        WHERE j.run_id = run_setting::UUID
          AND j.contract_id = NEW.contract_id
          AND h.e2e_run_id IS DISTINCT FROM run_setting::UUID
    ) THEN
        RAISE EXCEPTION 'suspicious-contract ownership changed after the e2e baseline';
    END IF;

    IF TG_OP = 'UPDATE' THEN
        before_fields := jsonb_build_object(
            'contract_verdict', OLD.contract_verdict,
            'comment', OLD.comment,
            'updated_at', OLD.updated_at,
            'updated_by', OLD.updated_by,
            'e2e_run_id', OLD.e2e_run_id,
            'e2e_actor_id', OLD.e2e_actor_id
        );
    END IF;
    NEW.e2e_run_id := run_setting::UUID;
    NEW.e2e_actor_id := actor_setting::INTEGER;
    after_fields := jsonb_build_object(
        'contract_verdict', NEW.contract_verdict,
        'comment', NEW.comment,
        'updated_at', NEW.updated_at,
        'updated_by', NEW.updated_by,
        'e2e_run_id', NEW.e2e_run_id,
        'e2e_actor_id', NEW.e2e_actor_id
    );
    SELECT MAX(id)
    INTO baseline_history
    FROM suspicious_contract_verdict_history
    WHERE contract_id = NEW.contract_id;

    INSERT INTO e2e_suspicious_rollback_journal (
        run_id,
        e2e_actor_id,
        contract_id,
        existed_before,
        before_fields,
        expected_after_fields,
        baseline_history_id
    ) VALUES (
        run_setting::UUID,
        actor_setting::INTEGER,
        NEW.contract_id,
        existed_before,
        before_fields,
        after_fields,
        baseline_history
    )
    ON CONFLICT (run_id, contract_id) DO UPDATE
    SET existed_before = e2e_suspicious_rollback_journal.existed_before OR
            EXCLUDED.existed_before,
        before_fields = e2e_jsonb_merge_missing(
            e2e_suspicious_rollback_journal.before_fields,
            EXCLUDED.before_fields
        ),
        expected_after_fields = EXCLUDED.expected_after_fields,
        baseline_history_id = COALESCE(
            e2e_suspicious_rollback_journal.baseline_history_id,
            EXCLUDED.baseline_history_id
        ),
        updated_at = NOW();

    RETURN NEW;
END;
$$;

CREATE FUNCTION public.release_e2e_test_suite_owner(requested_run_id uuid, requested_actor_id integer) RETURNS boolean
    LANGUAGE plpgsql
    AS $$
BEGIN
    DELETE FROM e2e_test_suite_owner
    WHERE singleton
      AND owner_run_id = requested_run_id
      AND app_user_id = requested_actor_id;
    RETURN FOUND;
END;
$$;

CREATE FUNCTION public.rollback_e2e_indicator_entity(requested_run_id uuid, requested_relation regclass, requested_entity_id bigint) RETURNS void
    LANGUAGE plpgsql
    AS $_$
DECLARE
    journal e2e_indicator_rollback_journal%ROWTYPE;
    current_row JSONB;
    first_owned_event BIGINT;
    immediate_predecessor BIGINT;
    first_following_writer BIGINT;
    restore_fields JSONB;
    column_list TEXT;
    restored_row JSONB;
    target_joint_bidder_arity SMALLINT := CASE requested_relation::TEXT
        WHEN 'partnerships.joint_bidders_2_years' THEN 2
        WHEN 'partnerships.joint_bidders_2_workflow' THEN 2
        WHEN 'partnerships.joint_bidders_3_years' THEN 3
        WHEN 'partnerships.joint_bidders_3_workflow' THEN 3
    END;
BEGIN
    SELECT *
    INTO journal
    FROM e2e_indicator_rollback_journal
    WHERE run_id = requested_run_id
      AND relation_name = requested_relation
      AND entity_id = requested_entity_id
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    IF journal.indicator = 7 AND target_joint_bidder_arity IS NULL THEN
        RAISE EXCEPTION 'joint-bidder e2e rollback has no explicit arity';
    END IF;

    EXECUTE format(
        'SELECT to_jsonb(target) FROM %s target WHERE id = $1 FOR UPDATE',
        requested_relation
    ) INTO current_row USING requested_entity_id;
    IF current_row IS NULL THEN
        RAISE EXCEPTION 'e2e indicator rollback target disappeared';
    END IF;

    SELECT MIN(id)
    INTO first_owned_event
    FROM indicator_events
    WHERE indicator = journal.indicator
      AND indicator_id = requested_entity_id
      AND (journal.indicator <> 7 OR joint_bidder_arity = target_joint_bidder_arity)
      AND e2e_run_id = requested_run_id
      AND (journal.baseline_event_id IS NULL OR id > journal.baseline_event_id);

    IF first_owned_event IS NULL THEN
        RAISE EXCEPTION 'e2e indicator journal has no owned event';
    END IF;
    SELECT MAX(id)
    INTO immediate_predecessor
    FROM indicator_events
    WHERE indicator = journal.indicator
      AND indicator_id = requested_entity_id
      AND (journal.indicator <> 7 OR joint_bidder_arity = target_joint_bidder_arity)
      AND id < first_owned_event;
    IF immediate_predecessor IS DISTINCT FROM journal.baseline_event_id THEN
        RAISE EXCEPTION 'e2e indicator baseline is not the immediate predecessor';
    END IF;

    SELECT MIN(id)
    INTO first_following_writer
    FROM indicator_events
    WHERE indicator = journal.indicator
      AND indicator_id = requested_entity_id
      AND (journal.indicator <> 7 OR joint_bidder_arity = target_joint_bidder_arity)
      AND id > first_owned_event
      AND e2e_run_id IS DISTINCT FROM requested_run_id;
    IF first_following_writer IS NOT NULL AND EXISTS (
        SELECT 1
        FROM indicator_events
        WHERE indicator = journal.indicator
          AND indicator_id = requested_entity_id
          AND (journal.indicator <> 7 OR joint_bidder_arity = target_joint_bidder_arity)
          AND id > first_following_writer
          AND e2e_run_id = requested_run_id
    ) THEN
        RAISE EXCEPTION 'e2e indicator event follows an ordinary writer';
    END IF;

    SELECT COALESCE(jsonb_object_agg(before_item.key, before_item.value), '{}'::JSONB)
    INTO restore_fields
    FROM jsonb_each(journal.before_fields) before_item
    JOIN jsonb_each(journal.expected_after_fields) after_item USING (key)
    WHERE (current_row -> before_item.key) IS NOT DISTINCT FROM after_item.value;

    SELECT string_agg(format('%I', field.key), ', ' ORDER BY field.key)
    INTO column_list
    FROM jsonb_object_keys(restore_fields) field(key);
    IF column_list IS NOT NULL THEN
        EXECUTE format(
            'UPDATE %1$s AS target '
            'SET (%2$s) = ('
            'SELECT %2$s FROM jsonb_populate_record(NULL::%1$s, $1)'
            ') WHERE target.id = $2 '
            'RETURNING to_jsonb(target)',
            requested_relation,
            column_list
        ) INTO restored_row USING restore_fields, requested_entity_id;
    ELSE
        restored_row := current_row;
    END IF;

    IF EXISTS (
        SELECT 1
        FROM jsonb_each(journal.expected_after_fields) expected
        JOIN jsonb_each(journal.before_fields) before_value USING (key)
        WHERE expected.value IS DISTINCT FROM before_value.value
          AND (restored_row -> expected.key) IS NOT DISTINCT FROM expected.value
    ) THEN
        RAISE EXCEPTION 'e2e indicator rollback left an owned post-image field';
    END IF;

    DELETE FROM indicator_events
    WHERE indicator = journal.indicator
      AND indicator_id = requested_entity_id
      AND (journal.indicator <> 7 OR joint_bidder_arity = target_joint_bidder_arity)
      AND e2e_run_id = requested_run_id;
    DELETE FROM e2e_indicator_rollback_journal
    WHERE run_id = requested_run_id
      AND relation_name = requested_relation
      AND entity_id = requested_entity_id;
END;
$_$;

CREATE FUNCTION public.rollback_e2e_run_business_state(requested_run_id uuid, requested_actor_id integer) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    indicator_entry RECORD;
    suspicious_entry RECORD;
BEGIN
    PERFORM pg_advisory_xact_lock(4995147045613917516);
    IF NOT EXISTS (
        SELECT 1
        FROM e2e_test_runs
        WHERE run_id = requested_run_id
          AND app_user_id = requested_actor_id
          AND state = 'recovery_required'
        FOR UPDATE
    ) THEN
        RAISE EXCEPTION 'e2e run is not ready for recovery';
    END IF;

    FOR indicator_entry IN
        SELECT relation_name, entity_id
        FROM e2e_indicator_rollback_journal
        WHERE run_id = requested_run_id
        ORDER BY created_at DESC
    LOOP
        PERFORM rollback_e2e_indicator_entity(
            requested_run_id,
            indicator_entry.relation_name,
            indicator_entry.entity_id
        );
    END LOOP;

    FOR suspicious_entry IN
        SELECT contract_id
        FROM e2e_suspicious_rollback_journal
        WHERE run_id = requested_run_id
        ORDER BY created_at DESC
    LOOP
        PERFORM rollback_e2e_suspicious_contract(
            requested_run_id,
            suspicious_entry.contract_id
        );
    END LOOP;

    DELETE FROM unload_requests WHERE e2e_run_id = requested_run_id;
    DELETE FROM e2e_company_reports WHERE run_id = requested_run_id;
    PERFORM invalidate_e2e_recovery_caches();
END;
$$;

CREATE FUNCTION public.rollback_e2e_suspicious_contract(requested_run_id uuid, requested_contract_id bigint) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    journal e2e_suspicious_rollback_journal%ROWTYPE;
    current_row JSONB;
    first_owned_history BIGINT;
    immediate_predecessor BIGINT;
    has_following_writer BOOLEAN;
BEGIN
    SELECT *
    INTO journal
    FROM e2e_suspicious_rollback_journal
    WHERE run_id = requested_run_id
      AND contract_id = requested_contract_id
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN;
    END IF;

    SELECT to_jsonb(v)
    INTO current_row
    FROM suspicious_contract_verdicts v
    WHERE v.contract_id = requested_contract_id
    FOR UPDATE;

    SELECT MIN(id)
    INTO first_owned_history
    FROM suspicious_contract_verdict_history
    WHERE contract_id = requested_contract_id
      AND e2e_run_id = requested_run_id
      AND (journal.baseline_history_id IS NULL OR id > journal.baseline_history_id);
    IF first_owned_history IS NULL THEN
        RAISE EXCEPTION 'e2e suspicious journal has no owned history';
    END IF;
    SELECT MAX(id)
    INTO immediate_predecessor
    FROM suspicious_contract_verdict_history
    WHERE contract_id = requested_contract_id
      AND id < first_owned_history;
    IF immediate_predecessor IS DISTINCT FROM journal.baseline_history_id THEN
        RAISE EXCEPTION 'e2e suspicious baseline is not the immediate predecessor';
    END IF;

    SELECT EXISTS (
        SELECT 1
        FROM suspicious_contract_verdict_history
        WHERE contract_id = requested_contract_id
          AND id > first_owned_history
          AND e2e_run_id IS DISTINCT FROM requested_run_id
    ) INTO has_following_writer;

    IF NOT has_following_writer THEN
        IF current_row IS NULL OR NOT (current_row @> journal.expected_after_fields) THEN
            RAISE EXCEPTION 'e2e suspicious post-image does not match the journal';
        END IF;
        IF journal.existed_before THEN
            UPDATE suspicious_contract_verdicts
            SET contract_verdict = restored.contract_verdict,
                comment = restored.comment,
                updated_at = restored.updated_at,
                updated_by = restored.updated_by,
                e2e_run_id = restored.e2e_run_id,
                e2e_actor_id = restored.e2e_actor_id
            FROM jsonb_populate_record(
                NULL::suspicious_contract_verdicts,
                journal.before_fields
            ) restored
            WHERE suspicious_contract_verdicts.contract_id = requested_contract_id;
        ELSE
            DELETE FROM suspicious_contract_verdicts
            WHERE contract_id = requested_contract_id
              AND e2e_run_id = requested_run_id;
        END IF;
    END IF;

    DELETE FROM indicator_feedback
    WHERE contract_id = requested_contract_id
      AND e2e_run_id = requested_run_id;
    DELETE FROM suspicious_contract_verdict_history
    WHERE contract_id = requested_contract_id
      AND e2e_run_id = requested_run_id;
    DELETE FROM e2e_suspicious_rollback_journal
    WHERE run_id = requested_run_id
      AND contract_id = requested_contract_id;
END;
$$;

CREATE FUNCTION public.start_e2e_run_recovery(requested_run_id uuid, requested_actor_id integer) RETURNS void
    LANGUAGE plpgsql
    AS $$
DECLARE
    current_state TEXT;
BEGIN
    PERFORM pg_advisory_xact_lock(4995147045613917516);
    SELECT state
    INTO current_state
    FROM e2e_test_runs
    WHERE run_id = requested_run_id
      AND app_user_id = requested_actor_id
    FOR UPDATE;
    IF NOT FOUND THEN
        RETURN;
    END IF;
    IF current_state = 'finished' THEN
        RETURN;
    END IF;

    UPDATE e2e_test_runs
    SET state = 'recovery_required',
        closing_at = COALESCE(closing_at, NOW()),
        recovery_required_at = COALESCE(recovery_required_at, NOW()),
        cleanup_attempts = cleanup_attempts + 1,
        cleanup_error = NULL
    WHERE run_id = requested_run_id;
    DELETE FROM e2e_test_sessions WHERE run_id = requested_run_id;
    DELETE FROM e2e_test_run_leases WHERE run_id = requested_run_id;
END;
$$;

CREATE FUNCTION public.sync_contracts_trade_method_id() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.fakt_trade_name IS NULL OR NEW.fakt_trade_name = '' THEN
        NEW.trade_method_id := NULL;
        RETURN NEW;
    END IF;

    SELECT id INTO NEW.trade_method_id
    FROM public.ref_trade_methods
    WHERE name = NEW.fakt_trade_name;

    IF NEW.trade_method_id IS NULL THEN
        BEGIN
            INSERT INTO public.ref_trade_methods (name, name_kk)
            VALUES (NEW.fakt_trade_name, NULLIF(NEW.fakt_trade_name_kk, ''))
            RETURNING id INTO NEW.trade_method_id;
        EXCEPTION
            WHEN unique_violation THEN
                SELECT id INTO NEW.trade_method_id
                FROM public.ref_trade_methods
                WHERE name = NEW.fakt_trade_name;
        END;
    ELSIF NEW.fakt_trade_name_kk IS NOT NULL AND NEW.fakt_trade_name_kk <> '' THEN
        UPDATE public.ref_trade_methods
        SET name_kk = NEW.fakt_trade_name_kk
        WHERE id = NEW.trade_method_id
          AND COALESCE(name_kk, '') = '';
    END IF;

    RETURN NEW;
END;
$$;

CREATE FUNCTION public.sync_indicator_trade_method_id() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
BEGIN
    IF NEW.fakt_trade_name IS NOT NULL AND NEW.fakt_trade_name <> '' THEN
        SELECT id INTO NEW.trade_method_id
        FROM public.ref_trade_methods
        WHERE name = NEW.fakt_trade_name;
    ELSE
        NEW.trade_method_id := NULL;
    END IF;
    RETURN NEW;
END;
$$;

CREATE FUNCTION public.validate_e2e_provenance() RETURNS trigger
    LANGUAGE plpgsql
    AS $$
DECLARE
    provenance JSONB := to_jsonb(NEW);
    run_value TEXT := COALESCE(
        provenance ->> 'e2e_run_id',
        provenance ->> 'run_id'
    );
    actor_value TEXT := provenance ->> 'e2e_actor_id';
BEGIN
    IF TG_OP = 'UPDATE' AND
       (to_jsonb(OLD) ->> 'e2e_run_id') IS NOT DISTINCT FROM
           (to_jsonb(NEW) ->> 'e2e_run_id') AND
       (to_jsonb(OLD) ->> 'run_id') IS NOT DISTINCT FROM
           (to_jsonb(NEW) ->> 'run_id') AND
       (to_jsonb(OLD) ->> 'e2e_actor_id') IS NOT DISTINCT FROM
           (to_jsonb(NEW) ->> 'e2e_actor_id') THEN
        RETURN NEW;
    END IF;
    IF run_value IS NULL AND actor_value IS NULL THEN
        RETURN NEW;
    END IF;
    IF run_value IS NULL OR actor_value IS NULL THEN
        RAISE EXCEPTION 'incomplete e2e provenance';
    END IF;
    IF NOT EXISTS (
        SELECT 1
        FROM e2e_test_runs r
        JOIN e2e_test_credentials c ON c.app_user_id = r.app_user_id
        WHERE r.run_id = run_value::UUID
          AND r.app_user_id = actor_value::INTEGER
          AND r.state = 'active'
          AND r.expires_at > clock_timestamp()
          AND c.enabled
    ) THEN
        RAISE EXCEPTION 'e2e provenance does not reference an active principal run';
    END IF;
    RETURN NEW;
END;
$$;

SET default_tablespace = '';

SET default_table_access_method = heap;

CREATE TABLE indicators.accelerated_payments (
    id bigint NOT NULL,
    contract_number_sys text DEFAULT ''::text NOT NULL,
    crdate timestamp with time zone,
    pay_date timestamp with time zone,
    pay_sum numeric DEFAULT 0 NOT NULL,
    act_types text[],
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    trade_method_id bigint
);

CREATE TABLE indicators.anomalous_prices (
    id bigint NOT NULL,
    contract_id bigint NOT NULL,
    contract_plan_id bigint NOT NULL,
    ref_enstru_code text DEFAULT ''::text NOT NULL,
    ref_enstru_name text,
    ref_units_code text DEFAULT ''::text NOT NULL,
    actual_price numeric DEFAULT 0 NOT NULL,
    compared_price numeric,
    compared_unit_code text DEFAULT ''::text NOT NULL,
    compared_to_source text,
    compared_to text,
    enstru_median_price numeric,
    enstru_deviation_pct numeric,
    goszakup_median_price numeric,
    goszakup_deviation_pct numeric,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    month integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.005');

ALTER TABLE indicators.anomalous_prices ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.anomalous_prices_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE indicators.contract_fragmentation (
    id bigint NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    ref_enstru_code text DEFAULT ''::text NOT NULL,
    ref_enstru_name text,
    ref_enstru_desc text,
    ref_enstru_extra_desc text,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    month_start integer DEFAULT 0 NOT NULL,
    month_end integer DEFAULT 0 NOT NULL,
    total_sum numeric DEFAULT 0 NOT NULL,
    avg_month_sum numeric DEFAULT 0 NOT NULL,
    months_count integer DEFAULT 0 NOT NULL,
    contract_count integer DEFAULT 0 NOT NULL,
    month_sums jsonb,
    has_invalid_bins boolean DEFAULT false NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    assigned_at timestamp with time zone,
    hidden boolean DEFAULT false NOT NULL,
    trade_method_id bigint,
    contracts jsonb,
    calculated_at timestamp with time zone DEFAULT now()
);

ALTER TABLE indicators.contract_fragmentation ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.contract_fragmentation_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE indicators.contract_sum_increase (
    id bigint NOT NULL,
    last_id bigint DEFAULT 0 NOT NULL,
    first_id bigint DEFAULT 0 NOT NULL,
    contract_sum_diff_percent numeric,
    fakt_sum_diff_percent numeric,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    contract_count integer DEFAULT 0 NOT NULL,
    first_contract_sum numeric,
    last_contract_sum numeric,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    trade_method_id bigint,
    last_contract_date timestamp with time zone,
    calculated_at timestamp with time zone DEFAULT now()
);

CREATE TABLE indicators.contract_sum_increase_contracts (
    contract_id bigint NOT NULL,
    contract_sum numeric DEFAULT 0 NOT NULL,
    fakt_sum numeric DEFAULT 0 NOT NULL,
    root_id bigint DEFAULT 0 NOT NULL,
    parent_id bigint DEFAULT 0 NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    crdate timestamp with time zone,
    last_update_date timestamp with time zone,
    fin_year integer DEFAULT 0 NOT NULL
);

ALTER TABLE indicators.contract_sum_increase ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.contract_sum_increase_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE indicators.duplicate_plan_costs (
    id bigint NOT NULL,
    evidence_key text NOT NULL,
    evidence jsonb DEFAULT '{}'::jsonb NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    ref_enstru_code text DEFAULT ''::text NOT NULL,
    ref_enstru_name text,
    ref_units_code text DEFAULT ''::text NOT NULL,
    duplicate_sum numeric DEFAULT 0 NOT NULL,
    duplicate_count integer DEFAULT 0 NOT NULL,
    contract_count integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE indicators.duplicate_plan_costs ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.duplicate_plan_costs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE indicators.minimal_dumping (
    id bigint NOT NULL,
    dumping_percentage numeric DEFAULT 0 NOT NULL,
    total_planned_sum numeric DEFAULT 0 NOT NULL,
    total_contract_sum numeric DEFAULT 0 NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    created_at timestamp with time zone,
    hidden boolean DEFAULT false NOT NULL,
    trade_method_id bigint,
    last_contract_date timestamp with time zone
);

CREATE TABLE indicators.seasonal_year_end_spike (
    id bigint NOT NULL,
    evidence_key text NOT NULL,
    evidence jsonb DEFAULT '{}'::jsonb NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    total_sum numeric DEFAULT 0 NOT NULL,
    december_sum numeric DEFAULT 0 NOT NULL,
    december_share numeric DEFAULT 0 NOT NULL,
    payment_count integer DEFAULT 0 NOT NULL,
    december_payment_count integer DEFAULT 0 NOT NULL,
    contract_count integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE indicators.seasonal_year_end_spike ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.seasonal_year_end_spike_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE indicators.super_dumping (
    id bigint NOT NULL,
    dumping_percentage numeric DEFAULT 0 NOT NULL,
    total_planned_sum numeric DEFAULT 0 NOT NULL,
    total_contract_sum numeric DEFAULT 0 NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    trade_method_id bigint,
    last_contract_date timestamp with time zone
);

CREATE TABLE indicators.unit_quantity_anomalies (
    id bigint NOT NULL,
    evidence_key text NOT NULL,
    evidence jsonb DEFAULT '{}'::jsonb NOT NULL,
    contract_id bigint NOT NULL,
    contract_plan_id bigint NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    year integer DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    ref_enstru_code text DEFAULT ''::text NOT NULL,
    ref_enstru_name text,
    ref_units_code text DEFAULT ''::text NOT NULL,
    quantity numeric DEFAULT 0 NOT NULL,
    amount numeric DEFAULT 0 NOT NULL,
    unit_price numeric DEFAULT 0 NOT NULL,
    group_avg_unit_price numeric DEFAULT 0 NOT NULL,
    group_stddev_unit_price numeric DEFAULT 0 NOT NULL,
    zscore numeric DEFAULT 0 NOT NULL,
    group_size integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE indicators.unit_quantity_anomalies ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME indicators.unit_quantity_anomalies_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE partnerships.joint_bidders_2_identity (
    id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    last_region_id integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_2_workflow (
    id bigint NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_2_years (
    id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    year integer NOT NULL,
    month integer DEFAULT 0 NOT NULL,
    joint_tender_count integer DEFAULT 0 NOT NULL,
    participant_1_total integer DEFAULT 0 NOT NULL,
    participant_2_total integer DEFAULT 0 NOT NULL,
    participant_1_percentage numeric DEFAULT 0 NOT NULL,
    participant_2_percentage numeric DEFAULT 0 NOT NULL,
    max_percentage numeric DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    generation bigint DEFAULT 0 NOT NULL
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.005');

CREATE TABLE partnerships.joint_bidders_recalculation_request (
    singleton boolean DEFAULT true NOT NULL,
    requested_generation bigint CONSTRAINT joint_bidders_recalculation_reque_requested_generation_not_null NOT NULL,
    published_generation bigint DEFAULT 0 CONSTRAINT joint_bidders_recalculation_reque_published_generation_not_null NOT NULL,
    analytics_generation bigint DEFAULT 0 CONSTRAINT joint_bidders_recalculation_reque_analytics_generation_not_null NOT NULL,
    request_reason text NOT NULL,
    staging_capacity_bytes bigint DEFAULT '322122547200'::bigint CONSTRAINT joint_bidders_recalculation_req_staging_capacity_bytes_not_null NOT NULL,
    min_free_space_bytes bigint DEFAULT '68719476736'::bigint CONSTRAINT joint_bidders_recalculation_reque_min_free_space_bytes_not_null NOT NULL,
    requested_at timestamp with time zone DEFAULT now() NOT NULL,
    published_at timestamp with time zone,
    active_serving_generation bigint DEFAULT 0 CONSTRAINT joint_bidders_recalculation__active_serving_generation_not_null NOT NULL,
    active_serving_through_year integer DEFAULT 2015 CONSTRAINT joint_bidders_recalculation_active_serving_through_yea_not_null NOT NULL,
    packet_temp_capacity_bytes bigint,
    packet_wal_capacity_bytes bigint,
    packet_input_row_limit bigint DEFAULT 50000 CONSTRAINT joint_bidders_recalculation_req_packet_input_row_limit_not_null NOT NULL,
    packet_temp_bytes_per_input_row bigint DEFAULT 2048 CONSTRAINT joint_bidders_recalculation_packet_temp_bytes_per_inpu_not_null NOT NULL,
    packet_wal_bytes_per_output_row bigint DEFAULT 4096 CONSTRAINT joint_bidders_recalculation_packet_wal_bytes_per_outpu_not_null NOT NULL,
    packet_fixed_overhead_bytes bigint DEFAULT 67108864 CONSTRAINT joint_bidders_recalculation_packet_fixed_overhead_byte_not_null NOT NULL,
    capacity_attested_at timestamp with time zone,
    CONSTRAINT joint_bidders_recalculation_reques_staging_capacity_bytes_check CHECK ((staging_capacity_bytes > 0)),
    CONSTRAINT joint_bidders_recalculation_request_analytics_generation_check CHECK ((analytics_generation >= 0)),
    CONSTRAINT joint_bidders_recalculation_request_check CHECK ((published_generation <= requested_generation)),
    CONSTRAINT joint_bidders_recalculation_request_check1 CHECK ((analytics_generation <= published_generation)),
    CONSTRAINT joint_bidders_recalculation_request_min_free_space_bytes_check CHECK ((min_free_space_bytes >= 0)),
    CONSTRAINT joint_bidders_recalculation_request_published_generation_check CHECK ((published_generation >= 0)),
    CONSTRAINT joint_bidders_recalculation_request_requested_generation_check CHECK ((requested_generation > 0)),
    CONSTRAINT joint_bidders_recalculation_request_singleton_check CHECK (singleton)
);

CREATE VIEW partnerships.joint_bidders_2_active AS
 SELECT live.id,
    live.generation,
    live.participant_bin_1,
    live.participant_bin_2,
    live.year,
    live.month,
    live.joint_tender_count,
    live.participant_1_total,
    live.participant_2_total,
    live.participant_1_percentage,
    live.participant_2_percentage,
    live.max_percentage,
    live.region_id,
    workflow.status,
    workflow.reason,
    workflow.assigned_to,
    workflow.hidden,
    identity.created_at,
    GREATEST(live.updated_at, workflow.updated_at) AS updated_at
   FROM ((partnerships.joint_bidders_2_years live
     JOIN partnerships.joint_bidders_2_identity identity ON ((identity.id = live.id)))
     JOIN partnerships.joint_bidders_2_workflow workflow ON ((workflow.id = identity.id)))
  WHERE (EXISTS ( SELECT 1
           FROM partnerships.joint_bidders_recalculation_request request
          WHERE (request.singleton AND (((request.active_serving_generation = 0) AND (live.generation = 0)) OR ((request.active_serving_generation > 0) AND (((live.generation = request.active_serving_generation) AND ((live.year >= 2016) AND (live.year <= request.active_serving_through_year))) OR ((live.generation = 0) AND ((live.year < 2016) OR (live.year > request.active_serving_through_year)))))))));

ALTER TABLE partnerships.joint_bidders_2_identity ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME partnerships.joint_bidders_2_identity_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE partnerships.joint_bidders_2_shadow (
    run_id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    joint_tender_count integer NOT NULL,
    participant_1_total integer NOT NULL,
    participant_2_total integer NOT NULL,
    participant_1_percentage numeric NOT NULL,
    participant_2_percentage numeric NOT NULL,
    max_percentage numeric NOT NULL,
    region_id integer NOT NULL
);

CREATE SEQUENCE partnerships.joint_bidders_2_years_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE partnerships.joint_bidders_2_years_id_seq OWNED BY partnerships.joint_bidders_2_years.id;

CREATE TABLE partnerships.joint_bidders_3_identity (
    id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    participant_bin_3 text NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    last_region_id integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_3_workflow (
    id bigint NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_3_years (
    id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    participant_bin_3 text NOT NULL,
    year integer NOT NULL,
    month integer DEFAULT 0 NOT NULL,
    joint_tender_count integer DEFAULT 0 NOT NULL,
    participant_1_total integer DEFAULT 0 NOT NULL,
    participant_2_total integer DEFAULT 0 NOT NULL,
    participant_3_total integer DEFAULT 0 NOT NULL,
    participant_1_percentage numeric DEFAULT 0 NOT NULL,
    participant_2_percentage numeric DEFAULT 0 NOT NULL,
    participant_3_percentage numeric DEFAULT 0 NOT NULL,
    max_percentage numeric DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now(),
    generation bigint DEFAULT 0 NOT NULL
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.005');

CREATE VIEW partnerships.joint_bidders_3_active AS
 SELECT live.id,
    live.generation,
    live.participant_bin_1,
    live.participant_bin_2,
    live.participant_bin_3,
    live.year,
    live.month,
    live.joint_tender_count,
    live.participant_1_total,
    live.participant_2_total,
    live.participant_3_total,
    live.participant_1_percentage,
    live.participant_2_percentage,
    live.participant_3_percentage,
    live.max_percentage,
    live.region_id,
    workflow.status,
    workflow.reason,
    workflow.assigned_to,
    workflow.hidden,
    identity.created_at,
    GREATEST(live.updated_at, workflow.updated_at) AS updated_at
   FROM ((partnerships.joint_bidders_3_years live
     JOIN partnerships.joint_bidders_3_identity identity ON ((identity.id = live.id)))
     JOIN partnerships.joint_bidders_3_workflow workflow ON ((workflow.id = identity.id)))
  WHERE (EXISTS ( SELECT 1
           FROM partnerships.joint_bidders_recalculation_request request
          WHERE (request.singleton AND (((request.active_serving_generation = 0) AND (live.generation = 0)) OR ((request.active_serving_generation > 0) AND (((live.generation = request.active_serving_generation) AND ((live.year >= 2016) AND (live.year <= request.active_serving_through_year))) OR ((live.generation = 0) AND ((live.year < 2016) OR (live.year > request.active_serving_through_year)))))))));

ALTER TABLE partnerships.joint_bidders_3_identity ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME partnerships.joint_bidders_3_identity_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE partnerships.joint_bidders_3_shadow (
    run_id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    participant_bin_3 text NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    joint_tender_count integer NOT NULL,
    participant_1_total integer NOT NULL,
    participant_2_total integer NOT NULL,
    participant_3_total integer NOT NULL,
    participant_1_percentage numeric NOT NULL,
    participant_2_percentage numeric NOT NULL,
    participant_3_percentage numeric NOT NULL,
    max_percentage numeric NOT NULL,
    region_id integer NOT NULL
);

CREATE SEQUENCE partnerships.joint_bidders_3_years_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE partnerships.joint_bidders_3_years_id_seq OWNED BY partnerships.joint_bidders_3_years.id;

CREATE TABLE partnerships.joint_bidders_4_years (
    id bigint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    participant_bin_3 text NOT NULL,
    participant_bin_4 text NOT NULL,
    year integer NOT NULL,
    month integer DEFAULT 0 NOT NULL,
    joint_tender_count integer DEFAULT 0 NOT NULL,
    participant_1_total integer DEFAULT 0 NOT NULL,
    participant_2_total integer DEFAULT 0 NOT NULL,
    participant_3_total integer DEFAULT 0 NOT NULL,
    participant_4_total integer DEFAULT 0 NOT NULL,
    participant_1_percentage numeric DEFAULT 0 NOT NULL,
    participant_2_percentage numeric DEFAULT 0 NOT NULL,
    participant_3_percentage numeric DEFAULT 0 NOT NULL,
    participant_4_percentage numeric DEFAULT 0 NOT NULL,
    max_percentage numeric DEFAULT 0 NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE partnerships.joint_bidders_4_years_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE partnerships.joint_bidders_4_years_id_seq OWNED BY partnerships.joint_bidders_4_years.id;

CREATE TABLE partnerships.joint_bidders_event_arity_backfill_report (
    event_id bigint NOT NULL,
    resolved_arity smallint,
    resolution text NOT NULL,
    reported_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_event_arity_backfill_report_check CHECK ((((resolution = 'pair'::text) AND (resolved_arity = 2)) OR ((resolution = 'triple'::text) AND (resolved_arity = 3)) OR ((resolution = ANY (ARRAY['ambiguous'::text, 'missing'::text])) AND (resolved_arity IS NULL)))),
    CONSTRAINT joint_bidders_event_arity_backfill_report_resolution_check CHECK ((resolution = ANY (ARRAY['pair'::text, 'triple'::text, 'ambiguous'::text, 'missing'::text]))),
    CONSTRAINT joint_bidders_event_arity_backfill_report_resolved_arity_check CHECK ((resolved_arity = ANY (ARRAY[2, 3])))
);

CREATE TABLE partnerships.joint_bidders_pair_aggregates (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    scope smallint NOT NULL,
    participant_bin_1 text NOT NULL,
    participant_bin_2 text NOT NULL,
    joint_tender_count integer NOT NULL,
    region_counts jsonb NOT NULL,
    CONSTRAINT joint_bidders_pair_aggregates_check CHECK ((participant_bin_1 < participant_bin_2)),
    CONSTRAINT joint_bidders_pair_aggregates_joint_tender_count_check CHECK ((joint_tender_count > 0)),
    CONSTRAINT joint_bidders_pair_aggregates_region_counts_check CHECK ((jsonb_typeof(region_counts) = 'object'::text)),
    CONSTRAINT joint_bidders_pair_aggregates_scope_check CHECK ((scope = ANY (ARRAY[2, 3])))
);

CREATE TABLE partnerships.joint_bidders_pair_edges_20260722230000 (
    run_id bigint CONSTRAINT joint_bidders_pair_edges_run_id_not_null NOT NULL,
    year integer CONSTRAINT joint_bidders_pair_edges_year_not_null NOT NULL,
    month integer CONSTRAINT joint_bidders_pair_edges_month_not_null NOT NULL,
    scope smallint CONSTRAINT joint_bidders_pair_edges_scope_not_null NOT NULL,
    trd_buy_id bigint CONSTRAINT joint_bidders_pair_edges_trd_buy_id_not_null NOT NULL,
    region_id integer CONSTRAINT joint_bidders_pair_edges_region_id_not_null NOT NULL,
    participant_bin_1 text CONSTRAINT joint_bidders_pair_edges_participant_bin_1_not_null NOT NULL,
    participant_bin_2 text CONSTRAINT joint_bidders_pair_edges_participant_bin_2_not_null NOT NULL,
    CONSTRAINT joint_bidders_pair_edges_check CHECK ((participant_bin_1 < participant_bin_2)),
    CONSTRAINT joint_bidders_pair_edges_scope_check CHECK ((scope = ANY (ARRAY[2, 3])))
);

CREATE VIEW partnerships.joint_bidders_pair_edges AS
 SELECT run_id,
    year,
    month,
    scope,
    trd_buy_id,
    region_id,
    participant_bin_1,
    participant_bin_2
   FROM partnerships.joint_bidders_pair_edges_20260722230000
 OFFSET 0;

CREATE TABLE partnerships.joint_bidders_pair_finalize (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    pair_row_count bigint NOT NULL,
    pair_checksum bigint NOT NULL,
    anchor_row_count bigint NOT NULL,
    anchor_checksum bigint NOT NULL,
    packet_candidate_count bigint NOT NULL,
    packet_candidate_checksum bigint NOT NULL,
    packet_output_row_count bigint NOT NULL,
    packet_output_checksum bigint NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_pair_finalize_batches (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    packet_number bigint NOT NULL,
    scope smallint NOT NULL,
    aggregate_key_count bigint CONSTRAINT joint_bidders_pair_finalize_batche_aggregate_key_count_not_null NOT NULL,
    output_key_count bigint NOT NULL,
    pair_row_count bigint NOT NULL,
    pair_checksum bigint NOT NULL,
    anchor_row_count bigint NOT NULL,
    anchor_checksum bigint NOT NULL,
    last_bin_1 text NOT NULL,
    last_bin_2 text NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_pair_finalize_batches_aggregate_key_count_check CHECK (((aggregate_key_count >= 1) AND (aggregate_key_count <= 25000))),
    CONSTRAINT joint_bidders_pair_finalize_batches_check CHECK (((aggregate_key_count + output_key_count) <= 50000)),
    CONSTRAINT joint_bidders_pair_finalize_batches_output_key_count_check CHECK (((output_key_count >= 0) AND (output_key_count <= 50000))),
    CONSTRAINT joint_bidders_pair_finalize_batches_scope_check CHECK ((scope = ANY (ARRAY[2, 3])))
);

CREATE TABLE partnerships.joint_bidders_pair_finalize_progress (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    scope smallint DEFAULT 2 NOT NULL,
    last_bin_1 text,
    last_bin_2 text,
    packet_count bigint DEFAULT 0 NOT NULL,
    pair_row_count bigint DEFAULT 0 NOT NULL,
    pair_checksum bigint DEFAULT 0 NOT NULL,
    anchor_row_count bigint DEFAULT 0 NOT NULL,
    anchor_checksum bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_pair_finalize_progress_scope_check CHECK ((scope = ANY (ARRAY[2, 3, 4])))
);

CREATE TABLE partnerships.joint_bidders_pair_packets_20260722230000 (
    run_id bigint CONSTRAINT joint_bidders_pair_packets_run_id_not_null NOT NULL,
    year integer CONSTRAINT joint_bidders_pair_packets_year_not_null NOT NULL,
    month integer CONSTRAINT joint_bidders_pair_packets_month_not_null NOT NULL,
    scope smallint CONSTRAINT joint_bidders_pair_packets_scope_not_null NOT NULL,
    trd_buy_id bigint CONSTRAINT joint_bidders_pair_packets_trd_buy_id_not_null NOT NULL,
    region_id integer CONSTRAINT joint_bidders_pair_packets_region_id_not_null NOT NULL,
    candidate_start bigint CONSTRAINT joint_bidders_pair_packets_candidate_start_not_null NOT NULL,
    candidate_end bigint CONSTRAINT joint_bidders_pair_packets_candidate_end_not_null NOT NULL,
    member_count integer CONSTRAINT joint_bidders_pair_packets_member_count_not_null NOT NULL,
    input_row_count bigint CONSTRAINT joint_bidders_pair_packets_input_row_count_not_null NOT NULL,
    candidate_count bigint CONSTRAINT joint_bidders_pair_packets_candidate_count_not_null NOT NULL,
    candidate_checksum bigint CONSTRAINT joint_bidders_pair_packets_candidate_checksum_not_null NOT NULL,
    output_row_count bigint CONSTRAINT joint_bidders_pair_packets_output_row_count_not_null NOT NULL,
    output_checksum bigint CONSTRAINT joint_bidders_pair_packets_output_checksum_not_null NOT NULL,
    completed_at timestamp with time zone DEFAULT now() CONSTRAINT joint_bidders_pair_packets_completed_at_not_null NOT NULL,
    CONSTRAINT joint_bidders_pair_packets_candidate_start_check CHECK ((candidate_start >= 0)),
    CONSTRAINT joint_bidders_pair_packets_check CHECK ((candidate_end > candidate_start)),
    CONSTRAINT joint_bidders_pair_packets_check1 CHECK (((input_row_count = member_count) AND (input_row_count <= 50000))),
    CONSTRAINT joint_bidders_pair_packets_check2 CHECK (((candidate_count = (candidate_end - candidate_start)) AND (candidate_count <= 50000))),
    CONSTRAINT joint_bidders_pair_packets_member_count_check CHECK ((member_count >= 2)),
    CONSTRAINT joint_bidders_pair_packets_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_pair_packets_output_row_count_check CHECK ((output_row_count >= 0)),
    CONSTRAINT joint_bidders_pair_packets_scope_check CHECK ((scope = ANY (ARRAY[2, 3]))),
    CONSTRAINT joint_bidders_pair_packets_year_check CHECK ((year >= 2016))
);

CREATE VIEW partnerships.joint_bidders_pair_packets AS
 SELECT run_id,
    year,
    month,
    scope,
    trd_buy_id,
    region_id,
    candidate_start,
    candidate_end,
    member_count,
    input_row_count,
    candidate_count,
    candidate_checksum,
    output_row_count,
    output_checksum,
    completed_at
   FROM partnerships.joint_bidders_pair_packets_20260722230000
 OFFSET 0;

CREATE TABLE partnerships.joint_bidders_pair_packets_20260723010000 (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    packet_number bigint CONSTRAINT joint_bidders_pair_packets_2026072301000_packet_number_not_null NOT NULL,
    trd_buy_id bigint NOT NULL,
    member_count integer NOT NULL,
    input_row_count bigint CONSTRAINT joint_bidders_pair_packets_20260723010_input_row_count_not_null NOT NULL,
    candidate_count bigint CONSTRAINT joint_bidders_pair_packets_20260723010_candidate_count_not_null NOT NULL,
    candidate_checksum bigint CONSTRAINT joint_bidders_pair_packets_20260723_candidate_checksum_not_null NOT NULL,
    output_row_count bigint CONSTRAINT joint_bidders_pair_packets_2026072301_output_row_count_not_null NOT NULL,
    output_checksum bigint CONSTRAINT joint_bidders_pair_packets_20260723010_output_checksum_not_null NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_pair_packets_20260723010000_candidate_count_check CHECK (((candidate_count >= 0) AND (candidate_count <= 19900))),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_check CHECK ((input_row_count = member_count)),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_check1 CHECK ((((output_row_count >= 0) AND (output_row_count <= 100000)) AND (output_row_count <= (candidate_count * 2)))),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_member_count_check CHECK (((member_count >= 1) AND (member_count <= 200))),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_packet_number_check CHECK ((packet_number > 0)),
    CONSTRAINT joint_bidders_pair_packets_20260723010000_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_publication_progress (
    run_id bigint NOT NULL,
    combination_size smallint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    last_bin_1 text,
    last_bin_2 text,
    last_bin_3 text,
    packet_count bigint DEFAULT 0 NOT NULL,
    processed_key_count bigint DEFAULT 0 NOT NULL,
    checksum bigint DEFAULT 0 NOT NULL,
    completed boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_publication_progress_combination_size_check CHECK ((combination_size = ANY (ARRAY[2, 3])))
);

CREATE TABLE partnerships.joint_bidders_recalculation_batches (
    run_id bigint NOT NULL,
    combination_size smallint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    candidate_count numeric DEFAULT 0 NOT NULL,
    row_count bigint DEFAULT 0 NOT NULL,
    byte_count bigint DEFAULT 0 NOT NULL,
    checksum bigint DEFAULT 0 NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_recalculation_batches_byte_count_check CHECK ((byte_count >= 0)),
    CONSTRAINT joint_bidders_recalculation_batches_candidate_count_check CHECK ((candidate_count >= (0)::numeric)),
    CONSTRAINT joint_bidders_recalculation_batches_combination_size_check CHECK ((combination_size = ANY (ARRAY[2, 3]))),
    CONSTRAINT joint_bidders_recalculation_batches_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_recalculation_batches_row_count_check CHECK ((row_count >= 0)),
    CONSTRAINT joint_bidders_recalculation_batches_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_recalculation_runs (
    id bigint NOT NULL,
    generation bigint NOT NULL,
    target_threshold numeric NOT NULL,
    through_year integer NOT NULL,
    status text DEFAULT 'building'::text NOT NULL,
    snapshot_completed_at timestamp with time zone,
    snapshot_membership_count bigint DEFAULT 0 CONSTRAINT joint_bidders_recalculation__snapshot_membership_count_not_null NOT NULL,
    snapshot_checksum bigint,
    expected_pair_candidates numeric DEFAULT 0 CONSTRAINT joint_bidders_recalculation_r_expected_pair_candidates_not_null NOT NULL,
    expected_triple_candidates numeric DEFAULT 0 CONSTRAINT joint_bidders_recalculation_expected_triple_candidates_not_null NOT NULL,
    estimated_staging_bytes numeric DEFAULT 0 CONSTRAINT joint_bidders_recalculation_ru_estimated_staging_bytes_not_null NOT NULL,
    failure_reason text,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    published_at timestamp with time zone,
    retained_until timestamp with time zone,
    publication_validated_at timestamp with time zone,
    CONSTRAINT joint_bidders_recalculation_ru_expected_triple_candidates_check CHECK ((expected_triple_candidates >= (0)::numeric)),
    CONSTRAINT joint_bidders_recalculation_run_snapshot_membership_count_check CHECK ((snapshot_membership_count >= 0)),
    CONSTRAINT joint_bidders_recalculation_runs_estimated_staging_bytes_check CHECK ((estimated_staging_bytes >= (0)::numeric)),
    CONSTRAINT joint_bidders_recalculation_runs_expected_pair_candidates_check CHECK ((expected_pair_candidates >= (0)::numeric)),
    CONSTRAINT joint_bidders_recalculation_runs_generation_check CHECK ((generation > 0)),
    CONSTRAINT joint_bidders_recalculation_runs_status_check CHECK ((status = ANY (ARRAY['building'::text, 'published'::text, 'failed'::text, 'aborted'::text]))),
    CONSTRAINT joint_bidders_recalculation_runs_target_threshold_check CHECK ((target_threshold = (70)::numeric)),
    CONSTRAINT joint_bidders_recalculation_runs_through_year_check CHECK ((through_year >= 2016))
);

ALTER TABLE partnerships.joint_bidders_recalculation_runs ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME partnerships.joint_bidders_recalculation_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE partnerships.joint_bidders_snapshot_batches (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    membership_count bigint NOT NULL,
    byte_count bigint DEFAULT 0 NOT NULL,
    checksum bigint NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_snapshot_batches_byte_count_check CHECK ((byte_count >= 0)),
    CONSTRAINT joint_bidders_snapshot_batches_membership_count_check CHECK ((membership_count >= 0)),
    CONSTRAINT joint_bidders_snapshot_batches_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_snapshot_batches_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_snapshot_packets (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    packet_number bigint NOT NULL,
    first_tender_id bigint NOT NULL,
    last_tender_id bigint NOT NULL,
    tender_count integer NOT NULL,
    input_row_count bigint NOT NULL,
    row_count bigint NOT NULL,
    byte_count bigint NOT NULL,
    checksum bigint NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_snapshot_packets_byte_count_check CHECK ((byte_count >= 0)),
    CONSTRAINT joint_bidders_snapshot_packets_check CHECK ((last_tender_id >= first_tender_id)),
    CONSTRAINT joint_bidders_snapshot_packets_check1 CHECK ((row_count = input_row_count)),
    CONSTRAINT joint_bidders_snapshot_packets_input_row_count_check CHECK (((input_row_count >= 0) AND (input_row_count <= 20000))),
    CONSTRAINT joint_bidders_snapshot_packets_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_snapshot_packets_packet_number_check CHECK ((packet_number > 0)),
    CONSTRAINT joint_bidders_snapshot_packets_tender_count_check CHECK (((tender_count >= 1) AND (tender_count <= 500))),
    CONSTRAINT joint_bidders_snapshot_packets_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_supplier_totals (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    scope smallint NOT NULL,
    supplier_bin text NOT NULL,
    total_tenders integer NOT NULL,
    CONSTRAINT joint_bidders_supplier_totals_scope_check CHECK ((scope = ANY (ARRAY[2, 3]))),
    CONSTRAINT joint_bidders_supplier_totals_total_tenders_check CHECK ((total_tenders > 0))
);

CREATE TABLE partnerships.joint_bidders_tender_membership_snapshot (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    trd_buy_id bigint NOT NULL,
    supplier_bin text NOT NULL,
    region_id integer NOT NULL,
    tender_region_id integer CONSTRAINT joint_bidders_tender_membership_snaps_tender_region_id_not_null NOT NULL,
    CONSTRAINT joint_bidders_tender_membership_snapshot_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_tender_membership_snapshot_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_triple_accumulator_20260722100000 (
    run_id bigint CONSTRAINT joint_bidders_triple_accumulator_run_id_not_null NOT NULL,
    year integer CONSTRAINT joint_bidders_triple_accumulator_year_not_null NOT NULL,
    month integer CONSTRAINT joint_bidders_triple_accumulator_month_not_null NOT NULL,
    participant_bin_1 text CONSTRAINT joint_bidders_triple_accumulator_participant_bin_1_not_null NOT NULL,
    participant_bin_2 text CONSTRAINT joint_bidders_triple_accumulator_participant_bin_2_not_null NOT NULL,
    participant_bin_3 text CONSTRAINT joint_bidders_triple_accumulator_participant_bin_3_not_null NOT NULL,
    region_id integer CONSTRAINT joint_bidders_triple_accumulator_region_id_not_null NOT NULL,
    joint_tender_count bigint CONSTRAINT joint_bidders_triple_accumulator_joint_tender_count_not_null NOT NULL,
    CONSTRAINT joint_bidders_triple_accumulator_joint_tender_count_check CHECK ((joint_tender_count > 0))
);

CREATE TABLE partnerships.joint_bidders_triple_anchor_edges (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    anchor_bin text NOT NULL,
    neighbor_bin text NOT NULL,
    joint_tender_count integer NOT NULL,
    anchor_total integer NOT NULL,
    anchor_percentage numeric NOT NULL,
    CONSTRAINT joint_bidders_triple_anchor_edges_check CHECK ((anchor_total >= joint_tender_count)),
    CONSTRAINT joint_bidders_triple_anchor_edges_check1 CHECK ((anchor_bin <> neighbor_bin)),
    CONSTRAINT joint_bidders_triple_anchor_edges_joint_tender_count_check CHECK ((joint_tender_count >= 3)),
    CONSTRAINT joint_bidders_triple_anchor_edges_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_triple_anchor_edges_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_triple_batch_progress (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    last_anchor_bin text,
    current_anchor_bin text,
    last_neighbor_1 text,
    last_neighbor_2 text,
    packet_count bigint DEFAULT 0 NOT NULL,
    candidate_count bigint DEFAULT 0 NOT NULL,
    candidate_checksum bigint DEFAULT 0 NOT NULL,
    output_row_count bigint DEFAULT 0 NOT NULL,
    output_checksum bigint DEFAULT 0 NOT NULL,
    completed boolean DEFAULT false NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE partnerships.joint_bidders_triple_finalize_batches (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    batch_number integer NOT NULL,
    row_count bigint NOT NULL,
    byte_count bigint NOT NULL,
    checksum bigint NOT NULL,
    last_bin_1 text NOT NULL,
    last_bin_2 text NOT NULL,
    last_bin_3 text NOT NULL,
    completed_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT joint_bidders_triple_finalize_batches_batch_number_check CHECK ((batch_number > 0)),
    CONSTRAINT joint_bidders_triple_finalize_batches_byte_count_check CHECK ((byte_count >= 0)),
    CONSTRAINT joint_bidders_triple_finalize_batches_row_count_check CHECK (((row_count >= 1) AND (row_count <= 50000)))
);

CREATE TABLE partnerships.joint_bidders_triple_packets_20260722230000 (
    run_id bigint CONSTRAINT joint_bidders_triple_packets_run_id_not_null1 NOT NULL,
    year integer CONSTRAINT joint_bidders_triple_packets_year_not_null1 NOT NULL,
    month integer CONSTRAINT joint_bidders_triple_packets_month_not_null1 NOT NULL,
    anchor_bin text CONSTRAINT joint_bidders_triple_packets_anchor_bin_not_null NOT NULL,
    candidate_start bigint CONSTRAINT joint_bidders_triple_packets_candidate_start_not_null1 NOT NULL,
    candidate_end bigint CONSTRAINT joint_bidders_triple_packets_candidate_end_not_null1 NOT NULL,
    candidate_count bigint CONSTRAINT joint_bidders_triple_packets_candidate_count_not_null1 NOT NULL,
    input_row_count bigint CONSTRAINT joint_bidders_triple_packets_input_row_count_not_null NOT NULL,
    candidate_checksum bigint CONSTRAINT joint_bidders_triple_packets_candidate_checksum_not_null NOT NULL,
    validated boolean DEFAULT false CONSTRAINT joint_bidders_triple_packets_validated_not_null NOT NULL,
    publication_validated boolean DEFAULT false CONSTRAINT joint_bidders_triple_packets_publication_validated_not_null NOT NULL,
    output_row_count bigint CONSTRAINT joint_bidders_triple_packets_output_row_count_not_null NOT NULL,
    output_checksum bigint CONSTRAINT joint_bidders_triple_packets_output_checksum_not_null NOT NULL,
    completed_at timestamp with time zone DEFAULT now() CONSTRAINT joint_bidders_triple_packets_completed_at_not_null1 NOT NULL,
    CONSTRAINT joint_bidders_triple_packets_candidate_start_check1 CHECK ((candidate_start >= 0)),
    CONSTRAINT joint_bidders_triple_packets_check2 CHECK ((candidate_end > candidate_start)),
    CONSTRAINT joint_bidders_triple_packets_check3 CHECK (((candidate_count = (candidate_end - candidate_start)) AND (candidate_count <= 50000))),
    CONSTRAINT joint_bidders_triple_packets_input_row_count_check CHECK (((input_row_count >= 0) AND (input_row_count <= 50000))),
    CONSTRAINT joint_bidders_triple_packets_month_check1 CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_triple_packets_output_row_count_check CHECK ((output_row_count >= 0)),
    CONSTRAINT joint_bidders_triple_packets_year_check1 CHECK ((year >= 2016))
);

CREATE VIEW partnerships.joint_bidders_triple_packets AS
 SELECT run_id,
    year,
    month,
    anchor_bin,
    candidate_start,
    candidate_end,
    candidate_count,
    input_row_count,
    candidate_checksum,
    validated,
    publication_validated,
    output_row_count,
    output_checksum,
    completed_at
   FROM partnerships.joint_bidders_triple_packets_20260722230000
 OFFSET 0;

CREATE TABLE partnerships.joint_bidders_triple_packets_20260722100000 (
    run_id bigint CONSTRAINT joint_bidders_triple_packets_run_id_not_null NOT NULL,
    year integer CONSTRAINT joint_bidders_triple_packets_year_not_null NOT NULL,
    month integer CONSTRAINT joint_bidders_triple_packets_month_not_null NOT NULL,
    trd_buy_id bigint CONSTRAINT joint_bidders_triple_packets_trd_buy_id_not_null NOT NULL,
    candidate_start bigint CONSTRAINT joint_bidders_triple_packets_candidate_start_not_null NOT NULL,
    candidate_end bigint CONSTRAINT joint_bidders_triple_packets_candidate_end_not_null NOT NULL,
    candidate_count bigint CONSTRAINT joint_bidders_triple_packets_candidate_count_not_null NOT NULL,
    checksum bigint CONSTRAINT joint_bidders_triple_packets_checksum_not_null NOT NULL,
    completed_at timestamp with time zone DEFAULT now() CONSTRAINT joint_bidders_triple_packets_completed_at_not_null NOT NULL,
    CONSTRAINT joint_bidders_triple_packets_candidate_start_check CHECK ((candidate_start >= 0)),
    CONSTRAINT joint_bidders_triple_packets_check CHECK ((candidate_end > candidate_start)),
    CONSTRAINT joint_bidders_triple_packets_check1 CHECK ((candidate_count = (candidate_end - candidate_start))),
    CONSTRAINT joint_bidders_triple_packets_month_check CHECK (((month >= 0) AND (month <= 12))),
    CONSTRAINT joint_bidders_triple_packets_year_check CHECK ((year >= 2016))
);

CREATE TABLE partnerships.joint_bidders_triple_packets_20260723010000 (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    packet_number bigint CONSTRAINT joint_bidders_triple_packets_20260723010_packet_number_not_null NOT NULL,
    anchor_bin text NOT NULL,
    first_neighbor_1 text CONSTRAINT joint_bidders_triple_packets_20260723_first_neighbor_1_not_null NOT NULL,
    first_neighbor_2 text CONSTRAINT joint_bidders_triple_packets_20260723_first_neighbor_2_not_null NOT NULL,
    last_neighbor_1 text CONSTRAINT joint_bidders_triple_packets_202607230_last_neighbor_1_not_null NOT NULL,
    last_neighbor_2 text CONSTRAINT joint_bidders_triple_packets_202607230_last_neighbor_2_not_null NOT NULL,
    subrange_last_tender_id bigint,
    candidate_count bigint CONSTRAINT joint_bidders_triple_packets_202607230_candidate_count_not_null NOT NULL,
    input_row_count bigint CONSTRAINT joint_bidders_triple_packets_202607230_input_row_count_not_null NOT NULL,
    candidate_checksum bigint CONSTRAINT joint_bidders_triple_packets_202607_candidate_checksum_not_null NOT NULL,
    output_row_count bigint CONSTRAINT joint_bidders_triple_packets_20260723_output_row_count_not_null NOT NULL,
    output_checksum bigint CONSTRAINT joint_bidders_triple_packets_202607230_output_checksum_not_null NOT NULL,
    publication_validated boolean DEFAULT false CONSTRAINT joint_bidders_triple_packets_202_publication_validated_not_null NOT NULL,
    completed_at timestamp with time zone DEFAULT now() CONSTRAINT joint_bidders_triple_packets_202607230100_completed_at_not_null NOT NULL,
    CONSTRAINT joint_bidders_triple_packets_202607230100_candidate_count_check CHECK (((candidate_count >= 0) AND (candidate_count <= 50000))),
    CONSTRAINT joint_bidders_triple_packets_202607230100_input_row_count_check CHECK (((input_row_count >= 0) AND (input_row_count <= 50000))),
    CONSTRAINT joint_bidders_triple_packets_20260723010_output_row_count_check CHECK ((output_row_count >= 0))
);

CREATE TABLE partnerships.joint_bidders_triple_partial (
    run_id bigint NOT NULL,
    year integer NOT NULL,
    month integer NOT NULL,
    anchor_bin text NOT NULL,
    neighbor_1 text NOT NULL,
    neighbor_2 text NOT NULL,
    bin_1 text NOT NULL,
    bin_2 text NOT NULL,
    bin_3 text NOT NULL,
    driver_bin text NOT NULL,
    last_tender_id bigint NOT NULL,
    scanned_rows bigint NOT NULL,
    joint_tender_count bigint NOT NULL,
    region_counts jsonb NOT NULL
);

CREATE TABLE partnerships.partnership_intensity_years (
    id bigint NOT NULL,
    customer_bin text NOT NULL,
    supplier_bin text NOT NULL,
    year integer NOT NULL,
    count integer DEFAULT 0,
    supplier_percentage numeric DEFAULT 0,
    customer_percentage numeric DEFAULT 0,
    region_id integer DEFAULT 0 NOT NULL,
    status integer DEFAULT 1 NOT NULL,
    reason text,
    assigned_to text,
    hidden boolean DEFAULT false,
    created_at timestamp with time zone DEFAULT now(),
    updated_at timestamp with time zone DEFAULT now()
)
WITH (autovacuum_vacuum_scale_factor='0.005', autovacuum_analyze_scale_factor='0.005');

CREATE SEQUENCE partnerships.partnership_intensity_years_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE partnerships.partnership_intensity_years_id_seq OWNED BY partnerships.partnership_intensity_years.id;

CREATE TABLE public.acts (
    contract_id bigint NOT NULL,
    type_act text NOT NULL
);

CREATE VIEW public.adalqarau_pg_stat_statements AS
 SELECT dbid,
    queryid,
    calls,
    total_exec_time,
    mean_exec_time,
    rows,
    shared_blks_hit,
    shared_blks_read,
    temp_blks_read,
    temp_blks_written,
    temp_blk_read_time,
    temp_blk_write_time,
    wal_bytes
   FROM public.pg_stat_statements;

CREATE VIEW public.adalqarau_pg_stat_statements_info AS
 SELECT stats_reset,
    dealloc
   FROM public.pg_stat_statements_info;

CREATE TABLE public.analytics_company_indicator_counts (
    bin text NOT NULL,
    contract_sum_increase integer DEFAULT 0 CONSTRAINT analytics_company_indicator_coun_contract_sum_increase_not_null NOT NULL,
    partnership_intensity integer DEFAULT 0 CONSTRAINT analytics_company_indicator_coun_partnership_intensity_not_null NOT NULL,
    accelerated_payments integer DEFAULT 0 CONSTRAINT analytics_company_indicator_count_accelerated_payments_not_null NOT NULL,
    super_dumping integer DEFAULT 0 NOT NULL,
    minimal_dumping integer DEFAULT 0 NOT NULL,
    joint_bidders integer DEFAULT 0 NOT NULL,
    joint_bidders_pairs integer DEFAULT 0 NOT NULL,
    joint_bidders_triples integer DEFAULT 0 CONSTRAINT analytics_company_indicator_coun_joint_bidders_triples_not_null NOT NULL,
    anomalous_prices integer DEFAULT 0 NOT NULL,
    contract_fragmentation integer DEFAULT 0 CONSTRAINT analytics_company_indicator_cou_contract_fragmentation_not_null NOT NULL,
    total_count integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.01');

CREATE TABLE public.analytics_company_indicator_yearly_counts (
    bin text NOT NULL,
    year integer NOT NULL,
    contract_sum_increase integer DEFAULT 0 CONSTRAINT analytics_company_indicator_year_contract_sum_increase_not_null NOT NULL,
    partnership_intensity integer DEFAULT 0 CONSTRAINT analytics_company_indicator_year_partnership_intensity_not_null NOT NULL,
    accelerated_payments integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearl_accelerated_payments_not_null NOT NULL,
    super_dumping integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearly_count_super_dumping_not_null NOT NULL,
    minimal_dumping integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearly_cou_minimal_dumping_not_null NOT NULL,
    joint_bidders integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearly_count_joint_bidders_not_null NOT NULL,
    joint_bidders_pairs integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearly_joint_bidders_pairs_not_null NOT NULL,
    joint_bidders_triples integer DEFAULT 0 CONSTRAINT analytics_company_indicator_year_joint_bidders_triples_not_null NOT NULL,
    anomalous_prices integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yearly_co_anomalous_prices_not_null NOT NULL,
    contract_fragmentation integer DEFAULT 0 CONSTRAINT analytics_company_indicator_yea_contract_fragmentation_not_null NOT NULL,
    total_count integer DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.01');

CREATE TABLE public.analytics_high_risk_cobidders (
    id integer NOT NULL,
    participant_count integer DEFAULT 2 NOT NULL,
    threshold numeric(5,2) DEFAULT 70.0 NOT NULL,
    fin_year integer NOT NULL,
    pair_count bigint NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_high_risk_cobidders_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_high_risk_cobidders_id_seq OWNED BY public.analytics_high_risk_cobidders.id;

CREATE TABLE public.analytics_indicators_by_region (
    id integer NOT NULL,
    region_id integer NOT NULL,
    region_name text NOT NULL,
    indicator text NOT NULL,
    label text NOT NULL,
    fin_year integer NOT NULL,
    pending_count bigint DEFAULT 0 NOT NULL,
    total_contracts bigint DEFAULT 0 NOT NULL,
    contracts_10m_count bigint DEFAULT 0 NOT NULL,
    direct_contracts_count bigint DEFAULT 0 NOT NULL,
    items_100k_count bigint DEFAULT 0 NOT NULL,
    unique_pairs_count bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_indicators_by_region_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_indicators_by_region_id_seq OWNED BY public.analytics_indicators_by_region.id;

CREATE TABLE public.analytics_indicators_by_year (
    id integer NOT NULL,
    indicator text NOT NULL,
    label text NOT NULL,
    fin_year integer NOT NULL,
    pending_count bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_indicators_by_year_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_indicators_by_year_id_seq OWNED BY public.analytics_indicators_by_year.id;

CREATE TABLE public.analytics_market_stats (
    id integer NOT NULL,
    fin_year integer NOT NULL,
    contract_count bigint NOT NULL,
    unique_suppliers bigint NOT NULL,
    unique_customers bigint NOT NULL,
    contracts_10m_count bigint DEFAULT 0 NOT NULL,
    direct_contracts_count bigint DEFAULT 0 NOT NULL,
    items_100k_count bigint DEFAULT 0 NOT NULL,
    unique_pairs_count bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_market_stats_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_market_stats_id_seq OWNED BY public.analytics_market_stats.id;

CREATE TABLE public.analytics_participant_distribution (
    id integer NOT NULL,
    exclude_direct_procurement boolean DEFAULT false CONSTRAINT analytics_participant_distr_exclude_direct_procurement_not_null NOT NULL,
    participant_count integer NOT NULL,
    tender_count bigint NOT NULL,
    label text NOT NULL,
    total_tenders bigint NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_participant_distribution_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_participant_distribution_id_seq OWNED BY public.analytics_participant_distribution.id;

CREATE TABLE public.analytics_partnership_by_trade_method (
    id integer NOT NULL,
    trade_method text NOT NULL,
    trade_method_kk text DEFAULT ''::text NOT NULL,
    fin_year integer NOT NULL,
    pair_count bigint NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_partnership_by_trade_method_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_partnership_by_trade_method_id_seq OWNED BY public.analytics_partnership_by_trade_method.id;

CREATE TABLE public.analytics_regional_trends (
    region_id integer NOT NULL,
    fin_year integer NOT NULL,
    contracts_count bigint DEFAULT 0 NOT NULL,
    contracts_10m_count bigint DEFAULT 0 NOT NULL,
    direct_contracts_count bigint DEFAULT 0 NOT NULL,
    items_100k_count bigint DEFAULT 0 NOT NULL,
    unique_pairs_count bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE TABLE public.analytics_tender_competition (
    id integer NOT NULL,
    exclude_direct_procurement boolean DEFAULT false CONSTRAINT analytics_tender_competitio_exclude_direct_procurement_not_null NOT NULL,
    fin_year integer NOT NULL,
    avg_participants numeric(10,4) NOT NULL,
    total_tenders bigint NOT NULL,
    updated_at timestamp with time zone DEFAULT now()
);

CREATE SEQUENCE public.analytics_tender_competition_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.analytics_tender_competition_id_seq OWNED BY public.analytics_tender_competition.id;

CREATE TABLE public.app_kv_store (
    kv_key text NOT NULL,
    kv_value text NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.archival_contract_sync_tasks (
    id bigint NOT NULL,
    fin_year integer NOT NULL,
    cursor_after bigint DEFAULT 0 NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    lease_owner text,
    leased_until timestamp with time zone,
    contracts_synced integer DEFAULT 0 NOT NULL,
    last_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT archival_contract_sync_tasks_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'completed'::text, 'error'::text])))
);

CREATE SEQUENCE public.archival_contract_sync_tasks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.archival_contract_sync_tasks_id_seq OWNED BY public.archival_contract_sync_tasks.id;

CREATE UNLOGGED TABLE public.cache (
    key text NOT NULL,
    value jsonb NOT NULL,
    expires_at timestamp with time zone NOT NULL
);

CREATE TABLE public.company (
    pid bigint NOT NULL,
    bin text NOT NULL,
    name_ru text NOT NULL,
    full_name_ru text,
    name_kk text,
    full_name_kk text,
    email text,
    phone text,
    website text,
    country_code text,
    qvazi integer DEFAULT 0,
    customer integer DEFAULT 0,
    organizer integer DEFAULT 0,
    mark_national_company integer DEFAULT 0,
    year integer NOT NULL,
    supplier integer DEFAULT 0,
    type_supplier text,
    company_type text
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.005');

CREATE TABLE public.company_reports (
    id bigint NOT NULL,
    bin text NOT NULL,
    report_date date NOT NULL,
    regions_scope text NOT NULL,
    indicators_scope text NOT NULL,
    bucket text NOT NULL,
    object_key text NOT NULL,
    created_by text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    is_deleted boolean DEFAULT false NOT NULL
);

CREATE SEQUENCE public.company_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.company_reports_id_seq OWNED BY public.company_reports.id;

CREATE TABLE public.contract_payments (
    contract_id bigint NOT NULL,
    pay_date timestamp with time zone NOT NULL,
    pay_sum numeric DEFAULT 0 NOT NULL
);

CREATE TABLE public.contract_plans (
    id bigint NOT NULL,
    contract_id bigint NOT NULL,
    rootrecord_id bigint,
    ref_trade_methods_id bigint,
    ref_enstru_code text,
    ref_units_code text,
    code_gu text,
    count double precision,
    ref_months_id bigint,
    ref_pln_point_status_id bigint,
    ref_subject_type_id bigint,
    ref_enstru_id bigint,
    date_create timestamp without time zone,
    "timestamp" timestamp without time zone,
    ref_point_type_id bigint,
    desc_ru text,
    extra_desc_ru text,
    desc_kk text,
    extra_desc_kk text,
    amount numeric,
    price numeric DEFAULT 0 NOT NULL,
    sum1 numeric,
    supply_date_ru text,
    prepayment numeric,
    ref_justification_id bigint,
    ref_amendment_agreem_type_id bigint,
    createdin_act_id bigint,
    is_active integer,
    active_act_id bigint,
    is_deleted integer,
    pln_point_year integer,
    ref_amendm_agreem_justif_id bigint
)
WITH (autovacuum_vacuum_scale_factor='0.02', autovacuum_analyze_scale_factor='0.01');

CREATE TABLE public.contract_sync_chunks (
    id bigint NOT NULL,
    run_id bigint NOT NULL,
    sync_from timestamp with time zone NOT NULL,
    sync_to timestamp with time zone NOT NULL,
    cursor_after bigint DEFAULT 0 NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    lease_owner text,
    leased_until timestamp with time zone,
    contracts_synced integer DEFAULT 0 NOT NULL,
    last_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT contract_sync_chunks_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'completed'::text, 'error'::text])))
);

CREATE SEQUENCE public.contract_sync_chunks_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.contract_sync_chunks_id_seq OWNED BY public.contract_sync_chunks.id;

CREATE TABLE public.contract_sync_runs (
    id bigint NOT NULL,
    mode text NOT NULL,
    sync_from timestamp with time zone NOT NULL,
    sync_to timestamp with time zone NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    error_message text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT contract_sync_runs_mode_check CHECK ((mode = ANY (ARRAY['incremental'::text, 'backfill'::text]))),
    CONSTRAINT contract_sync_runs_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'completed'::text, 'error'::text])))
);

CREATE SEQUENCE public.contract_sync_runs_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.contract_sync_runs_id_seq OWNED BY public.contract_sync_runs.id;

CREATE TABLE public.contracts (
    id bigint NOT NULL,
    contract_number_sys text DEFAULT ''::text NOT NULL,
    crdate timestamp with time zone,
    last_update_date timestamp with time zone,
    contract_sum numeric DEFAULT 0 NOT NULL,
    fakt_sum numeric DEFAULT 0 NOT NULL,
    root_id bigint DEFAULT 0 NOT NULL,
    parent_id bigint DEFAULT 0 NOT NULL,
    trd_buy_id bigint,
    trd_buy_number_anno text DEFAULT ''::text NOT NULL,
    fin_year integer DEFAULT 0 NOT NULL,
    ref_contract_year_type_id bigint DEFAULT 0 NOT NULL,
    ref_contract_status_id bigint DEFAULT 0 NOT NULL,
    ref_subject_type_id bigint DEFAULT 0 NOT NULL,
    ref_contract_type_id bigint DEFAULT 0 NOT NULL,
    organizer boolean DEFAULT false NOT NULL,
    customer_bin text DEFAULT ''::text NOT NULL,
    supplier_bin text DEFAULT ''::text NOT NULL,
    customer_legal_address text DEFAULT ''::text NOT NULL,
    supplier_legal_address text DEFAULT ''::text NOT NULL,
    region_id integer DEFAULT 0 NOT NULL,
    trade_method_id bigint,
    fakt_trade_name text DEFAULT ''::text NOT NULL,
    fakt_trade_name_kk text DEFAULT ''::text NOT NULL
)
WITH (autovacuum_vacuum_scale_factor='0.02', autovacuum_analyze_scale_factor='0.01');

CREATE TABLE public.cron_info (
    id integer NOT NULL,
    entity_type text NOT NULL,
    last_processed_id bigint,
    last_sync_time timestamp with time zone
);

CREATE SEQUENCE public.cron_info_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.cron_info_id_seq OWNED BY public.cron_info.id;

CREATE TABLE public.e2e_company_reports (
    id bigint NOT NULL,
    run_id uuid NOT NULL,
    e2e_actor_id integer NOT NULL,
    bin text NOT NULL,
    report_date date NOT NULL,
    regions_scope text NOT NULL,
    indicators_scope text NOT NULL,
    bucket text NOT NULL,
    object_key text NOT NULL,
    created_by text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE public.e2e_company_reports ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.e2e_company_reports_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.e2e_indicator_rollback_journal (
    run_id uuid NOT NULL,
    e2e_actor_id integer NOT NULL,
    relation_name regclass NOT NULL,
    indicator integer NOT NULL,
    entity_id bigint NOT NULL,
    before_fields jsonb NOT NULL,
    expected_after_fields jsonb NOT NULL,
    baseline_event_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.e2e_login_rate_limits (
    scope text NOT NULL,
    subject_hash text NOT NULL,
    window_started_at timestamp with time zone NOT NULL,
    attempts integer NOT NULL,
    CONSTRAINT e2e_login_rate_limits_attempts_check CHECK ((attempts > 0)),
    CONSTRAINT e2e_login_rate_limits_scope_check CHECK ((scope = ANY (ARRAY['global'::text, 'client'::text]))),
    CONSTRAINT e2e_login_rate_limits_subject_hash_check CHECK ((btrim(subject_hash) <> ''::text))
);

CREATE TABLE public.e2e_suspicious_rollback_journal (
    run_id uuid NOT NULL,
    e2e_actor_id integer NOT NULL,
    contract_id bigint NOT NULL,
    existed_before boolean NOT NULL,
    before_fields jsonb NOT NULL,
    expected_after_fields jsonb NOT NULL,
    baseline_history_id bigint,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.e2e_test_credentials (
    app_user_id integer NOT NULL,
    authula_user_id text NOT NULL,
    password_hash text NOT NULL,
    enabled boolean DEFAULT false NOT NULL,
    credential_version bigint DEFAULT 1 NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT e2e_test_credentials_authula_user_id_check CHECK ((btrim(authula_user_id) <> ''::text)),
    CONSTRAINT e2e_test_credentials_credential_version_check CHECK ((credential_version > 0)),
    CONSTRAINT e2e_test_credentials_password_hash_check CHECK ((btrim(password_hash) <> ''::text))
);

CREATE TABLE public.e2e_test_objects (
    run_id uuid NOT NULL,
    e2e_actor_id integer NOT NULL,
    bucket text NOT NULL,
    object_key text NOT NULL,
    resource_kind text NOT NULL,
    state text DEFAULT 'reserved'::text NOT NULL,
    reserved_at timestamp with time zone DEFAULT now() NOT NULL,
    uploaded_at timestamp with time zone,
    deleted_at timestamp with time zone,
    last_error text,
    CONSTRAINT e2e_test_objects_bucket_check CHECK ((btrim(bucket) <> ''::text)),
    CONSTRAINT e2e_test_objects_object_key_check CHECK ((btrim(object_key) <> ''::text)),
    CONSTRAINT e2e_test_objects_resource_kind_check CHECK ((resource_kind = ANY (ARRAY['company_report'::text, 'unload'::text]))),
    CONSTRAINT e2e_test_objects_state_check CHECK ((state = ANY (ARRAY['reserved'::text, 'uploaded'::text, 'delete_pending'::text, 'deleted'::text])))
);

CREATE TABLE public.e2e_test_run_leases (
    lease_id uuid NOT NULL,
    run_id uuid NOT NULL,
    app_user_id integer NOT NULL,
    backend_pid integer NOT NULL,
    operation_kind text NOT NULL,
    acquired_at timestamp with time zone DEFAULT now() NOT NULL,
    heartbeat_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT e2e_test_run_leases_backend_pid_check CHECK ((backend_pid > 0)),
    CONSTRAINT e2e_test_run_leases_operation_kind_check CHECK ((btrim(operation_kind) <> ''::text))
);

CREATE TABLE public.e2e_test_runs (
    run_id uuid NOT NULL,
    app_user_id integer NOT NULL,
    state text DEFAULT 'active'::text NOT NULL,
    started_at timestamp with time zone DEFAULT now() NOT NULL,
    heartbeat_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    closing_at timestamp with time zone,
    recovery_required_at timestamp with time zone,
    finished_at timestamp with time zone,
    cleanup_attempts integer DEFAULT 0 NOT NULL,
    cleanup_error text,
    CONSTRAINT e2e_test_runs_check CHECK ((expires_at > started_at)),
    CONSTRAINT e2e_test_runs_check1 CHECK ((heartbeat_at >= started_at)),
    CONSTRAINT e2e_test_runs_check2 CHECK (((finished_at IS NULL) OR (finished_at >= started_at))),
    CONSTRAINT e2e_test_runs_cleanup_attempts_check CHECK ((cleanup_attempts >= 0)),
    CONSTRAINT e2e_test_runs_state_check CHECK ((state = ANY (ARRAY['active'::text, 'closing'::text, 'recovery_required'::text, 'finished'::text])))
);

CREATE TABLE public.e2e_test_sessions (
    authula_session_id text NOT NULL,
    app_user_id integer NOT NULL,
    run_id uuid NOT NULL,
    credential_version bigint NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT e2e_test_sessions_authula_session_id_check CHECK ((btrim(authula_session_id) <> ''::text)),
    CONSTRAINT e2e_test_sessions_credential_version_check CHECK ((credential_version > 0))
);

CREATE TABLE public.e2e_test_suite_owner (
    singleton boolean DEFAULT true NOT NULL,
    owner_run_id uuid NOT NULL,
    app_user_id integer NOT NULL,
    acquired_at timestamp with time zone DEFAULT now() NOT NULL,
    heartbeat_at timestamp with time zone DEFAULT now() NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    CONSTRAINT e2e_test_suite_owner_check CHECK ((expires_at > heartbeat_at)),
    CONSTRAINT e2e_test_suite_owner_singleton_check CHECK (singleton)
);

CREATE TABLE public.enstru_price_data (
    id bigint NOT NULL,
    ref_enstru_code text NOT NULL,
    ref_units_code text NOT NULL,
    year integer NOT NULL,
    data jsonb NOT NULL,
    median_price numeric,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.enstru_price_data_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.enstru_price_data_id_seq OWNED BY public.enstru_price_data.id;

CREATE TABLE public.indicator_access_flags (
    indicator text NOT NULL,
    enabled boolean DEFAULT true NOT NULL,
    allowed_role_ids integer[] DEFAULT '{}'::integer[] NOT NULL,
    description text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.indicator_events (
    id bigint NOT NULL,
    indicator integer NOT NULL,
    indicator_id bigint NOT NULL,
    status integer NOT NULL,
    login text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    reason text,
    e2e_actor_id integer,
    e2e_run_id uuid,
    joint_bidder_arity smallint,
    CONSTRAINT indicator_events_joint_bidder_arity_check CHECK ((((indicator = 7) AND (joint_bidder_arity = ANY (ARRAY[2, 3]))) OR ((indicator <> 7) AND (joint_bidder_arity IS NULL))))
);

CREATE SEQUENCE public.indicator_events_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.indicator_events_id_seq OWNED BY public.indicator_events.id;

CREATE TABLE public.indicator_feedback (
    id bigint NOT NULL,
    contract_id bigint NOT NULL,
    indicator_id text NOT NULL,
    contract_verdict text NOT NULL,
    indicator_verdict text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint NOT NULL,
    e2e_actor_id integer,
    e2e_run_id uuid
);

ALTER TABLE public.indicator_feedback ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.indicator_feedback_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.indicator_response_cache (
    cache_key text NOT NULL,
    indicator text NOT NULL,
    endpoint text NOT NULL,
    request_hash text NOT NULL,
    request jsonb NOT NULL,
    response jsonb NOT NULL,
    expires_at timestamp with time zone NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.indicator_weight_history (
    id bigint NOT NULL,
    indicator_id text NOT NULL,
    base_weight double precision NOT NULL,
    previous_learned_weight double precision NOT NULL,
    learned_weight double precision NOT NULL,
    feedback_count integer DEFAULT 0 NOT NULL,
    "precision" double precision DEFAULT 0 NOT NULL,
    phase text NOT NULL,
    reason text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE public.indicator_weight_history ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.indicator_weight_history_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.indicator_weights (
    indicator_id text NOT NULL,
    base_weight double precision NOT NULL,
    learned_weight double precision NOT NULL,
    previous_learned_weight double precision NOT NULL,
    feedback_count integer DEFAULT 0 NOT NULL,
    "precision" double precision DEFAULT 0 NOT NULL,
    phase text DEFAULT 'PRECISION'::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE TABLE public.job_failures (
    id bigint NOT NULL,
    job_name text NOT NULL,
    job_id text NOT NULL,
    error_message text NOT NULL,
    failure_count integer DEFAULT 1 NOT NULL,
    first_failure_at timestamp with time zone NOT NULL,
    last_failure_at timestamp with time zone NOT NULL,
    dead_lettered boolean DEFAULT false NOT NULL,
    dead_lettered_at timestamp with time zone,
    reset_at timestamp with time zone,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

ALTER TABLE public.job_failures ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.job_failures_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.suspicious_contract_scores (
    contract_id bigint NOT NULL,
    score integer DEFAULT 0 NOT NULL,
    risk_level text DEFAULT 'low'::text NOT NULL,
    factor_breakdown jsonb DEFAULT '[]'::jsonb NOT NULL,
    top_reasons jsonb DEFAULT '[]'::jsonb NOT NULL,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE MATERIALIZED VIEW public.mv_company_risk AS
 WITH risk_source AS (
         SELECT c.customer_bin AS company_bin,
            scs.contract_id,
            scs.score
           FROM (public.suspicious_contract_scores scs
             JOIN public.contracts c ON ((c.id = scs.contract_id)))
          WHERE (c.customer_bin <> ''::text)
        UNION
         SELECT c.supplier_bin AS company_bin,
            scs.contract_id,
            scs.score
           FROM (public.suspicious_contract_scores scs
             JOIN public.contracts c ON ((c.id = scs.contract_id)))
          WHERE (c.supplier_bin <> ''::text)
        )
 SELECT company_bin,
    (LEAST((100)::numeric, GREATEST((0)::numeric, round(((avg(score) * 0.6) + ((max(score))::numeric * 0.4))))))::integer AS risk_score,
    (count(*))::integer AS suspicious_contracts_count,
    (count(*) FILTER (WHERE (score >= 66)))::integer AS high_risk_contracts_count,
    (count(*) FILTER (WHERE ((score >= 31) AND (score < 66))))::integer AS medium_risk_contracts_count,
    (count(*) FILTER (WHERE (score < 31)))::integer AS low_risk_contracts_count
   FROM risk_source
  GROUP BY company_bin
  WITH NO DATA;

CREATE TABLE public.suspicious_contract_score_history (
    id bigint NOT NULL,
    contract_id bigint NOT NULL,
    score integer NOT NULL,
    risk_level text NOT NULL,
    calculated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE MATERIALIZED VIEW public.mv_company_risk_trend AS
 WITH risk_source AS (
         SELECT c.customer_bin AS company_bin,
            sch.contract_id,
            sch.score,
            date_trunc('month'::text, sch.calculated_at) AS period
           FROM (public.suspicious_contract_score_history sch
             JOIN public.contracts c ON ((c.id = sch.contract_id)))
          WHERE ((c.customer_bin <> ''::text) AND (sch.calculated_at >= (date_trunc('month'::text, now()) - '5 mons'::interval)))
        UNION
         SELECT c.supplier_bin AS company_bin,
            sch.contract_id,
            sch.score,
            date_trunc('month'::text, sch.calculated_at) AS period
           FROM (public.suspicious_contract_score_history sch
             JOIN public.contracts c ON ((c.id = sch.contract_id)))
          WHERE ((c.supplier_bin <> ''::text) AND (sch.calculated_at >= (date_trunc('month'::text, now()) - '5 mons'::interval)))
        )
 SELECT company_bin,
    to_char(period, 'YYYY-MM'::text) AS period,
    (LEAST((100)::numeric, GREATEST((0)::numeric, round(((avg(score) * 0.6) + ((max(score))::numeric * 0.4))))))::integer AS risk_score,
    (count(DISTINCT contract_id))::integer AS contracts_count
   FROM risk_source
  GROUP BY company_bin, period
  WITH NO DATA;

CREATE TABLE public.ref_enstru_registry (
    id bigint NOT NULL,
    ref_enstru_code text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL
);

CREATE SEQUENCE public.ref_enstru_registry_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.ref_enstru_registry_id_seq OWNED BY public.ref_enstru_registry.id;

CREATE TABLE public.ref_trade_methods (
    id bigint NOT NULL,
    name text NOT NULL,
    name_kk text
);

ALTER TABLE public.ref_trade_methods ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.ref_trade_methods_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.regions (
    region_id integer NOT NULL,
    "values" text[] NOT NULL
);

CREATE TABLE public.service_config (
    key text NOT NULL,
    value text NOT NULL,
    value_type text DEFAULT 'string'::text NOT NULL,
    description text DEFAULT ''::text,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

ALTER TABLE public.suspicious_contract_score_history ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.suspicious_contract_score_history_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.suspicious_contract_verdict_history (
    id bigint NOT NULL,
    contract_id bigint NOT NULL,
    contract_verdict text NOT NULL,
    comment text DEFAULT ''::text NOT NULL,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    created_by bigint NOT NULL,
    e2e_actor_id integer,
    e2e_run_id uuid
);

ALTER TABLE public.suspicious_contract_verdict_history ALTER COLUMN id ADD GENERATED BY DEFAULT AS IDENTITY (
    SEQUENCE NAME public.suspicious_contract_verdict_history_id_seq
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1
);

CREATE TABLE public.suspicious_contract_verdicts (
    contract_id bigint NOT NULL,
    contract_verdict text DEFAULT 'PENDING'::text NOT NULL,
    comment text DEFAULT ''::text NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_by bigint NOT NULL,
    e2e_actor_id integer,
    e2e_run_id uuid
);

CREATE TABLE public.suspicious_recalculation_state (
    singleton boolean DEFAULT true NOT NULL,
    requested_generation bigint DEFAULT 0 NOT NULL,
    processed_generation bigint DEFAULT 0 NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    CONSTRAINT suspicious_recalculation_state_check CHECK (((processed_generation >= 0) AND (processed_generation <= requested_generation))),
    CONSTRAINT suspicious_recalculation_state_requested_generation_check CHECK ((requested_generation >= 0)),
    CONSTRAINT suspicious_recalculation_state_singleton_check CHECK (singleton)
);

CREATE TABLE public.tender_participant_sync_queue (
    trd_buy_id bigint NOT NULL,
    status text DEFAULT 'pending'::text NOT NULL,
    attempts integer DEFAULT 0 NOT NULL,
    lease_owner text,
    leased_until timestamp with time zone,
    last_error text,
    created_at timestamp with time zone DEFAULT now() NOT NULL,
    updated_at timestamp with time zone DEFAULT now() NOT NULL,
    completed_at timestamp with time zone,
    CONSTRAINT tender_participant_sync_queue_status_check CHECK ((status = ANY (ARRAY['pending'::text, 'running'::text, 'completed'::text, 'error'::text])))
)
WITH (autovacuum_vacuum_scale_factor='0.01', autovacuum_analyze_scale_factor='0.005');

CREATE TABLE public.tender_participants (
    id bigint NOT NULL,
    trd_buy_id bigint NOT NULL,
    supplier_id bigint NOT NULL,
    supplier_bin text NOT NULL,
    supplier_name text DEFAULT ''::text NOT NULL,
    supplier_full_name text DEFAULT ''::text,
    date_apply timestamp without time zone,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP
);

CREATE TABLE public.unload_requests (
    id integer NOT NULL,
    request jsonb NOT NULL,
    status integer NOT NULL,
    indicator integer NOT NULL,
    url text NOT NULL,
    author text NOT NULL,
    created_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    updated_at timestamp without time zone DEFAULT CURRENT_TIMESTAMP,
    locked_at timestamp with time zone,
    locked_by text,
    attempts integer DEFAULT 0 NOT NULL,
    last_error text,
    lease_token text,
    retry_not_before timestamp with time zone,
    e2e_actor_id integer,
    e2e_run_id uuid,
    created_notification_sent_at timestamp with time zone DEFAULT now(),
    created_notification_attempts integer DEFAULT 0 NOT NULL,
    created_notification_retry_not_before timestamp with time zone,
    created_notification_lease_token text,
    created_notification_lease_expires_at timestamp with time zone,
    created_notification_locked_by text,
    created_notification_last_error text,
    owner_user_id integer,
    staging_bucket text,
    staging_key text,
    staging_worker_id text,
    staging_lease_token text,
    staging_created_at timestamp with time zone,
    staging_cleanup_attempts integer DEFAULT 0 NOT NULL,
    staging_cleanup_retry_not_before timestamp with time zone,
    staging_cleanup_locked_by text,
    staging_cleanup_lease_token text,
    staging_cleanup_lease_expires_at timestamp with time zone,
    staging_cleanup_last_error text,
    publication_bucket text,
    publication_key text,
    publication_token text,
    publication_worker_id text,
    publication_lease_token text,
    publication_created_at timestamp with time zone,
    publication_cleanup_attempts integer DEFAULT 0 NOT NULL,
    publication_cleanup_retry_not_before timestamp with time zone,
    publication_cleanup_locked_by text,
    publication_cleanup_lease_token text,
    publication_cleanup_lease_expires_at timestamp with time zone,
    publication_cleanup_last_error text,
    CONSTRAINT unload_requests_publication_state_chk CHECK ((((publication_bucket IS NULL) AND (publication_key IS NULL) AND (publication_token IS NULL) AND (publication_worker_id IS NULL) AND (publication_lease_token IS NULL) AND (publication_created_at IS NULL)) OR ((publication_bucket IS NOT NULL) AND (publication_key IS NOT NULL) AND (publication_token IS NOT NULL) AND (publication_worker_id IS NOT NULL) AND (publication_lease_token IS NOT NULL) AND (publication_created_at IS NOT NULL)))),
    CONSTRAINT unload_requests_staging_state_chk CHECK ((((staging_bucket IS NULL) AND (staging_key IS NULL) AND (staging_worker_id IS NULL) AND (staging_lease_token IS NULL) AND (staging_created_at IS NULL)) OR ((staging_bucket IS NOT NULL) AND (staging_key IS NOT NULL) AND (staging_worker_id IS NOT NULL) AND (staging_lease_token IS NOT NULL) AND (staging_created_at IS NOT NULL))))
);

CREATE SEQUENCE public.unload_requests_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.unload_requests_id_seq OWNED BY public.unload_requests.id;

CREATE TABLE public.user_roles (
    id integer NOT NULL,
    name text NOT NULL
);

CREATE TABLE public.users (
    id integer NOT NULL,
    username text NOT NULL,
    created_at timestamp without time zone DEFAULT now(),
    updated_at timestamp without time zone DEFAULT now(),
    region_id integer[] DEFAULT ARRAY[0] NOT NULL,
    name text DEFAULT ''::text,
    role_ids integer[] DEFAULT '{0}'::integer[] NOT NULL,
    telegram_id bigint,
    provider text DEFAULT 'google'::text NOT NULL,
    google_sub text,
    google_email text
);

CREATE SEQUENCE public.users_id_seq
    AS integer
    START WITH 1
    INCREMENT BY 1
    NO MINVALUE
    NO MAXVALUE
    CACHE 1;

ALTER SEQUENCE public.users_id_seq OWNED BY public.users.id;

ALTER TABLE ONLY partnerships.joint_bidders_2_years ALTER COLUMN id SET DEFAULT nextval('partnerships.joint_bidders_2_years_id_seq'::regclass);

ALTER TABLE ONLY partnerships.joint_bidders_3_years ALTER COLUMN id SET DEFAULT nextval('partnerships.joint_bidders_3_years_id_seq'::regclass);

ALTER TABLE ONLY partnerships.joint_bidders_4_years ALTER COLUMN id SET DEFAULT nextval('partnerships.joint_bidders_4_years_id_seq'::regclass);

ALTER TABLE ONLY partnerships.partnership_intensity_years ALTER COLUMN id SET DEFAULT nextval('partnerships.partnership_intensity_years_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_high_risk_cobidders ALTER COLUMN id SET DEFAULT nextval('public.analytics_high_risk_cobidders_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_indicators_by_region ALTER COLUMN id SET DEFAULT nextval('public.analytics_indicators_by_region_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_indicators_by_year ALTER COLUMN id SET DEFAULT nextval('public.analytics_indicators_by_year_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_market_stats ALTER COLUMN id SET DEFAULT nextval('public.analytics_market_stats_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_participant_distribution ALTER COLUMN id SET DEFAULT nextval('public.analytics_participant_distribution_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_partnership_by_trade_method ALTER COLUMN id SET DEFAULT nextval('public.analytics_partnership_by_trade_method_id_seq'::regclass);

ALTER TABLE ONLY public.analytics_tender_competition ALTER COLUMN id SET DEFAULT nextval('public.analytics_tender_competition_id_seq'::regclass);

ALTER TABLE ONLY public.archival_contract_sync_tasks ALTER COLUMN id SET DEFAULT nextval('public.archival_contract_sync_tasks_id_seq'::regclass);

ALTER TABLE ONLY public.company_reports ALTER COLUMN id SET DEFAULT nextval('public.company_reports_id_seq'::regclass);

ALTER TABLE ONLY public.contract_sync_chunks ALTER COLUMN id SET DEFAULT nextval('public.contract_sync_chunks_id_seq'::regclass);

ALTER TABLE ONLY public.contract_sync_runs ALTER COLUMN id SET DEFAULT nextval('public.contract_sync_runs_id_seq'::regclass);

ALTER TABLE ONLY public.cron_info ALTER COLUMN id SET DEFAULT nextval('public.cron_info_id_seq'::regclass);

ALTER TABLE ONLY public.enstru_price_data ALTER COLUMN id SET DEFAULT nextval('public.enstru_price_data_id_seq'::regclass);

ALTER TABLE ONLY public.indicator_events ALTER COLUMN id SET DEFAULT nextval('public.indicator_events_id_seq'::regclass);

ALTER TABLE ONLY public.ref_enstru_registry ALTER COLUMN id SET DEFAULT nextval('public.ref_enstru_registry_id_seq'::regclass);

ALTER TABLE ONLY public.unload_requests ALTER COLUMN id SET DEFAULT nextval('public.unload_requests_id_seq'::regclass);

ALTER TABLE ONLY public.users ALTER COLUMN id SET DEFAULT nextval('public.users_id_seq'::regclass);

ALTER TABLE ONLY indicators.accelerated_payments
    ADD CONSTRAINT accelerated_payments_contract_number_sys_key UNIQUE (contract_number_sys);

ALTER TABLE ONLY indicators.accelerated_payments
    ADD CONSTRAINT accelerated_payments_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.anomalous_prices
    ADD CONSTRAINT anomalous_prices_contract_id_contract_plan_id_key UNIQUE (contract_id, contract_plan_id);

ALTER TABLE ONLY indicators.anomalous_prices
    ADD CONSTRAINT anomalous_prices_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.contract_fragmentation
    ADD CONSTRAINT contract_fragmentation_customer_bin_supplier_bin_ref_enstru_key UNIQUE (customer_bin, supplier_bin, ref_enstru_code, region_id, year, month_start, month_end, fakt_trade_name);

ALTER TABLE ONLY indicators.contract_fragmentation
    ADD CONSTRAINT contract_fragmentation_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.contract_sum_increase_contracts
    ADD CONSTRAINT contract_sum_increase_contracts_pkey PRIMARY KEY (root_id, contract_id);

ALTER TABLE ONLY indicators.contract_sum_increase
    ADD CONSTRAINT contract_sum_increase_last_id_first_id_key UNIQUE (last_id, first_id);

ALTER TABLE ONLY indicators.contract_sum_increase
    ADD CONSTRAINT contract_sum_increase_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.duplicate_plan_costs
    ADD CONSTRAINT duplicate_plan_costs_evidence_key_key UNIQUE (evidence_key);

ALTER TABLE ONLY indicators.duplicate_plan_costs
    ADD CONSTRAINT duplicate_plan_costs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.minimal_dumping
    ADD CONSTRAINT minimal_dumping_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.seasonal_year_end_spike
    ADD CONSTRAINT seasonal_year_end_spike_evidence_key_key UNIQUE (evidence_key);

ALTER TABLE ONLY indicators.seasonal_year_end_spike
    ADD CONSTRAINT seasonal_year_end_spike_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.super_dumping
    ADD CONSTRAINT super_dumping_pkey PRIMARY KEY (id);

ALTER TABLE ONLY indicators.unit_quantity_anomalies
    ADD CONSTRAINT unit_quantity_anomalies_evidence_key_key UNIQUE (evidence_key);

ALTER TABLE ONLY indicators.unit_quantity_anomalies
    ADD CONSTRAINT unit_quantity_anomalies_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_2_identity
    ADD CONSTRAINT joint_bidders_2_identity_participant_bin_1_participant_bin__key UNIQUE (participant_bin_1, participant_bin_2, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_2_identity
    ADD CONSTRAINT joint_bidders_2_identity_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_2_shadow
    ADD CONSTRAINT joint_bidders_2_shadow_pkey PRIMARY KEY (run_id, participant_bin_1, participant_bin_2, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_2_workflow
    ADD CONSTRAINT joint_bidders_2_workflow_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_2_years
    ADD CONSTRAINT joint_bidders_2_years_pkey PRIMARY KEY (generation, id);

ALTER TABLE ONLY partnerships.joint_bidders_3_identity
    ADD CONSTRAINT joint_bidders_3_identity_participant_bin_1_participant_bin__key UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_3_identity
    ADD CONSTRAINT joint_bidders_3_identity_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_3_shadow
    ADD CONSTRAINT joint_bidders_3_shadow_pkey PRIMARY KEY (run_id, participant_bin_1, participant_bin_2, participant_bin_3, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_3_workflow
    ADD CONSTRAINT joint_bidders_3_workflow_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_3_years
    ADD CONSTRAINT joint_bidders_3_years_pkey PRIMARY KEY (generation, id);

ALTER TABLE ONLY partnerships.joint_bidders_4_years
    ADD CONSTRAINT joint_bidders_4_years_participant_bin_1_participant_bin_2_p_key UNIQUE (participant_bin_1, participant_bin_2, participant_bin_3, participant_bin_4, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_4_years
    ADD CONSTRAINT joint_bidders_4_years_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_event_arity_backfill_report
    ADD CONSTRAINT joint_bidders_event_arity_backfill_report_pkey PRIMARY KEY (event_id);

ALTER TABLE ONLY partnerships.joint_bidders_pair_aggregates
    ADD CONSTRAINT joint_bidders_pair_aggregates_pkey PRIMARY KEY (run_id, year, month, scope, participant_bin_1, participant_bin_2);

ALTER TABLE ONLY partnerships.joint_bidders_pair_edges_20260722230000
    ADD CONSTRAINT joint_bidders_pair_edges_pkey PRIMARY KEY (run_id, year, month, scope, trd_buy_id, region_id, participant_bin_1, participant_bin_2);

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize_batches
    ADD CONSTRAINT joint_bidders_pair_finalize_b_run_id_year_month_scope_last__key UNIQUE (run_id, year, month, scope, last_bin_1, last_bin_2);

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize_batches
    ADD CONSTRAINT joint_bidders_pair_finalize_batches_pkey PRIMARY KEY (run_id, year, month, packet_number);

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize
    ADD CONSTRAINT joint_bidders_pair_finalize_pkey PRIMARY KEY (run_id, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize_progress
    ADD CONSTRAINT joint_bidders_pair_finalize_progress_pkey PRIMARY KEY (run_id, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_pair_packets_20260723010000
    ADD CONSTRAINT joint_bidders_pair_packets_20260723010000_pkey PRIMARY KEY (run_id, year, month, trd_buy_id);

ALTER TABLE ONLY partnerships.joint_bidders_pair_packets_20260722230000
    ADD CONSTRAINT joint_bidders_pair_packets_pkey PRIMARY KEY (run_id, year, month, scope, trd_buy_id, region_id, candidate_start);

ALTER TABLE ONLY partnerships.joint_bidders_pair_packets_20260722230000
    ADD CONSTRAINT joint_bidders_pair_packets_run_id_year_month_scope_trd_buy__key UNIQUE (run_id, year, month, scope, trd_buy_id, region_id, candidate_end);

ALTER TABLE ONLY partnerships.joint_bidders_publication_progress
    ADD CONSTRAINT joint_bidders_publication_progress_pkey PRIMARY KEY (run_id, combination_size, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_recalculation_batches
    ADD CONSTRAINT joint_bidders_recalculation_batches_pkey PRIMARY KEY (run_id, combination_size, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_recalculation_request
    ADD CONSTRAINT joint_bidders_recalculation_request_pkey PRIMARY KEY (singleton);

ALTER TABLE ONLY partnerships.joint_bidders_recalculation_runs
    ADD CONSTRAINT joint_bidders_recalculation_runs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY partnerships.joint_bidders_snapshot_batches
    ADD CONSTRAINT joint_bidders_snapshot_batches_pkey PRIMARY KEY (run_id, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_snapshot_packets
    ADD CONSTRAINT joint_bidders_snapshot_packet_run_id_year_month_last_tender_key UNIQUE (run_id, year, month, last_tender_id);

ALTER TABLE ONLY partnerships.joint_bidders_snapshot_packets
    ADD CONSTRAINT joint_bidders_snapshot_packets_pkey PRIMARY KEY (run_id, year, month, packet_number);

ALTER TABLE ONLY partnerships.joint_bidders_supplier_totals
    ADD CONSTRAINT joint_bidders_supplier_totals_pkey PRIMARY KEY (run_id, year, month, scope, supplier_bin);

ALTER TABLE ONLY partnerships.joint_bidders_tender_membership_snapshot
    ADD CONSTRAINT joint_bidders_tender_membership_snapshot_pkey PRIMARY KEY (run_id, year, month, trd_buy_id, supplier_bin, region_id);

ALTER TABLE ONLY partnerships.joint_bidders_triple_accumulator_20260722100000
    ADD CONSTRAINT joint_bidders_triple_accumulator_pkey PRIMARY KEY (run_id, year, month, participant_bin_1, participant_bin_2, participant_bin_3, region_id);

ALTER TABLE ONLY partnerships.joint_bidders_triple_anchor_edges
    ADD CONSTRAINT joint_bidders_triple_anchor_edges_pkey PRIMARY KEY (run_id, year, month, anchor_bin, neighbor_bin);

ALTER TABLE ONLY partnerships.joint_bidders_triple_batch_progress
    ADD CONSTRAINT joint_bidders_triple_batch_progress_pkey PRIMARY KEY (run_id, year, month);

ALTER TABLE ONLY partnerships.joint_bidders_triple_finalize_batches
    ADD CONSTRAINT joint_bidders_triple_finalize_batches_pkey PRIMARY KEY (run_id, year, month, batch_number);

ALTER TABLE ONLY partnerships.joint_bidders_triple_finalize_batches
    ADD CONSTRAINT joint_bidders_triple_finalize_run_id_year_month_last_bin_1__key UNIQUE (run_id, year, month, last_bin_1, last_bin_2, last_bin_3);

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260723010000
    ADD CONSTRAINT joint_bidders_triple_packets_20260723010000_pkey PRIMARY KEY (run_id, year, month, packet_number);

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722100000
    ADD CONSTRAINT joint_bidders_triple_packets_pkey PRIMARY KEY (run_id, year, month, trd_buy_id, candidate_start);

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722230000
    ADD CONSTRAINT joint_bidders_triple_packets_pkey1 PRIMARY KEY (run_id, year, month, anchor_bin, candidate_start);

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722230000
    ADD CONSTRAINT joint_bidders_triple_packets_run_id_year_month_anchor_bin_c_key UNIQUE (run_id, year, month, anchor_bin, candidate_end);

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722100000
    ADD CONSTRAINT joint_bidders_triple_packets_run_id_year_month_trd_buy_id_c_key UNIQUE (run_id, year, month, trd_buy_id, candidate_end);

ALTER TABLE ONLY partnerships.joint_bidders_triple_partial
    ADD CONSTRAINT joint_bidders_triple_partial_pkey PRIMARY KEY (run_id, year, month);

ALTER TABLE ONLY partnerships.partnership_intensity_years
    ADD CONSTRAINT partnership_intensity_years_customer_bin_supplier_bin_year_key UNIQUE (customer_bin, supplier_bin, year);

ALTER TABLE ONLY partnerships.partnership_intensity_years
    ADD CONSTRAINT partnership_intensity_years_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.acts
    ADD CONSTRAINT acts_pkey PRIMARY KEY (contract_id, type_act);

ALTER TABLE ONLY public.analytics_company_indicator_counts
    ADD CONSTRAINT analytics_company_indicator_counts_pkey PRIMARY KEY (bin);

ALTER TABLE ONLY public.analytics_company_indicator_yearly_counts
    ADD CONSTRAINT analytics_company_indicator_yearly_counts_pkey PRIMARY KEY (bin, year);

ALTER TABLE ONLY public.analytics_high_risk_cobidders
    ADD CONSTRAINT analytics_high_risk_cobidders_participant_count_threshold_f_key UNIQUE (participant_count, threshold, fin_year);

ALTER TABLE ONLY public.analytics_high_risk_cobidders
    ADD CONSTRAINT analytics_high_risk_cobidders_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_indicators_by_region
    ADD CONSTRAINT analytics_indicators_by_region_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_indicators_by_region
    ADD CONSTRAINT analytics_indicators_by_region_region_id_indicator_fin_year_key UNIQUE (region_id, indicator, fin_year);

ALTER TABLE ONLY public.analytics_indicators_by_year
    ADD CONSTRAINT analytics_indicators_by_year_indicator_fin_year_key UNIQUE (indicator, fin_year);

ALTER TABLE ONLY public.analytics_indicators_by_year
    ADD CONSTRAINT analytics_indicators_by_year_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_market_stats
    ADD CONSTRAINT analytics_market_stats_fin_year_key UNIQUE (fin_year);

ALTER TABLE ONLY public.analytics_market_stats
    ADD CONSTRAINT analytics_market_stats_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_participant_distribution
    ADD CONSTRAINT analytics_participant_distrib_exclude_direct_procurement_pa_key UNIQUE (exclude_direct_procurement, participant_count);

ALTER TABLE ONLY public.analytics_participant_distribution
    ADD CONSTRAINT analytics_participant_distribution_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_partnership_by_trade_method
    ADD CONSTRAINT analytics_partnership_by_trade_method_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.analytics_partnership_by_trade_method
    ADD CONSTRAINT analytics_partnership_by_trade_method_trade_method_fin_year_key UNIQUE (trade_method, fin_year);

ALTER TABLE ONLY public.analytics_regional_trends
    ADD CONSTRAINT analytics_regional_trends_pkey PRIMARY KEY (region_id, fin_year);

ALTER TABLE ONLY public.analytics_tender_competition
    ADD CONSTRAINT analytics_tender_competition_exclude_direct_procurement_fin_key UNIQUE (exclude_direct_procurement, fin_year);

ALTER TABLE ONLY public.analytics_tender_competition
    ADD CONSTRAINT analytics_tender_competition_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.app_kv_store
    ADD CONSTRAINT app_kv_store_pkey PRIMARY KEY (kv_key);

ALTER TABLE ONLY public.archival_contract_sync_tasks
    ADD CONSTRAINT archival_contract_sync_tasks_fin_year_key UNIQUE (fin_year);

ALTER TABLE ONLY public.archival_contract_sync_tasks
    ADD CONSTRAINT archival_contract_sync_tasks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.cache
    ADD CONSTRAINT cache_pkey PRIMARY KEY (key);

ALTER TABLE ONLY public.company
    ADD CONSTRAINT company_pkey PRIMARY KEY (pid);

ALTER TABLE ONLY public.company_reports
    ADD CONSTRAINT company_reports_bin_report_date_regions_scope_indicators_sc_key UNIQUE (bin, report_date, regions_scope, indicators_scope);

ALTER TABLE ONLY public.company_reports
    ADD CONSTRAINT company_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_payments
    ADD CONSTRAINT contract_payments_pkey PRIMARY KEY (contract_id, pay_date);

ALTER TABLE ONLY public.contract_plans
    ADD CONSTRAINT contract_plans_pkey PRIMARY KEY (id, contract_id);

ALTER TABLE ONLY public.contract_sync_chunks
    ADD CONSTRAINT contract_sync_chunks_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contract_sync_chunks
    ADD CONSTRAINT contract_sync_chunks_run_id_sync_from_sync_to_key UNIQUE (run_id, sync_from, sync_to);

ALTER TABLE ONLY public.contract_sync_runs
    ADD CONSTRAINT contract_sync_runs_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.contracts
    ADD CONSTRAINT contracts_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.cron_info
    ADD CONSTRAINT cron_info_entity_type_key UNIQUE (entity_type);

ALTER TABLE ONLY public.cron_info
    ADD CONSTRAINT cron_info_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.e2e_company_reports
    ADD CONSTRAINT e2e_company_reports_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.e2e_company_reports
    ADD CONSTRAINT e2e_company_reports_run_id_bin_report_date_regions_scope_in_key UNIQUE (run_id, bin, report_date, regions_scope, indicators_scope);

ALTER TABLE ONLY public.e2e_indicator_rollback_journal
    ADD CONSTRAINT e2e_indicator_rollback_journal_pkey PRIMARY KEY (run_id, relation_name, entity_id);

ALTER TABLE ONLY public.e2e_login_rate_limits
    ADD CONSTRAINT e2e_login_rate_limits_pkey PRIMARY KEY (scope, subject_hash);

ALTER TABLE ONLY public.e2e_suspicious_rollback_journal
    ADD CONSTRAINT e2e_suspicious_rollback_journal_pkey PRIMARY KEY (run_id, contract_id);

ALTER TABLE ONLY public.e2e_test_credentials
    ADD CONSTRAINT e2e_test_credentials_authula_user_id_key UNIQUE (authula_user_id);

ALTER TABLE ONLY public.e2e_test_credentials
    ADD CONSTRAINT e2e_test_credentials_pkey PRIMARY KEY (app_user_id);

ALTER TABLE ONLY public.e2e_test_objects
    ADD CONSTRAINT e2e_test_objects_pkey PRIMARY KEY (run_id, bucket, object_key);

ALTER TABLE ONLY public.e2e_test_run_leases
    ADD CONSTRAINT e2e_test_run_leases_pkey PRIMARY KEY (lease_id);

ALTER TABLE ONLY public.e2e_test_runs
    ADD CONSTRAINT e2e_test_runs_pkey PRIMARY KEY (run_id);

ALTER TABLE ONLY public.e2e_test_runs
    ADD CONSTRAINT e2e_test_runs_run_id_app_user_id_key UNIQUE (run_id, app_user_id);

ALTER TABLE ONLY public.e2e_test_sessions
    ADD CONSTRAINT e2e_test_sessions_app_user_id_key UNIQUE (app_user_id);

ALTER TABLE ONLY public.e2e_test_sessions
    ADD CONSTRAINT e2e_test_sessions_pkey PRIMARY KEY (authula_session_id);

ALTER TABLE ONLY public.e2e_test_suite_owner
    ADD CONSTRAINT e2e_test_suite_owner_owner_run_id_key UNIQUE (owner_run_id);

ALTER TABLE ONLY public.e2e_test_suite_owner
    ADD CONSTRAINT e2e_test_suite_owner_pkey PRIMARY KEY (singleton);

ALTER TABLE ONLY public.enstru_price_data
    ADD CONSTRAINT enstru_price_data_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.enstru_price_data
    ADD CONSTRAINT enstru_price_data_ref_enstru_code_ref_units_code_year_key UNIQUE (ref_enstru_code, ref_units_code, year);

ALTER TABLE ONLY public.indicator_access_flags
    ADD CONSTRAINT indicator_access_flags_pkey PRIMARY KEY (indicator);

ALTER TABLE public.indicator_events
    ADD CONSTRAINT indicator_events_e2e_provenance_chk CHECK (((e2e_run_id IS NULL) = (e2e_actor_id IS NULL))) NOT VALID;

ALTER TABLE ONLY public.indicator_events
    ADD CONSTRAINT indicator_events_pkey PRIMARY KEY (id);

ALTER TABLE public.indicator_feedback
    ADD CONSTRAINT indicator_feedback_e2e_provenance_chk CHECK (((e2e_run_id IS NULL) = (e2e_actor_id IS NULL))) NOT VALID;

ALTER TABLE ONLY public.indicator_feedback
    ADD CONSTRAINT indicator_feedback_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.indicator_response_cache
    ADD CONSTRAINT indicator_response_cache_pkey PRIMARY KEY (cache_key);

ALTER TABLE ONLY public.indicator_weight_history
    ADD CONSTRAINT indicator_weight_history_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.indicator_weights
    ADD CONSTRAINT indicator_weights_pkey PRIMARY KEY (indicator_id);

ALTER TABLE ONLY public.job_failures
    ADD CONSTRAINT job_failures_job_name_key UNIQUE (job_name);

ALTER TABLE ONLY public.job_failures
    ADD CONSTRAINT job_failures_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ref_enstru_registry
    ADD CONSTRAINT ref_enstru_registry_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.ref_enstru_registry
    ADD CONSTRAINT ref_enstru_registry_ref_enstru_code_key UNIQUE (ref_enstru_code);

ALTER TABLE ONLY public.ref_trade_methods
    ADD CONSTRAINT ref_trade_methods_name_key UNIQUE (name);

ALTER TABLE ONLY public.ref_trade_methods
    ADD CONSTRAINT ref_trade_methods_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.regions
    ADD CONSTRAINT regions_pkey PRIMARY KEY (region_id);

ALTER TABLE ONLY public.service_config
    ADD CONSTRAINT service_config_pkey PRIMARY KEY (key);

ALTER TABLE ONLY public.suspicious_contract_score_history
    ADD CONSTRAINT suspicious_contract_score_history_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.suspicious_contract_scores
    ADD CONSTRAINT suspicious_contract_scores_pkey PRIMARY KEY (contract_id);

ALTER TABLE public.suspicious_contract_verdict_history
    ADD CONSTRAINT suspicious_contract_verdict_history_e2e_provenance_chk CHECK (((e2e_run_id IS NULL) = (e2e_actor_id IS NULL))) NOT VALID;

ALTER TABLE ONLY public.suspicious_contract_verdict_history
    ADD CONSTRAINT suspicious_contract_verdict_history_pkey PRIMARY KEY (id);

ALTER TABLE public.suspicious_contract_verdicts
    ADD CONSTRAINT suspicious_contract_verdicts_e2e_provenance_chk CHECK (((e2e_run_id IS NULL) = (e2e_actor_id IS NULL))) NOT VALID;

ALTER TABLE ONLY public.suspicious_contract_verdicts
    ADD CONSTRAINT suspicious_contract_verdicts_pkey PRIMARY KEY (contract_id);

ALTER TABLE ONLY public.suspicious_recalculation_state
    ADD CONSTRAINT suspicious_recalculation_state_pkey PRIMARY KEY (singleton);

ALTER TABLE ONLY public.tender_participant_sync_queue
    ADD CONSTRAINT tender_participant_sync_queue_pkey PRIMARY KEY (trd_buy_id);

ALTER TABLE ONLY public.tender_participants
    ADD CONSTRAINT tender_participants_pkey PRIMARY KEY (id);

ALTER TABLE public.unload_requests
    ADD CONSTRAINT unload_requests_e2e_provenance_chk CHECK (((e2e_run_id IS NULL) = (e2e_actor_id IS NULL))) NOT VALID;

ALTER TABLE ONLY public.unload_requests
    ADD CONSTRAINT unload_requests_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_name_key UNIQUE (name);

ALTER TABLE ONLY public.user_roles
    ADD CONSTRAINT user_roles_pkey PRIMARY KEY (id);

ALTER TABLE public.users
    ADD CONSTRAINT users_auth_provider_chk CHECK ((((provider = 'google'::text) AND (google_sub IS NOT NULL) AND (google_sub <> ''::text) AND (google_email IS NOT NULL) AND (google_email <> ''::text)) OR ((provider = 'e2e'::text) AND (google_sub IS NULL) AND (google_email IS NULL)))) NOT VALID;

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_pkey PRIMARY KEY (id);

ALTER TABLE ONLY public.users
    ADD CONSTRAINT users_username_key UNIQUE (username);

CREATE INDEX idx_accelerated_payments_assigned_tasks ON indicators.accelerated_payments USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_accelerated_payments_region_year_status ON indicators.accelerated_payments USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_accelerated_payments_trade_method_id ON indicators.accelerated_payments USING btree (trade_method_id);

CREATE INDEX idx_accelerated_payments_year_status ON indicators.accelerated_payments USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_accelerated_payments_year_status_region ON indicators.accelerated_payments USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_anomalous_prices_assigned_tasks ON indicators.anomalous_prices USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_anomalous_prices_region_year_status ON indicators.anomalous_prices USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_anomalous_prices_year_month ON indicators.anomalous_prices USING btree (year, month);

CREATE INDEX idx_anomalous_prices_year_status ON indicators.anomalous_prices USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_anomalous_prices_year_status_deviation_desc ON indicators.anomalous_prices USING btree (year, status, (
CASE compared_to_source
    WHEN 'goszakup'::text THEN goszakup_deviation_pct
    WHEN 'enstru'::text THEN enstru_deviation_pct
    ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
END) DESC NULLS LAST) WHERE (hidden = false);

CREATE INDEX idx_anomalous_prices_year_status_region ON indicators.anomalous_prices USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_contract_fragmentation_assigned_tasks ON indicators.contract_fragmentation USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_contract_fragmentation_contracts_json ON indicators.contract_fragmentation USING gin (contracts);

CREATE INDEX idx_contract_fragmentation_region_year_status ON indicators.contract_fragmentation USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_contract_fragmentation_trade_method_id ON indicators.contract_fragmentation USING btree (trade_method_id);

CREATE INDEX idx_contract_fragmentation_year_status ON indicators.contract_fragmentation USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_contract_fragmentation_year_status_region ON indicators.contract_fragmentation USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_contract_sum_increase_assigned_tasks ON indicators.contract_sum_increase USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_contract_sum_increase_first_id ON indicators.contract_sum_increase USING btree (first_id);

CREATE INDEX idx_contract_sum_increase_last_id ON indicators.contract_sum_increase USING btree (last_id);

CREATE INDEX idx_contract_sum_increase_region_year_status ON indicators.contract_sum_increase USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_contract_sum_increase_trade_method_id ON indicators.contract_sum_increase USING btree (trade_method_id);

CREATE INDEX idx_contract_sum_increase_year_status ON indicators.contract_sum_increase USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_contract_sum_increase_year_status_region ON indicators.contract_sum_increase USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_duplicate_plan_costs_region_year_status ON indicators.duplicate_plan_costs USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_duplicate_plan_costs_year_status ON indicators.duplicate_plan_costs USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_minimal_dumping_assigned_tasks ON indicators.minimal_dumping USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_minimal_dumping_region_year_status ON indicators.minimal_dumping USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_minimal_dumping_trade_method_id ON indicators.minimal_dumping USING btree (trade_method_id);

CREATE INDEX idx_minimal_dumping_year_status ON indicators.minimal_dumping USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_minimal_dumping_year_status_region ON indicators.minimal_dumping USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_seasonal_year_end_spike_region_year_status ON indicators.seasonal_year_end_spike USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_seasonal_year_end_spike_year_status ON indicators.seasonal_year_end_spike USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_super_dumping_assigned_tasks ON indicators.super_dumping USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_super_dumping_region_year_status ON indicators.super_dumping USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_super_dumping_trade_method_id ON indicators.super_dumping USING btree (trade_method_id);

CREATE INDEX idx_super_dumping_year_status ON indicators.super_dumping USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_super_dumping_year_status_region ON indicators.super_dumping USING btree (year, status, region_id) WHERE (hidden = false);

CREATE INDEX idx_unit_quantity_anomalies_region_year_status ON indicators.unit_quantity_anomalies USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_unit_quantity_anomalies_year_status ON indicators.unit_quantity_anomalies USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_joint_bidders_4_years_region_year_status ON partnerships.joint_bidders_4_years USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_joint_bidders_4_years_year_status ON partnerships.joint_bidders_4_years USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_partnership_intensity_years_assigned_tasks ON partnerships.partnership_intensity_years USING btree (assigned_to, status, region_id, year) WHERE (hidden = false);

CREATE INDEX idx_partnership_intensity_years_region_year_status ON partnerships.partnership_intensity_years USING btree (region_id, year, status) WHERE (hidden = false);

CREATE INDEX idx_partnership_intensity_years_year_status ON partnerships.partnership_intensity_years USING btree (year, status) WHERE (hidden = false);

CREATE INDEX idx_pi_years_customer_year ON partnerships.partnership_intensity_years USING btree (customer_bin, year);

CREATE INDEX idx_pi_years_supplier_bin_year ON partnerships.partnership_intensity_years USING btree (supplier_bin, year);

CREATE UNIQUE INDEX joint_bidders_2_generation_key_idx ON partnerships.joint_bidders_2_years USING btree (generation, participant_bin_1, participant_bin_2, year, month);

CREATE INDEX joint_bidders_2_generation_publication_idx ON partnerships.joint_bidders_2_years USING btree (generation, year, month, participant_bin_1, participant_bin_2);

CREATE UNIQUE INDEX joint_bidders_3_generation_key_idx ON partnerships.joint_bidders_3_years USING btree (generation, participant_bin_1, participant_bin_2, participant_bin_3, year, month);

CREATE INDEX joint_bidders_3_generation_publication_idx ON partnerships.joint_bidders_3_years USING btree (generation, year, month, participant_bin_1, participant_bin_2, participant_bin_3);

CREATE INDEX joint_bidders_pair_edges_stats_idx ON partnerships.joint_bidders_pair_edges_20260722230000 USING btree (run_id, year, month, scope, participant_bin_1, participant_bin_2, trd_buy_id);

CREATE INDEX joint_bidders_publication_pending_idx ON partnerships.joint_bidders_publication_progress USING btree (run_id, combination_size, year, month) WHERE (NOT completed);

CREATE UNIQUE INDEX joint_bidders_recalculation_generation_idx ON partnerships.joint_bidders_recalculation_runs USING btree (generation);

CREATE UNIQUE INDEX joint_bidders_recalculation_one_building_idx ON partnerships.joint_bidders_recalculation_runs USING btree (status) WHERE (status = 'building'::text);

CREATE INDEX joint_bidders_snapshot_supplier_batch_idx ON partnerships.joint_bidders_tender_membership_snapshot USING btree (run_id, year, month, supplier_bin, trd_buy_id);

CREATE INDEX joint_bidders_snapshot_tender_supplier_idx ON partnerships.joint_bidders_tender_membership_snapshot USING btree (run_id, year, month, trd_buy_id, supplier_bin);

CREATE INDEX joint_bidders_triple_packets_20260723010000_pending_validation_ ON partnerships.joint_bidders_triple_packets_20260723010000 USING btree (run_id, year, month, packet_number) WHERE (NOT publication_validated);

CREATE INDEX joint_bidders_triple_packets_pending_validation_idx ON partnerships.joint_bidders_triple_packets_20260722230000 USING btree (run_id, year, month, anchor_bin, candidate_start) WHERE (NOT publication_validated);

CREATE UNIQUE INDEX e2e_test_credentials_singleton_idx ON public.e2e_test_credentials USING btree ((true));

CREATE INDEX e2e_test_run_leases_run_id_idx ON public.e2e_test_run_leases USING btree (run_id);

CREATE UNIQUE INDEX e2e_test_runs_one_unfinished_principal_idx ON public.e2e_test_runs USING btree (app_user_id) WHERE (state <> 'finished'::text);

CREATE INDEX idx_analytics_company_indicator_total ON public.analytics_company_indicator_counts USING btree (total_count DESC);

CREATE INDEX idx_analytics_company_indicator_without_contract_sum_increase ON public.analytics_company_indicator_counts USING btree ((((((((COALESCE(partnership_intensity, 0) + COALESCE(accelerated_payments, 0)) + COALESCE(super_dumping, 0)) + COALESCE(minimal_dumping, 0)) + COALESCE(joint_bidders, 0)) + COALESCE(anomalous_prices, 0)) + COALESCE(contract_fragmentation, 0))) DESC, bin) WHERE (((((((COALESCE(partnership_intensity, 0) + COALESCE(accelerated_payments, 0)) + COALESCE(super_dumping, 0)) + COALESCE(minimal_dumping, 0)) + COALESCE(joint_bidders, 0)) + COALESCE(anomalous_prices, 0)) + COALESCE(contract_fragmentation, 0)) > 0);

CREATE INDEX idx_analytics_company_indicator_yearly_bin ON public.analytics_company_indicator_yearly_counts USING btree (bin, year DESC);

CREATE INDEX idx_analytics_company_indicator_yearly_total ON public.analytics_company_indicator_yearly_counts USING btree (year, total_count DESC);

CREATE INDEX idx_analytics_regional_trends_region ON public.analytics_regional_trends USING btree (region_id);

CREATE INDEX idx_app_kv_store_expires_at ON public.app_kv_store USING btree (expires_at);

CREATE INDEX idx_archival_contract_sync_tasks_claim ON public.archival_contract_sync_tasks USING btree (status, leased_until, fin_year) WHERE (status = ANY (ARRAY['pending'::text, 'error'::text, 'running'::text]));

CREATE INDEX idx_archival_contract_sync_tasks_fin_year ON public.archival_contract_sync_tasks USING btree (fin_year, status);

CREATE INDEX idx_cache_expires_at ON public.cache USING btree (expires_at);

CREATE INDEX idx_company_bin ON public.company USING btree (bin);

CREATE INDEX idx_company_bin_pattern ON public.company USING btree (bin text_pattern_ops);

CREATE INDEX idx_company_full_name_kk_trgm ON public.company USING gin (COALESCE(full_name_kk, ''::text) public.gin_trgm_ops);

CREATE INDEX idx_company_name_kk_trgm ON public.company USING gin (COALESCE(name_kk, ''::text) public.gin_trgm_ops);

CREATE INDEX idx_company_name_ru_search ON public.company USING gin (to_tsvector('russian'::regconfig, ((COALESCE(name_ru, ''::text) || ' '::text) || COALESCE(full_name_ru, ''::text))));

CREATE INDEX idx_company_year ON public.company USING btree (year);

CREATE INDEX idx_contract_plans_contract_amount ON public.contract_plans USING btree (contract_id, amount, price);

CREATE INDEX idx_contract_plans_contract_id ON public.contract_plans USING btree (contract_id);

CREATE INDEX idx_contract_plans_enstru_code ON public.contract_plans USING btree (ref_enstru_code, ref_units_code, pln_point_year);

CREATE INDEX idx_contract_plans_enstru_unit_price ON public.contract_plans USING btree (ref_enstru_code, ref_units_code, price) WHERE ((ref_enstru_code IS NOT NULL) AND (ref_units_code IS NOT NULL) AND (price > (0)::numeric));

CREATE INDEX idx_contract_plans_enstru_unit_year_price ON public.contract_plans USING btree (ref_enstru_code, ref_units_code, pln_point_year, price) WHERE ((ref_enstru_code IS NOT NULL) AND (ref_units_code IS NOT NULL) AND (pln_point_year IS NOT NULL) AND (price > (0)::numeric));

CREATE INDEX idx_contract_plans_unit_quantity_comparison ON public.contract_plans USING btree (ref_enstru_code, ref_units_code, (((COALESCE(NULLIF(amount, (0)::numeric), NULLIF(sum1, (0)::numeric), (price * (count)::numeric), (0)::numeric) / NULLIF((count)::numeric, (0)::numeric)))::double precision) DESC, id, contract_id) WHERE ((ref_enstru_code IS NOT NULL) AND (ref_units_code IS NOT NULL) AND (COALESCE(is_deleted, 0) = 0) AND (COALESCE(is_active, 1) <> 0) AND (count IS NOT NULL) AND (count > (0)::double precision) AND (COALESCE(NULLIF(amount, (0)::numeric), NULLIF(sum1, (0)::numeric), (price * (count)::numeric), (0)::numeric) > (0)::numeric));

CREATE INDEX idx_contract_sync_chunks_claim ON public.contract_sync_chunks USING btree (status, leased_until, id) WHERE (status = ANY (ARRAY['pending'::text, 'error'::text, 'running'::text]));

CREATE INDEX idx_contract_sync_chunks_run_status ON public.contract_sync_chunks USING btree (run_id, status);

CREATE INDEX idx_contract_sync_runs_status ON public.contract_sync_runs USING btree (status, created_at);

CREATE INDEX idx_contracts_crdate ON public.contracts USING btree (crdate);

CREATE INDEX idx_contracts_customer_supplier_bin ON public.contracts USING btree (customer_bin, supplier_bin);

CREATE INDEX idx_contracts_last_update_id ON public.contracts USING btree (last_update_date, id);

CREATE INDEX idx_contracts_ref_year_type_id ON public.contracts USING btree (ref_contract_year_type_id);

CREATE INDEX idx_contracts_region_fin_year ON public.contracts USING btree (region_id, fin_year);

CREATE INDEX idx_contracts_root_id_parent_id ON public.contracts USING btree (root_id, parent_id);

CREATE INDEX idx_contracts_suspicious_customer_status_updated ON public.contracts USING btree (customer_bin, COALESCE(last_update_date, crdate) DESC, id) INCLUDE (ref_contract_status_id) WHERE (customer_bin <> ''::text);

CREATE INDEX idx_contracts_suspicious_supplier_status_updated ON public.contracts USING btree (supplier_bin, COALESCE(last_update_date, crdate) DESC, id) INCLUDE (ref_contract_status_id) WHERE (supplier_bin <> ''::text);

CREATE INDEX idx_contracts_trade_method_analytics ON public.contracts USING btree (fakt_trade_name, customer_bin, supplier_bin, fin_year) WHERE (fakt_trade_name <> ''::text);

CREATE INDEX idx_contracts_trade_method_id ON public.contracts USING btree (trade_method_id);

CREATE INDEX idx_contracts_trd_buy_fin_year ON public.contracts USING btree (trd_buy_id, fin_year);

CREATE INDEX idx_contracts_trd_buy_id ON public.contracts USING btree (trd_buy_id) WHERE (trd_buy_id > 0);

CREATE INDEX idx_enstru_price_data_year ON public.enstru_price_data USING btree (year);

CREATE INDEX idx_indicator_events_lookup ON public.indicator_events USING btree (indicator, indicator_id, created_at DESC);

CREATE INDEX idx_indicator_feedback_contract_created ON public.indicator_feedback USING btree (contract_id, created_at DESC);

CREATE INDEX idx_indicator_feedback_indicator_created ON public.indicator_feedback USING btree (indicator_id, created_at DESC);

CREATE INDEX idx_indicator_response_cache_expires_at ON public.indicator_response_cache USING btree (expires_at);

CREATE INDEX idx_indicator_response_cache_indicator ON public.indicator_response_cache USING btree (indicator);

CREATE UNIQUE INDEX idx_indicator_response_cache_indicator_endpoint_request_hash ON public.indicator_response_cache USING btree (indicator, endpoint, request_hash);

CREATE INDEX idx_indicator_weight_history_indicator_created ON public.indicator_weight_history USING btree (indicator_id, created_at DESC);

CREATE INDEX idx_job_failures_dead_lettered ON public.job_failures USING btree (dead_lettered) WHERE (dead_lettered = true);

CREATE INDEX idx_job_failures_last_failure_at ON public.job_failures USING btree (last_failure_at);

CREATE UNIQUE INDEX idx_mv_company_risk_bin ON public.mv_company_risk USING btree (company_bin);

CREATE INDEX idx_mv_company_risk_score ON public.mv_company_risk USING btree (risk_score DESC, company_bin) WHERE (risk_score > 0);

CREATE UNIQUE INDEX idx_mv_company_risk_trend_company_period ON public.mv_company_risk_trend USING btree (company_bin, period);

CREATE INDEX idx_suspicious_contract_verdict_history_contract_date ON public.suspicious_contract_verdict_history USING btree (contract_id, created_at DESC);

CREATE INDEX idx_suspicious_history_contract_date ON public.suspicious_contract_score_history USING btree (contract_id, calculated_at DESC);

CREATE INDEX idx_suspicious_scores_calculated_at ON public.suspicious_contract_scores USING btree (calculated_at DESC);

CREATE INDEX idx_suspicious_scores_risk_level ON public.suspicious_contract_scores USING btree (risk_level);

CREATE INDEX idx_suspicious_scores_score ON public.suspicious_contract_scores USING btree (score DESC);

CREATE INDEX idx_tender_participant_sync_error_claim ON public.tender_participant_sync_queue USING btree (trd_buy_id) INCLUDE (leased_until) WHERE (status = 'error'::text);

CREATE INDEX idx_tender_participant_sync_pending_claim ON public.tender_participant_sync_queue USING btree (trd_buy_id) INCLUDE (leased_until) WHERE (status = 'pending'::text);

CREATE INDEX idx_tender_participant_sync_running_claim ON public.tender_participant_sync_queue USING btree (trd_buy_id) INCLUDE (leased_until) WHERE (status = 'running'::text);

CREATE INDEX idx_tender_participants_supplier_bin ON public.tender_participants USING btree (supplier_bin);

CREATE INDEX idx_tender_participants_trd_buy_bin_suspicious ON public.tender_participants USING btree (trd_buy_id, supplier_bin);

CREATE INDEX idx_tender_participants_trd_buy_id ON public.tender_participants USING btree (trd_buy_id);

CREATE INDEX idx_unload_requests_creation_notification_queue ON public.unload_requests USING btree (created_at, id) WHERE (created_notification_sent_at IS NULL);

CREATE INDEX idx_unload_requests_owner_user_id ON public.unload_requests USING btree (owner_user_id, id DESC) WHERE (owner_user_id IS NOT NULL);

CREATE INDEX idx_unload_requests_publication_cleanup ON public.unload_requests USING btree (publication_cleanup_retry_not_before, publication_created_at, id) WHERE (publication_key IS NOT NULL);

CREATE INDEX idx_unload_requests_queue ON public.unload_requests USING btree (status, locked_at, created_at);

CREATE INDEX idx_unload_requests_retry_queue ON public.unload_requests USING btree (status, retry_not_before, created_at);

CREATE INDEX idx_unload_requests_staging_cleanup ON public.unload_requests USING btree (staging_cleanup_retry_not_before, staging_created_at, id) WHERE (staging_key IS NOT NULL);

CREATE INDEX idx_users_role_ids ON public.users USING gin (role_ids);

CREATE INDEX indicator_events_e2e_run_id_idx ON public.indicator_events USING btree (e2e_run_id) WHERE (e2e_run_id IS NOT NULL);

CREATE INDEX indicator_events_joint_bidder_identity_idx ON public.indicator_events USING btree (indicator, joint_bidder_arity, indicator_id, id DESC);

CREATE INDEX indicator_feedback_e2e_run_id_idx ON public.indicator_feedback USING btree (e2e_run_id) WHERE (e2e_run_id IS NOT NULL);

CREATE INDEX suspicious_contract_verdict_history_e2e_run_id_idx ON public.suspicious_contract_verdict_history USING btree (e2e_run_id) WHERE (e2e_run_id IS NOT NULL);

CREATE INDEX unload_requests_e2e_run_id_idx ON public.unload_requests USING btree (e2e_run_id) WHERE (e2e_run_id IS NOT NULL);

CREATE UNIQUE INDEX users_e2e_singleton_idx ON public.users USING btree ((true)) WHERE (provider = 'e2e'::text);

CREATE UNIQUE INDEX users_provider_google_email_idx ON public.users USING btree (provider, google_email) WHERE (google_email IS NOT NULL);

CREATE UNIQUE INDEX users_provider_google_sub_idx ON public.users USING btree (provider, google_sub) WHERE (google_sub IS NOT NULL);

CREATE TRIGGER accelerated_payments_e2e_journal BEFORE UPDATE ON indicators.accelerated_payments FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER anomalous_prices_e2e_journal BEFORE UPDATE ON indicators.anomalous_prices FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER contract_fragmentation_e2e_journal BEFORE UPDATE ON indicators.contract_fragmentation FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER contract_sum_increase_e2e_journal BEFORE UPDATE ON indicators.contract_sum_increase FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER duplicate_plan_costs_e2e_journal BEFORE UPDATE ON indicators.duplicate_plan_costs FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER minimal_dumping_e2e_journal BEFORE UPDATE ON indicators.minimal_dumping FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER seasonal_year_end_spike_e2e_journal BEFORE UPDATE ON indicators.seasonal_year_end_spike FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER super_dumping_e2e_journal BEFORE UPDATE ON indicators.super_dumping FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER trg_accelerated_payments_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.accelerated_payments FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_contract_fragmentation_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.contract_fragmentation FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_contract_sum_increase_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.contract_sum_increase FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_minimal_dumping_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.minimal_dumping FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER trg_super_dumping_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name ON indicators.super_dumping FOR EACH ROW EXECUTE FUNCTION public.sync_indicator_trade_method_id();

CREATE TRIGGER unit_quantity_anomalies_e2e_journal BEFORE UPDATE ON indicators.unit_quantity_anomalies FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER joint_bidders_pair_aggregate_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_aggregates FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_e2e_journal BEFORE UPDATE ON partnerships.joint_bidders_2_workflow FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER joint_bidders_pair_edge_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_edges_20260722230000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_finalize_batch_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_finalize_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_finalize_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_finalize FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_finalize_progress_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_finalize_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_packet_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_packets_20260722230000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_packet_immutable_trigger_20260723010000 BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_pair_packets_20260723010000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_pair_shadow_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_2_shadow FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_publication_progress_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_publication_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_recalculation_batch_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_recalculation_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_snapshot_batch_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_snapshot_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_snapshot_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_tender_membership_snapshot FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_snapshot_packet_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_snapshot_packets FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_supplier_total_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_supplier_totals FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_anchor_edge_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_anchor_edges FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_e2e_journal BEFORE UPDATE ON partnerships.joint_bidders_3_workflow FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE TRIGGER joint_bidders_triple_finalize_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_finalize_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_packet_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_packets_20260722230000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000 BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_packets_20260723010000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_partial_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_partial FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_progress_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_triple_batch_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER joint_bidders_triple_shadow_immutable_trigger BEFORE INSERT OR DELETE OR UPDATE ON partnerships.joint_bidders_3_shadow FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

CREATE TRIGGER partnership_intensity_e2e_journal BEFORE UPDATE ON partnerships.partnership_intensity_years FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_indicator_mutation();

CREATE CONSTRAINT TRIGGER credentials_e2e_binding_constraint AFTER INSERT OR DELETE OR UPDATE ON public.e2e_test_credentials DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.enforce_e2e_principal_singleton_binding();

CREATE TRIGGER e2e_company_reports_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.e2e_company_reports FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE TRIGGER e2e_test_objects_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.e2e_test_objects FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE TRIGGER indicator_events_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.indicator_events FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE TRIGGER indicator_feedback_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.indicator_feedback FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE TRIGGER suspicious_contract_verdicts_e2e_journal BEFORE INSERT OR UPDATE ON public.suspicious_contract_verdicts FOR EACH ROW EXECUTE FUNCTION public.journal_e2e_suspicious_mutation();

CREATE TRIGGER suspicious_verdict_history_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.suspicious_contract_verdict_history FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE TRIGGER trg_contracts_sync_trade_method_id BEFORE INSERT OR UPDATE OF fakt_trade_name, fakt_trade_name_kk ON public.contracts FOR EACH ROW EXECUTE FUNCTION public.sync_contracts_trade_method_id();

CREATE TRIGGER unload_requests_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.unload_requests FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

CREATE CONSTRAINT TRIGGER users_e2e_binding_constraint AFTER INSERT OR DELETE OR UPDATE ON public.users DEFERRABLE INITIALLY DEFERRED FOR EACH ROW EXECUTE FUNCTION public.enforce_e2e_principal_singleton_binding();

CREATE TRIGGER zz_suspicious_verdicts_validate_e2e_provenance BEFORE INSERT OR UPDATE ON public.suspicious_contract_verdicts FOR EACH ROW EXECUTE FUNCTION public.validate_e2e_provenance();

ALTER TABLE ONLY partnerships.joint_bidders_2_shadow
    ADD CONSTRAINT joint_bidders_2_shadow_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_2_workflow
    ADD CONSTRAINT joint_bidders_2_workflow_id_fkey FOREIGN KEY (id) REFERENCES partnerships.joint_bidders_2_identity(id) ON DELETE RESTRICT;

ALTER TABLE ONLY partnerships.joint_bidders_3_shadow
    ADD CONSTRAINT joint_bidders_3_shadow_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_3_workflow
    ADD CONSTRAINT joint_bidders_3_workflow_id_fkey FOREIGN KEY (id) REFERENCES partnerships.joint_bidders_3_identity(id) ON DELETE RESTRICT;

ALTER TABLE ONLY partnerships.joint_bidders_event_arity_backfill_report
    ADD CONSTRAINT joint_bidders_event_arity_backfill_report_event_id_fkey FOREIGN KEY (event_id) REFERENCES public.indicator_events(id) ON DELETE RESTRICT;

ALTER TABLE ONLY partnerships.joint_bidders_pair_aggregates
    ADD CONSTRAINT joint_bidders_pair_aggregates_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_edges_20260722230000
    ADD CONSTRAINT joint_bidders_pair_edges_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize_batches
    ADD CONSTRAINT joint_bidders_pair_finalize_batches_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize_progress
    ADD CONSTRAINT joint_bidders_pair_finalize_progress_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_finalize
    ADD CONSTRAINT joint_bidders_pair_finalize_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_packets_20260723010000
    ADD CONSTRAINT joint_bidders_pair_packets_20260723010000_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_pair_packets_20260722230000
    ADD CONSTRAINT joint_bidders_pair_packets_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_publication_progress
    ADD CONSTRAINT joint_bidders_publication_progress_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_recalculation_batches
    ADD CONSTRAINT joint_bidders_recalculation_batches_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_snapshot_batches
    ADD CONSTRAINT joint_bidders_snapshot_batches_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_snapshot_packets
    ADD CONSTRAINT joint_bidders_snapshot_packets_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_supplier_totals
    ADD CONSTRAINT joint_bidders_supplier_totals_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_tender_membership_snapshot
    ADD CONSTRAINT joint_bidders_tender_membership_snapshot_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_accumulator_20260722100000
    ADD CONSTRAINT joint_bidders_triple_accumulator_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_anchor_edges
    ADD CONSTRAINT joint_bidders_triple_anchor_edges_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_batch_progress
    ADD CONSTRAINT joint_bidders_triple_batch_progress_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_finalize_batches
    ADD CONSTRAINT joint_bidders_triple_finalize_batches_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260723010000
    ADD CONSTRAINT joint_bidders_triple_packets_20260723010000_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722100000
    ADD CONSTRAINT joint_bidders_triple_packets_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_packets_20260722230000
    ADD CONSTRAINT joint_bidders_triple_packets_run_id_fkey1 FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY partnerships.joint_bidders_triple_partial
    ADD CONSTRAINT joint_bidders_triple_partial_run_id_fkey FOREIGN KEY (run_id) REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.contract_sync_chunks
    ADD CONSTRAINT contract_sync_chunks_run_id_fkey FOREIGN KEY (run_id) REFERENCES public.contract_sync_runs(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.e2e_company_reports
    ADD CONSTRAINT e2e_company_reports_run_id_e2e_actor_id_fkey FOREIGN KEY (run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_indicator_rollback_journal
    ADD CONSTRAINT e2e_indicator_rollback_journal_run_id_e2e_actor_id_fkey FOREIGN KEY (run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_suspicious_rollback_journal
    ADD CONSTRAINT e2e_suspicious_rollback_journal_run_id_e2e_actor_id_fkey FOREIGN KEY (run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_credentials
    ADD CONSTRAINT e2e_test_credentials_app_user_id_fkey FOREIGN KEY (app_user_id) REFERENCES public.users(id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_objects
    ADD CONSTRAINT e2e_test_objects_run_id_e2e_actor_id_fkey FOREIGN KEY (run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_run_leases
    ADD CONSTRAINT e2e_test_run_leases_run_id_app_user_id_fkey FOREIGN KEY (run_id, app_user_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_runs
    ADD CONSTRAINT e2e_test_runs_app_user_id_fkey FOREIGN KEY (app_user_id) REFERENCES public.e2e_test_credentials(app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_sessions
    ADD CONSTRAINT e2e_test_sessions_app_user_id_fkey FOREIGN KEY (app_user_id) REFERENCES public.e2e_test_credentials(app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_sessions
    ADD CONSTRAINT e2e_test_sessions_run_id_app_user_id_fkey FOREIGN KEY (run_id, app_user_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.e2e_test_suite_owner
    ADD CONSTRAINT e2e_test_suite_owner_app_user_id_fkey FOREIGN KEY (app_user_id) REFERENCES public.e2e_test_credentials(app_user_id) ON DELETE RESTRICT;

ALTER TABLE ONLY public.indicator_events
    ADD CONSTRAINT indicator_events_e2e_run_actor_fk FOREIGN KEY (e2e_run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT NOT VALID;

ALTER TABLE ONLY public.indicator_feedback
    ADD CONSTRAINT indicator_feedback_contract_id_fkey FOREIGN KEY (contract_id) REFERENCES public.contracts(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.indicator_feedback
    ADD CONSTRAINT indicator_feedback_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);

ALTER TABLE ONLY public.indicator_feedback
    ADD CONSTRAINT indicator_feedback_e2e_run_actor_fk FOREIGN KEY (e2e_run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT NOT VALID;

ALTER TABLE ONLY public.suspicious_contract_verdict_history
    ADD CONSTRAINT suspicious_contract_verdict_history_contract_id_fkey FOREIGN KEY (contract_id) REFERENCES public.contracts(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.suspicious_contract_verdict_history
    ADD CONSTRAINT suspicious_contract_verdict_history_created_by_fkey FOREIGN KEY (created_by) REFERENCES public.users(id);

ALTER TABLE ONLY public.suspicious_contract_verdict_history
    ADD CONSTRAINT suspicious_contract_verdict_history_e2e_run_actor_fk FOREIGN KEY (e2e_run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT NOT VALID;

ALTER TABLE ONLY public.suspicious_contract_verdicts
    ADD CONSTRAINT suspicious_contract_verdicts_contract_id_fkey FOREIGN KEY (contract_id) REFERENCES public.contracts(id) ON DELETE CASCADE;

ALTER TABLE ONLY public.suspicious_contract_verdicts
    ADD CONSTRAINT suspicious_contract_verdicts_e2e_run_actor_fk FOREIGN KEY (e2e_run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT NOT VALID;

ALTER TABLE ONLY public.suspicious_contract_verdicts
    ADD CONSTRAINT suspicious_contract_verdicts_updated_by_fkey FOREIGN KEY (updated_by) REFERENCES public.users(id);

ALTER TABLE ONLY public.unload_requests
    ADD CONSTRAINT unload_requests_e2e_run_actor_fk FOREIGN KEY (e2e_run_id, e2e_actor_id) REFERENCES public.e2e_test_runs(run_id, app_user_id) ON DELETE RESTRICT NOT VALID;

REVOKE EXECUTE ON FUNCTION public.claim_e2e_test_suite_owner(uuid, integer, interval) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.heartbeat_e2e_test_suite_owner(uuid, integer, interval) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.release_e2e_test_suite_owner(uuid, integer) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.start_e2e_run_recovery(uuid, integer) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.rollback_e2e_run_business_state(uuid, integer) FROM PUBLIC;
REVOKE EXECUTE ON FUNCTION public.complete_e2e_run_recovery(uuid, integer) FROM PUBLIC;

REVOKE SELECT ON TABLE public.pg_stat_statements FROM PUBLIC;
GRANT SELECT ON TABLE public.pg_stat_statements TO pg_read_all_stats;

GRANT SELECT ON TABLE public.adalqarau_pg_stat_statements TO adalqarau_pg_observer;

REVOKE SELECT ON TABLE public.pg_stat_statements_info FROM PUBLIC;
GRANT SELECT ON TABLE public.pg_stat_statements_info TO pg_read_all_stats;

GRANT SELECT ON TABLE public.adalqarau_pg_stat_statements_info TO adalqarau_pg_observer;

INSERT INTO partnerships.joint_bidders_recalculation_request (singleton, requested_generation, published_generation, analytics_generation, request_reason, staging_capacity_bytes, min_free_space_bytes, requested_at, published_at, active_serving_generation, active_serving_through_year, packet_temp_capacity_bytes, packet_wal_capacity_bytes, packet_input_row_limit, packet_temp_bytes_per_input_row, packet_wal_bytes_per_output_row, packet_fixed_overhead_bytes, capacity_attested_at) VALUES (true, 1, 0, 0, 'fresh baseline initialization; capacity attestation required', 322122547200, 68719476736, '2026-07-24 12:30:48.776013+00', NULL, 0, 2015, NULL, NULL, 50000, 2048, 4096, 67108864, NULL);

INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (1, 'contract_2016', NULL, '2016-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (2, 'contract_2017', NULL, '2017-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (3, 'contract_2018', NULL, '2018-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (4, 'contract_2019', NULL, '2019-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (5, 'contract_2020', NULL, '2020-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (6, 'contract_2021', NULL, '2021-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (7, 'contract_2022', NULL, '2022-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (8, 'contract_2023', NULL, '2023-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (9, 'contract_2024', NULL, '2024-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (10, 'contract_2025', NULL, '2025-01-01 00:00:00+00');
INSERT INTO public.cron_info (id, entity_type, last_processed_id, last_sync_time) VALUES (11, 'contract_2026', NULL, '2026-01-01 00:00:00+00');

INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('contract_sum_increase', true, '{}', 'Contract sum increase', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('partnership_intensity', true, '{}', 'Partnership intensity', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('accelerated_payments', true, '{}', 'Accelerated payments', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('super_dumping', true, '{}', 'Super dumping', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('minimal_dumping', true, '{}', 'Minimal dumping', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('joint_bidders', true, '{}', 'Joint bidders', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('anomalous_prices', true, '{}', 'Anomalous prices', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('contract_fragmentation', true, '{}', 'Contract fragmentation', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('suspicious_contracts', true, '{}', 'Suspicious contracts', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('seasonal_year_end_spike', true, '{2}', 'Seasonal year-end payment spike', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('duplicate_plan_costs', true, '{2}', 'Duplicate plan costs', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('unit_quantity_anomalies', true, '{2}', 'Unit quantity anomalies', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('low_competition_signal', false, '{2}', 'Low competition signal', '2026-07-24 12:30:46.987269+00');
INSERT INTO public.indicator_access_flags (indicator, enabled, allowed_role_ids, description, updated_at) VALUES ('payment_contract_delta', false, '{2}', 'Payment contract delta', '2026-07-24 12:30:46.987269+00');

INSERT INTO public.indicator_weights (indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, "precision", phase, updated_at) VALUES ('low_competition', 0.25, 0.25, 0.25, 0, 0, 'PRECISION', '2026-07-24 12:30:47.648004+00');
INSERT INTO public.indicator_weights (indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, "precision", phase, updated_at) VALUES ('price_deviation', 0.2, 0.2, 0.2, 0, 0, 'PRECISION', '2026-07-24 12:30:47.648004+00');
INSERT INTO public.indicator_weights (indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, "precision", phase, updated_at) VALUES ('fragmentation_risk', 0.2, 0.2, 0.2, 0, 0, 'PRECISION', '2026-07-24 12:30:47.648004+00');
INSERT INTO public.indicator_weights (indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, "precision", phase, updated_at) VALUES ('link_concentration', 0.2, 0.2, 0.2, 0, 0, 'PRECISION', '2026-07-24 12:30:47.648004+00');
INSERT INTO public.indicator_weights (indicator_id, base_weight, learned_weight, previous_learned_weight, feedback_count, "precision", phase, updated_at) VALUES ('historical_issues', 0.15, 0.15, 0.15, 0, 0, 'PRECISION', '2026-07-24 12:30:47.648004+00');

INSERT INTO public.regions (region_id, "values") VALUES (0, '{}');
INSERT INTO public.regions (region_id, "values") VALUES (1, '{г.Астана,г.Нур-Султан,Астана,Г.АСТАНА}');
INSERT INTO public.regions (region_id, "values") VALUES (2, '{г.Алматы,Г.АЛМАТЫ}');
INSERT INTO public.regions (region_id, "values") VALUES (3, '{г.Шымкент,Шымкент}');
INSERT INTO public.regions (region_id, "values") VALUES (4, '{"область Абай",Семей,Маканчи}');
INSERT INTO public.regions (region_id, "values") VALUES (5, '{"Акмолинская область","г. Кокшетау","г. АТБАСАР"}');
INSERT INTO public.regions (region_id, "values") VALUES (6, '{"Актюбинская область","г. Шубаркудук"}');
INSERT INTO public.regions (region_id, "values") VALUES (7, '{"Алматинская область",Конаев,Капшагай,Талгар,Есик,Отеген-Батыр,Кеген}');
INSERT INTO public.regions (region_id, "values") VALUES (8, '{Атырау,"Атырауская область","Атырау облысы"}');
INSERT INTO public.regions (region_id, "values") VALUES (9, '{"Восточно-Казахстанская область",Самарское,Усть-Каменогорск,Риддер}');
INSERT INTO public.regions (region_id, "values") VALUES (10, '{"Жамбылская область",Тараз,Жанатас}');
INSERT INTO public.regions (region_id, "values") VALUES (11, '{"область Жетісу",Талдыкорган,Жаркент}');
INSERT INTO public.regions (region_id, "values") VALUES (12, '{"Западно-Казахстанская область",Уральск}');
INSERT INTO public.regions (region_id, "values") VALUES (13, '{"Карагандинская область",Караганда,Темиртау,Ботакара,Балхаш}');
INSERT INTO public.regions (region_id, "values") VALUES (14, '{"Костанайская область",Костанай,Тобыл}');
INSERT INTO public.regions (region_id, "values") VALUES (15, '{"Кызылординская область","Қызылорда облысы"}');
INSERT INTO public.regions (region_id, "values") VALUES (16, '{"Мангистауская область",Актау,"Маңғысыстау облысы",Шетпе}');
INSERT INTO public.regions (region_id, "values") VALUES (17, '{"Павлодарская область",Павлодар,Аксу,Экибастуз}');
INSERT INTO public.regions (region_id, "values") VALUES (18, '{"Северо-Казахстанская область",Петропавловск,Тайынша}');
INSERT INTO public.regions (region_id, "values") VALUES (19, '{"Туркестанская область","Южно-Казахстанская область","Түркістан облысы",Оңтүстік,Жетысай,Шардара,Ленгер,Мырзакент,Кентау}');
INSERT INTO public.regions (region_id, "values") VALUES (20, '{"область Ұлытау",Жезказган,Сатпаев}');

INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_sum_threshold', '10000000', 'float', 'Minimum contract sum threshold for analysis', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_diff_percentage_threshold', '15', 'float', 'Percentage threshold for contract difference detection', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('dumping_percentage_threshold', '30', 'float', 'Percentage threshold for dumping detection', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('minimal_dumping_percentage_threshold', '5', 'float', 'Minimal percentage threshold for dumping detection', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('fetch_contracts_batch_size', '100', 'int', 'Batch size for fetching contracts from API', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('save_contracts_batch_size', '100', 'int', 'Batch size for saving contracts to database', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('frequent_cobidders_threshold', '70', 'float', 'Percentage threshold for frequent co-bidders detection', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('customer_supplier_pairs_threshold', '0.7', 'float', 'Percentage threshold (0-1) for customer-supplier pairs visibility', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('customer_supplier_pairs_min_count', '5', 'int', 'Minimum contract count for customer-supplier pairs visibility', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('problematic_contracts_payment_days', '5', 'int', 'Maximum days between contract creation and first payment for problematic contracts', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('frequent_cobidders_years_lookback', '2', 'int', 'Number of years to look back for frequent co-bidders analysis', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('indicator_sum_threshold', '10000000', 'float', 'Minimum contract sum for indicators', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('anomalous_price_min_price', '100000', 'float', 'Minimum item price for anomalous prices indicator', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('anomalous_price_percentage_threshold', '15', 'float', 'Percentage threshold for anomalous price detection', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_fragmentation_min_sum', '0', 'float', 'Minimum contract sum for contract fragmentation indicator', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_fragmentation_max_sum', '3000000', 'float', 'Maximum contract sum for contract fragmentation indicator', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_fragmentation_month_range', '3', 'int', 'Month range for contract fragmentation indicator', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('parallel_workers_enabled', 'false', 'bool', 'Enable parallel indicator workers', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_sync_pipeline_enabled', 'false', 'bool', 'Enable durable DB-backed contract sync pipeline', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_sync_chunk_days', '1', 'int', 'Date range size in days for contract sync chunks', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_sync_worker_count', '2', 'int', 'Number of contract sync chunks claimed per sync worker loop', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('contract_sync_tender_worker_count', '4', 'int', 'Number of tender participant jobs claimed per sync worker loop', '2026-07-24 12:30:45.829408');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('seasonal_year_end_min_total_sum', '10000000', 'float', 'Minimum payment sum for seasonal year-end spike detection', '2026-07-24 12:30:46.987269');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('seasonal_year_end_december_share_threshold', '0.4', 'float', 'Minimum December payment share for seasonal year-end spike detection', '2026-07-24 12:30:46.987269');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('seasonal_year_end_min_payment_count', '3', 'int', 'Minimum payment count for seasonal year-end spike detection', '2026-07-24 12:30:46.987269');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('duplicate_plan_costs_min_duplicate_count', '2', 'int', 'Minimum duplicate plan item count', '2026-07-24 12:30:46.987269');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('unit_quantity_anomaly_min_group_size', '30', 'int', 'Minimum comparable item group size for unit quantity anomalies', '2026-07-24 12:30:46.987269');
INSERT INTO public.service_config (key, value, value_type, description, updated_at) VALUES ('unit_quantity_anomaly_zscore_threshold', '3', 'float', 'Minimum absolute z-score for unit quantity anomalies', '2026-07-24 12:30:46.987269');

INSERT INTO public.suspicious_recalculation_state (singleton, requested_generation, processed_generation, updated_at) VALUES (true, 0, 0, '2026-07-24 12:30:47.66055+00');

INSERT INTO public.user_roles (id, name) VALUES (1, 'user');
INSERT INTO public.user_roles (id, name) VALUES (2, 'admin');
INSERT INTO public.user_roles (id, name) VALUES (3, 'viewer');

SELECT pg_catalog.setval('indicators.anomalous_prices_id_seq', 1, false);

SELECT pg_catalog.setval('indicators.contract_fragmentation_id_seq', 1, false);

SELECT pg_catalog.setval('indicators.contract_sum_increase_id_seq', 1, false);

SELECT pg_catalog.setval('indicators.duplicate_plan_costs_id_seq', 1, false);

SELECT pg_catalog.setval('indicators.seasonal_year_end_spike_id_seq', 1, false);

SELECT pg_catalog.setval('indicators.unit_quantity_anomalies_id_seq', 1, false);

SELECT pg_catalog.setval('partnerships.joint_bidders_2_identity_id_seq', 1, true);

SELECT pg_catalog.setval('partnerships.joint_bidders_2_years_id_seq', 1, false);

SELECT pg_catalog.setval('partnerships.joint_bidders_3_identity_id_seq', 1, true);

SELECT pg_catalog.setval('partnerships.joint_bidders_3_years_id_seq', 1, false);

SELECT pg_catalog.setval('partnerships.joint_bidders_4_years_id_seq', 1, false);

SELECT pg_catalog.setval('partnerships.joint_bidders_recalculation_runs_id_seq', 1, false);

SELECT pg_catalog.setval('partnerships.partnership_intensity_years_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_high_risk_cobidders_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_indicators_by_region_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_indicators_by_year_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_market_stats_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_participant_distribution_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_partnership_by_trade_method_id_seq', 1, false);

SELECT pg_catalog.setval('public.analytics_tender_competition_id_seq', 1, false);

SELECT pg_catalog.setval('public.archival_contract_sync_tasks_id_seq', 1, false);

SELECT pg_catalog.setval('public.company_reports_id_seq', 1, false);

SELECT pg_catalog.setval('public.contract_sync_chunks_id_seq', 1, false);

SELECT pg_catalog.setval('public.contract_sync_runs_id_seq', 1, false);

SELECT pg_catalog.setval('public.cron_info_id_seq', 11, true);

SELECT pg_catalog.setval('public.e2e_company_reports_id_seq', 1, false);

SELECT pg_catalog.setval('public.enstru_price_data_id_seq', 1, false);

SELECT pg_catalog.setval('public.indicator_events_id_seq', 1, false);

SELECT pg_catalog.setval('public.indicator_feedback_id_seq', 1, false);

SELECT pg_catalog.setval('public.indicator_weight_history_id_seq', 1, false);

SELECT pg_catalog.setval('public.job_failures_id_seq', 1, false);

SELECT pg_catalog.setval('public.ref_enstru_registry_id_seq', 1, false);

SELECT pg_catalog.setval('public.ref_trade_methods_id_seq', 1, false);

SELECT pg_catalog.setval('public.suspicious_contract_score_history_id_seq', 1, false);

SELECT pg_catalog.setval('public.suspicious_contract_verdict_history_id_seq', 1, false);

SELECT pg_catalog.setval('public.unload_requests_id_seq', 1, false);

SELECT pg_catalog.setval('public.users_id_seq', 1, false);

REFRESH MATERIALIZED VIEW public.mv_company_risk;
REFRESH MATERIALIZED VIEW public.mv_company_risk_trend;

-- +goose StatementEnd

-- +goose Down
-- The baseline is forward-only. Restore from backup or repair forward.
SELECT 1;
