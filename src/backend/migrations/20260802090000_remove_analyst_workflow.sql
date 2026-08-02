-- +goose Up
-- +goose StatementBegin
DROP VIEW partnerships.joint_bidders_2_active;
DROP VIEW partnerships.joint_bidders_3_active;

DROP TRIGGER accelerated_payments_e2e_journal ON indicators.accelerated_payments;
DROP TRIGGER anomalous_prices_e2e_journal ON indicators.anomalous_prices;
DROP TRIGGER contract_fragmentation_e2e_journal ON indicators.contract_fragmentation;
DROP TRIGGER contract_sum_increase_e2e_journal ON indicators.contract_sum_increase;
DROP TRIGGER duplicate_plan_costs_e2e_journal ON indicators.duplicate_plan_costs;
DROP TRIGGER minimal_dumping_e2e_journal ON indicators.minimal_dumping;
DROP TRIGGER seasonal_year_end_spike_e2e_journal ON indicators.seasonal_year_end_spike;
DROP TRIGGER super_dumping_e2e_journal ON indicators.super_dumping;
DROP TRIGGER unit_quantity_anomalies_e2e_journal ON indicators.unit_quantity_anomalies;
DROP TRIGGER partnership_intensity_e2e_journal ON partnerships.partnership_intensity_years;
DROP TRIGGER joint_bidders_pair_e2e_journal ON partnerships.joint_bidders_2_workflow;
DROP TRIGGER joint_bidders_triple_e2e_journal ON partnerships.joint_bidders_3_workflow;
DROP TRIGGER suspicious_contract_verdicts_e2e_journal ON public.suspicious_contract_verdicts;
DROP TRIGGER zz_suspicious_verdicts_validate_e2e_provenance ON public.suspicious_contract_verdicts;
DROP TRIGGER suspicious_verdict_history_validate_e2e_provenance ON public.suspicious_contract_verdict_history;

DROP FUNCTION public.rollback_e2e_run_business_state(uuid, integer);
DROP FUNCTION public.rollback_e2e_indicator_entity(uuid, regclass, bigint);
DROP FUNCTION public.rollback_e2e_suspicious_contract(uuid, bigint);
DROP FUNCTION public.journal_e2e_indicator_mutation();
DROP FUNCTION public.journal_e2e_suspicious_mutation();
DROP FUNCTION public.e2e_begin_indicator_mutation(uuid, integer);
DROP FUNCTION public.e2e_jsonb_merge_missing(jsonb, jsonb);
DROP FUNCTION public.invalidate_e2e_recovery_caches();

CREATE OR REPLACE FUNCTION public.complete_e2e_run_recovery(
    requested_run_id uuid,
    requested_actor_id integer
) RETURNS void
LANGUAGE plpgsql
AS $$
BEGIN
    PERFORM pg_advisory_xact_lock(4995147045613917516);
    IF EXISTS (
        SELECT 1 FROM e2e_test_run_leases WHERE run_id = requested_run_id
    ) OR EXISTS (
        SELECT 1 FROM e2e_test_sessions WHERE run_id = requested_run_id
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
        RAISE EXCEPTION 'e2e recovery left owned export state';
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

DROP TABLE partnerships.joint_bidders_event_arity_backfill_report;
DROP TABLE public.e2e_indicator_rollback_journal;
DROP TABLE public.e2e_suspicious_rollback_journal;
DROP TABLE public.indicator_events;
DROP TABLE public.indicator_feedback;
DROP TABLE public.indicator_weight_history;
DROP TABLE public.suspicious_contract_verdict_history;
DROP TABLE public.suspicious_contract_verdicts;
DROP TABLE public.job_failures;
DROP EXTENSION IF EXISTS pg_cron;
DROP TABLE partnerships.joint_bidders_2_workflow;
DROP TABLE partnerships.joint_bidders_3_workflow;

ALTER TABLE public.e2e_test_credentials DROP COLUMN password_hash;
ALTER TABLE public.indicator_weights
    DROP COLUMN previous_learned_weight,
    DROP COLUMN feedback_count,
    DROP COLUMN phase;

DROP INDEX indicators.idx_accelerated_payments_assigned_tasks;
DROP INDEX indicators.idx_accelerated_payments_region_year_status;
DROP INDEX indicators.idx_accelerated_payments_year_status;
DROP INDEX indicators.idx_accelerated_payments_year_status_region;
DROP INDEX indicators.idx_anomalous_prices_assigned_tasks;
DROP INDEX indicators.idx_anomalous_prices_region_year_status;
DROP INDEX indicators.idx_anomalous_prices_year_status;
DROP INDEX indicators.idx_anomalous_prices_year_status_deviation_desc;
DROP INDEX indicators.idx_anomalous_prices_year_status_region;
DROP INDEX indicators.idx_contract_fragmentation_assigned_tasks;
DROP INDEX indicators.idx_contract_fragmentation_region_year_status;
DROP INDEX indicators.idx_contract_fragmentation_year_status;
DROP INDEX indicators.idx_contract_fragmentation_year_status_region;
DROP INDEX indicators.idx_contract_sum_increase_assigned_tasks;
DROP INDEX indicators.idx_contract_sum_increase_region_year_status;
DROP INDEX indicators.idx_contract_sum_increase_year_status;
DROP INDEX indicators.idx_contract_sum_increase_year_status_region;
DROP INDEX indicators.idx_duplicate_plan_costs_region_year_status;
DROP INDEX indicators.idx_duplicate_plan_costs_year_status;
DROP INDEX indicators.idx_minimal_dumping_assigned_tasks;
DROP INDEX indicators.idx_minimal_dumping_region_year_status;
DROP INDEX indicators.idx_minimal_dumping_year_status;
DROP INDEX indicators.idx_minimal_dumping_year_status_region;
DROP INDEX indicators.idx_seasonal_year_end_spike_region_year_status;
DROP INDEX indicators.idx_seasonal_year_end_spike_year_status;
DROP INDEX indicators.idx_super_dumping_assigned_tasks;
DROP INDEX indicators.idx_super_dumping_region_year_status;
DROP INDEX indicators.idx_super_dumping_year_status;
DROP INDEX indicators.idx_super_dumping_year_status_region;
DROP INDEX indicators.idx_unit_quantity_anomalies_region_year_status;
DROP INDEX indicators.idx_unit_quantity_anomalies_year_status;
DROP INDEX partnerships.idx_joint_bidders_4_years_region_year_status;
DROP INDEX partnerships.idx_joint_bidders_4_years_year_status;
DROP INDEX partnerships.idx_partnership_intensity_years_assigned_tasks;
DROP INDEX partnerships.idx_partnership_intensity_years_region_year_status;
DROP INDEX partnerships.idx_partnership_intensity_years_year_status;

ALTER TABLE indicators.accelerated_payments
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.anomalous_prices
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.contract_fragmentation
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to,
    DROP COLUMN assigned_at;
ALTER TABLE indicators.contract_sum_increase
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.duplicate_plan_costs
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.minimal_dumping
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.seasonal_year_end_spike
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.super_dumping
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE indicators.unit_quantity_anomalies
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE partnerships.joint_bidders_4_years
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;
ALTER TABLE partnerships.partnership_intensity_years
    DROP COLUMN status,
    DROP COLUMN reason,
    DROP COLUMN assigned_to;

CREATE INDEX idx_accelerated_payments_year_region
    ON indicators.accelerated_payments (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_anomalous_prices_year_region
    ON indicators.anomalous_prices (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_anomalous_prices_year_deviation_desc
    ON indicators.anomalous_prices (
        year,
        (CASE compared_to_source
            WHEN 'goszakup' THEN goszakup_deviation_pct
            WHEN 'enstru' THEN enstru_deviation_pct
            ELSE COALESCE(goszakup_deviation_pct, enstru_deviation_pct)
        END) DESC NULLS LAST,
        id
    ) WHERE hidden = false;
CREATE INDEX idx_contract_fragmentation_year_region
    ON indicators.contract_fragmentation (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_contract_sum_increase_year_region
    ON indicators.contract_sum_increase (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_duplicate_plan_costs_year_region
    ON indicators.duplicate_plan_costs (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_minimal_dumping_year_region
    ON indicators.minimal_dumping (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_seasonal_year_end_spike_year_region
    ON indicators.seasonal_year_end_spike (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_super_dumping_year_region
    ON indicators.super_dumping (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_unit_quantity_anomalies_year_region
    ON indicators.unit_quantity_anomalies (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_joint_bidders_4_years_year_region
    ON partnerships.joint_bidders_4_years (year, region_id, id) WHERE hidden = false;
CREATE INDEX idx_partnership_intensity_years_year_region
    ON partnerships.partnership_intensity_years (year, region_id, id) WHERE hidden = false;

CREATE VIEW partnerships.joint_bidders_2_active AS
SELECT
    live.id,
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
    false AS hidden,
    identity.created_at,
    live.updated_at
FROM partnerships.joint_bidders_2_years live
JOIN partnerships.joint_bidders_2_identity identity ON identity.id = live.id
WHERE EXISTS (
    SELECT 1
    FROM partnerships.joint_bidders_recalculation_request request
    WHERE request.singleton
      AND (
          (request.active_serving_generation = 0 AND live.generation = 0)
          OR (
              request.active_serving_generation > 0
              AND (
                  (live.generation = request.active_serving_generation
                   AND live.year BETWEEN 2016 AND request.active_serving_through_year)
                  OR (live.generation = 0
                      AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)
              )
          )
      )
);

CREATE VIEW partnerships.joint_bidders_3_active AS
SELECT
    live.id,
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
    false AS hidden,
    identity.created_at,
    live.updated_at
FROM partnerships.joint_bidders_3_years live
JOIN partnerships.joint_bidders_3_identity identity ON identity.id = live.id
WHERE EXISTS (
    SELECT 1
    FROM partnerships.joint_bidders_recalculation_request request
    WHERE request.singleton
      AND (
          (request.active_serving_generation = 0 AND live.generation = 0)
          OR (
              request.active_serving_generation > 0
              AND (
                  (live.generation = request.active_serving_generation
                   AND live.year BETWEEN 2016 AND request.active_serving_through_year)
                  OR (live.generation = 0
                      AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)
              )
          )
      )
);
-- +goose StatementEnd

-- +goose Down
-- Analyst workflow data is restored only from the verified protected archive and database backup.
SELECT 1;
