-- +goose Up

ALTER TABLE partnerships.joint_bidders_recalculation_request ADD COLUMN capacity_attested_at TIMESTAMPTZ;

UPDATE partnerships.joint_bidders_recalculation_runs
SET status='aborted',failure_reason='superseded by stable workflow and bounded selectors 20260723010000',
    retained_until=NOW()+INTERVAL '7 days',updated_at=NOW()
WHERE status='building';
UPDATE partnerships.joint_bidders_recalculation_request request
SET requested_generation=GREATEST(request.requested_generation,
      COALESCE((SELECT MAX(generation)+1 FROM partnerships.joint_bidders_recalculation_runs),1)),
    request_reason='stable workflow and bounded selector upgrade; capacity attestation required',requested_at=NOW(),capacity_attested_at=NULL
WHERE request.singleton;

ALTER TABLE partnerships.joint_bidders_2_identity
    ADD COLUMN IF NOT EXISTS last_region_id INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ;
ALTER TABLE partnerships.joint_bidders_3_identity
    ADD COLUMN IF NOT EXISTS last_region_id INTEGER NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS created_at TIMESTAMPTZ;
UPDATE partnerships.joint_bidders_2_identity identity
SET last_region_id=active.region_id
FROM partnerships.joint_bidders_2_active active WHERE active.id=identity.id;
UPDATE partnerships.joint_bidders_3_identity identity
SET last_region_id=active.region_id
FROM partnerships.joint_bidders_3_active active WHERE active.id=identity.id;
UPDATE partnerships.joint_bidders_2_identity identity
SET created_at=source.created_at
FROM (SELECT id,MIN(created_at) created_at FROM partnerships.joint_bidders_2_years GROUP BY id) source
WHERE source.id=identity.id;
UPDATE partnerships.joint_bidders_3_identity identity
SET created_at=source.created_at
FROM (SELECT id,MIN(created_at) created_at FROM partnerships.joint_bidders_3_years GROUP BY id) source
WHERE source.id=identity.id;
UPDATE partnerships.joint_bidders_2_identity SET created_at=NOW() WHERE created_at IS NULL;
UPDATE partnerships.joint_bidders_3_identity SET created_at=NOW() WHERE created_at IS NULL;
ALTER TABLE partnerships.joint_bidders_2_identity ALTER COLUMN created_at SET DEFAULT NOW(),ALTER COLUMN created_at SET NOT NULL;
ALTER TABLE partnerships.joint_bidders_3_identity ALTER COLUMN created_at SET DEFAULT NOW(),ALTER COLUMN created_at SET NOT NULL;

ALTER TABLE indicator_events ADD COLUMN joint_bidder_arity SMALLINT;
CREATE TABLE partnerships.joint_bidders_event_arity_backfill_report (
    event_id BIGINT PRIMARY KEY REFERENCES indicator_events(id) ON DELETE RESTRICT,
    resolved_arity SMALLINT CHECK(resolved_arity IN(2,3)),
    resolution TEXT NOT NULL CHECK(resolution IN('pair','triple','ambiguous','missing')),
    reported_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CHECK((resolution='pair' AND resolved_arity=2) OR (resolution='triple' AND resolved_arity=3) OR
          (resolution IN('ambiguous','missing') AND resolved_arity IS NULL))
);
INSERT INTO partnerships.joint_bidders_event_arity_backfill_report(event_id,resolved_arity,resolution)
SELECT event.id,
 CASE WHEN pair.id IS NOT NULL AND triple.id IS NULL THEN 2 WHEN pair.id IS NULL AND triple.id IS NOT NULL THEN 3 END,
 CASE WHEN pair.id IS NOT NULL AND triple.id IS NULL THEN 'pair'
      WHEN pair.id IS NULL AND triple.id IS NOT NULL THEN 'triple'
      WHEN pair.id IS NOT NULL AND triple.id IS NOT NULL THEN 'ambiguous' ELSE 'missing' END
FROM indicator_events event
LEFT JOIN partnerships.joint_bidders_2_identity pair ON pair.id=event.indicator_id
LEFT JOIN partnerships.joint_bidders_3_identity triple ON triple.id=event.indicator_id
WHERE event.indicator=7;
UPDATE indicator_events event SET joint_bidder_arity=report.resolved_arity
FROM partnerships.joint_bidders_event_arity_backfill_report report
WHERE report.event_id=event.id AND report.resolved_arity IS NOT NULL;
-- +goose StatementBegin
DO $$
DECLARE
    ambiguous_count BIGINT;
    missing_count BIGINT;
    active_journal_count BIGINT;
BEGIN
    SELECT COUNT(*) FILTER (WHERE resolution='ambiguous'),COUNT(*) FILTER (WHERE resolution='missing')
    INTO ambiguous_count,missing_count
    FROM partnerships.joint_bidders_event_arity_backfill_report;
    SELECT COUNT(*) INTO active_journal_count FROM e2e_indicator_rollback_journal WHERE indicator=7;
    IF ambiguous_count>0 OR missing_count>0 OR active_journal_count>0 THEN
        RAISE EXCEPTION 'joint-bidder identity migration rejected: ambiguous=%, missing=%, active_e2e_journals=%',ambiguous_count,missing_count,active_journal_count;
    END IF;
END;
$$;
-- +goose StatementEnd
ALTER TABLE indicator_events ADD CONSTRAINT indicator_events_joint_bidder_arity_check CHECK(
 (indicator=7 AND joint_bidder_arity IN(2,3)) OR
 (indicator<>7 AND joint_bidder_arity IS NULL)
);
CREATE INDEX indicator_events_joint_bidder_identity_idx
 ON indicator_events(indicator,joint_bidder_arity,indicator_id,id DESC);

CREATE TABLE partnerships.joint_bidders_2_workflow (
    id BIGINT PRIMARY KEY REFERENCES partnerships.joint_bidders_2_identity(id) ON DELETE RESTRICT,
    status INTEGER NOT NULL DEFAULT 1,reason TEXT,assigned_to TEXT,hidden BOOLEAN NOT NULL DEFAULT false,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE TABLE partnerships.joint_bidders_3_workflow (
    id BIGINT PRIMARY KEY REFERENCES partnerships.joint_bidders_3_identity(id) ON DELETE RESTRICT,
    status INTEGER NOT NULL DEFAULT 1,reason TEXT,assigned_to TEXT,hidden BOOLEAN NOT NULL DEFAULT false,
    updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION journal_e2e_indicator_mutation()
RETURNS TRIGGER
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION rollback_e2e_indicator_entity(
    requested_run_id UUID,
    requested_relation REGCLASS,
    requested_entity_id BIGINT
)
RETURNS VOID
LANGUAGE plpgsql
AS $$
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
$$;
-- +goose StatementEnd

DROP TRIGGER joint_bidders_pair_e2e_journal ON partnerships.joint_bidders_2_years;
DROP TRIGGER joint_bidders_triple_e2e_journal ON partnerships.joint_bidders_3_years;
CREATE TRIGGER joint_bidders_pair_e2e_journal
BEFORE UPDATE ON partnerships.joint_bidders_2_workflow
FOR EACH ROW EXECUTE FUNCTION journal_e2e_indicator_mutation();
CREATE TRIGGER joint_bidders_triple_e2e_journal
BEFORE UPDATE ON partnerships.joint_bidders_3_workflow
FOR EACH ROW EXECUTE FUNCTION journal_e2e_indicator_mutation();
INSERT INTO partnerships.joint_bidders_2_workflow(id,status,reason,assigned_to,hidden,updated_at)
SELECT identity.id,COALESCE(active.status,1),active.reason,active.assigned_to,COALESCE(active.hidden,false),COALESCE(active.updated_at,NOW())
FROM partnerships.joint_bidders_2_identity identity LEFT JOIN partnerships.joint_bidders_2_active active ON active.id=identity.id;
INSERT INTO partnerships.joint_bidders_3_workflow(id,status,reason,assigned_to,hidden,updated_at)
SELECT identity.id,COALESCE(active.status,1),active.reason,active.assigned_to,COALESCE(active.hidden,false),COALESCE(active.updated_at,NOW())
FROM partnerships.joint_bidders_3_identity identity LEFT JOIN partnerships.joint_bidders_3_active active ON active.id=identity.id;

DROP VIEW partnerships.joint_bidders_2_active;
DROP VIEW partnerships.joint_bidders_3_active;
ALTER TABLE partnerships.joint_bidders_2_years DROP COLUMN status,DROP COLUMN reason,DROP COLUMN assigned_to,DROP COLUMN hidden;
ALTER TABLE partnerships.joint_bidders_3_years DROP COLUMN status,DROP COLUMN reason,DROP COLUMN assigned_to,DROP COLUMN hidden;

CREATE VIEW partnerships.joint_bidders_2_active AS
SELECT live.id,live.generation,live.participant_bin_1,live.participant_bin_2,live.year,live.month,
 live.joint_tender_count,live.participant_1_total,live.participant_2_total,
 live.participant_1_percentage,live.participant_2_percentage,live.max_percentage,live.region_id,
 workflow.status,workflow.reason,workflow.assigned_to,workflow.hidden,identity.created_at,
 GREATEST(live.updated_at,workflow.updated_at) AS updated_at
FROM partnerships.joint_bidders_2_years live
JOIN partnerships.joint_bidders_2_identity identity ON identity.id=live.id
JOIN partnerships.joint_bidders_2_workflow workflow ON workflow.id=identity.id
WHERE EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_request request WHERE request.singleton AND
 ((request.active_serving_generation=0 AND live.generation=0) OR
  (request.active_serving_generation>0 AND
   ((live.generation=request.active_serving_generation AND live.year BETWEEN 2016 AND request.active_serving_through_year) OR
    (live.generation=0 AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)))));
CREATE VIEW partnerships.joint_bidders_3_active AS
SELECT live.id,live.generation,live.participant_bin_1,live.participant_bin_2,live.participant_bin_3,live.year,live.month,
 live.joint_tender_count,live.participant_1_total,live.participant_2_total,live.participant_3_total,
 live.participant_1_percentage,live.participant_2_percentage,live.participant_3_percentage,live.max_percentage,live.region_id,
 workflow.status,workflow.reason,workflow.assigned_to,workflow.hidden,identity.created_at,
 GREATEST(live.updated_at,workflow.updated_at) AS updated_at
FROM partnerships.joint_bidders_3_years live
JOIN partnerships.joint_bidders_3_identity identity ON identity.id=live.id
JOIN partnerships.joint_bidders_3_workflow workflow ON workflow.id=identity.id
WHERE EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_request request WHERE request.singleton AND
 ((request.active_serving_generation=0 AND live.generation=0) OR
  (request.active_serving_generation>0 AND
   ((live.generation=request.active_serving_generation AND live.year BETWEEN 2016 AND request.active_serving_through_year) OR
    (live.generation=0 AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)))));

CREATE INDEX joint_bidders_snapshot_tender_supplier_idx
 ON partnerships.joint_bidders_tender_membership_snapshot(run_id,year,month,trd_buy_id,supplier_bin);

ALTER TABLE partnerships.joint_bidders_pair_packets RENAME TO joint_bidders_pair_packets_20260722230000;
ALTER TABLE partnerships.joint_bidders_pair_edges RENAME TO joint_bidders_pair_edges_20260722230000;
ALTER TABLE partnerships.joint_bidders_triple_packets RENAME TO joint_bidders_triple_packets_20260722230000;

CREATE VIEW partnerships.joint_bidders_pair_packets AS
 SELECT * FROM partnerships.joint_bidders_pair_packets_20260722230000 OFFSET 0;
CREATE VIEW partnerships.joint_bidders_pair_edges AS
 SELECT * FROM partnerships.joint_bidders_pair_edges_20260722230000 OFFSET 0;
CREATE VIEW partnerships.joint_bidders_triple_packets AS
 SELECT * FROM partnerships.joint_bidders_triple_packets_20260722230000 OFFSET 0;

CREATE TABLE partnerships.joint_bidders_pair_packets_20260723010000 (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL CHECK(year>=2016),month INTEGER NOT NULL CHECK(month BETWEEN 0 AND 12),packet_number BIGINT NOT NULL CHECK(packet_number>0),trd_buy_id BIGINT NOT NULL,
 member_count INTEGER NOT NULL CHECK(member_count BETWEEN 1 AND 200),input_row_count BIGINT NOT NULL CHECK(input_row_count=member_count),
 candidate_count BIGINT NOT NULL CHECK(candidate_count BETWEEN 0 AND 19900),candidate_checksum BIGINT NOT NULL,
 output_row_count BIGINT NOT NULL CHECK(output_row_count BETWEEN 0 AND 100000 AND output_row_count<=candidate_count*2),output_checksum BIGINT NOT NULL,
 completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),PRIMARY KEY(run_id,year,month,trd_buy_id)
);
CREATE TABLE partnerships.joint_bidders_pair_aggregates (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,scope SMALLINT NOT NULL CHECK(scope IN(2,3)),
 participant_bin_1 TEXT NOT NULL,participant_bin_2 TEXT NOT NULL,joint_tender_count INTEGER NOT NULL CHECK(joint_tender_count>0),
 region_counts JSONB NOT NULL CHECK(jsonb_typeof(region_counts)='object'),
 PRIMARY KEY(run_id,year,month,scope,participant_bin_1,participant_bin_2),CHECK(participant_bin_1<participant_bin_2)
);
CREATE TABLE partnerships.joint_bidders_supplier_totals (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,scope SMALLINT NOT NULL CHECK(scope IN(2,3)),supplier_bin TEXT NOT NULL,
 total_tenders INTEGER NOT NULL CHECK(total_tenders>0),PRIMARY KEY(run_id,year,month,scope,supplier_bin)
);
CREATE TABLE partnerships.joint_bidders_pair_finalize (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,pair_row_count BIGINT NOT NULL,pair_checksum BIGINT NOT NULL,
 anchor_row_count BIGINT NOT NULL,anchor_checksum BIGINT NOT NULL,
 packet_candidate_count BIGINT NOT NULL,packet_candidate_checksum BIGINT NOT NULL,
 packet_output_row_count BIGINT NOT NULL,packet_output_checksum BIGINT NOT NULL,
 completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(run_id,year,month)
);
CREATE TABLE partnerships.joint_bidders_pair_finalize_progress (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,scope SMALLINT NOT NULL DEFAULT 2 CHECK(scope IN(2,3,4)),
 last_bin_1 TEXT,last_bin_2 TEXT,packet_count BIGINT NOT NULL DEFAULT 0,
 pair_row_count BIGINT NOT NULL DEFAULT 0,pair_checksum BIGINT NOT NULL DEFAULT 0,
 anchor_row_count BIGINT NOT NULL DEFAULT 0,anchor_checksum BIGINT NOT NULL DEFAULT 0,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),PRIMARY KEY(run_id,year,month)
);
CREATE TABLE partnerships.joint_bidders_pair_finalize_batches (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,packet_number BIGINT NOT NULL,
 scope SMALLINT NOT NULL CHECK(scope IN(2,3)),aggregate_key_count BIGINT NOT NULL CHECK(aggregate_key_count BETWEEN 1 AND 25000),
 output_key_count BIGINT NOT NULL CHECK(output_key_count BETWEEN 0 AND 50000),
 pair_row_count BIGINT NOT NULL,pair_checksum BIGINT NOT NULL,anchor_row_count BIGINT NOT NULL,anchor_checksum BIGINT NOT NULL,
 last_bin_1 TEXT NOT NULL,last_bin_2 TEXT NOT NULL,completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(run_id,year,month,packet_number),UNIQUE(run_id,year,month,scope,last_bin_1,last_bin_2),
 CHECK(aggregate_key_count+output_key_count<=50000)
);

CREATE TABLE partnerships.joint_bidders_triple_batch_progress (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,last_anchor_bin TEXT,current_anchor_bin TEXT,last_neighbor_1 TEXT,last_neighbor_2 TEXT,
 packet_count BIGINT NOT NULL DEFAULT 0,candidate_count BIGINT NOT NULL DEFAULT 0,candidate_checksum BIGINT NOT NULL DEFAULT 0,
 output_row_count BIGINT NOT NULL DEFAULT 0,output_checksum BIGINT NOT NULL DEFAULT 0,completed BOOLEAN NOT NULL DEFAULT false,
 updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),PRIMARY KEY(run_id,year,month)
);
CREATE TABLE partnerships.joint_bidders_triple_partial (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,anchor_bin TEXT NOT NULL,neighbor_1 TEXT NOT NULL,neighbor_2 TEXT NOT NULL,
 bin_1 TEXT NOT NULL,bin_2 TEXT NOT NULL,bin_3 TEXT NOT NULL,driver_bin TEXT NOT NULL,last_tender_id BIGINT NOT NULL,
 scanned_rows BIGINT NOT NULL,joint_tender_count BIGINT NOT NULL,region_counts JSONB NOT NULL,
 PRIMARY KEY(run_id,year,month)
);
CREATE TABLE partnerships.joint_bidders_triple_packets_20260723010000 (
 run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
 year INTEGER NOT NULL,month INTEGER NOT NULL,packet_number BIGINT NOT NULL,anchor_bin TEXT NOT NULL,
 first_neighbor_1 TEXT NOT NULL,first_neighbor_2 TEXT NOT NULL,last_neighbor_1 TEXT NOT NULL,last_neighbor_2 TEXT NOT NULL,
 subrange_last_tender_id BIGINT,candidate_count BIGINT NOT NULL CHECK(candidate_count BETWEEN 0 AND 50000),
 input_row_count BIGINT NOT NULL CHECK(input_row_count BETWEEN 0 AND 50000),candidate_checksum BIGINT NOT NULL,
 output_row_count BIGINT NOT NULL CHECK(output_row_count>=0),output_checksum BIGINT NOT NULL,
 publication_validated BOOLEAN NOT NULL DEFAULT false,completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
 PRIMARY KEY(run_id,year,month,packet_number)
);
CREATE INDEX joint_bidders_triple_packets_20260723010000_pending_validation_idx_20260723010000
 ON partnerships.joint_bidders_triple_packets_20260723010000(run_id,year,month,packet_number) WHERE NOT publication_validated;

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.abort_joint_bidders_recalculation(target_run_id BIGINT,abort_reason TEXT)
RETURNS BOOLEAN LANGUAGE plpgsql AS $$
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.attest_joint_bidders_capacity() RETURNS BOOLEAN LANGUAGE plpgsql AS $$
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
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.joint_bidders_merge_counts(left_value JSONB,right_value JSONB)
RETURNS JSONB LANGUAGE sql IMMUTABLE PARALLEL SAFE AS $$
 SELECT COALESCE(jsonb_object_agg(key,total),'{}'::jsonb) FROM (
  SELECT key,SUM(value::bigint) total FROM (
   SELECT key,value FROM jsonb_each_text(COALESCE(left_value,'{}'::jsonb))
   UNION ALL SELECT key,value FROM jsonb_each_text(COALESCE(right_value,'{}'::jsonb))
  ) values_to_merge GROUP BY key
 ) merged
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.guard_joint_bidders_staging_mutation() RETURNS TRIGGER LANGUAGE plpgsql AS $$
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
-- +goose StatementEnd

CREATE TRIGGER joint_bidders_pair_packet_immutable_trigger_20260723010000 BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_packets_20260723010000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_aggregate_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_aggregates FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_supplier_total_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_supplier_totals FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_finalize_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_finalize FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_finalize_progress_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_finalize_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_finalize_batch_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_finalize_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_packet_immutable_trigger_20260723010000 BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_packets_20260723010000 FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_progress_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_batch_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_partial_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_partial FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

-- +goose StatementBegin
DO $$ BEGIN
 IF to_regclass('partnerships.joint_bidders_2_workflow') IS NULL OR to_regclass('partnerships.joint_bidders_pair_aggregates') IS NULL
 OR to_regclass('partnerships.joint_bidders_triple_batch_progress') IS NULL THEN RAISE EXCEPTION 'joint bidder architectural correction catalog is incomplete';END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
SELECT 1;
