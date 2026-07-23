-- +goose Up

ALTER TABLE partnerships.joint_bidders_recalculation_request
    ADD COLUMN IF NOT EXISTS active_serving_generation BIGINT NOT NULL DEFAULT 0,
    ADD COLUMN IF NOT EXISTS active_serving_through_year INTEGER NOT NULL DEFAULT 2015,
    ADD COLUMN IF NOT EXISTS packet_temp_capacity_bytes BIGINT,
    ADD COLUMN IF NOT EXISTS packet_wal_capacity_bytes BIGINT,
    ADD COLUMN IF NOT EXISTS packet_input_row_limit BIGINT NOT NULL DEFAULT 50000,
    ADD COLUMN IF NOT EXISTS packet_temp_bytes_per_input_row BIGINT NOT NULL DEFAULT 2048,
    ADD COLUMN IF NOT EXISTS packet_wal_bytes_per_output_row BIGINT NOT NULL DEFAULT 4096,
    ADD COLUMN IF NOT EXISTS packet_fixed_overhead_bytes BIGINT NOT NULL DEFAULT 67108864;
ALTER TABLE partnerships.joint_bidders_recalculation_runs
    ADD COLUMN IF NOT EXISTS publication_validated_at TIMESTAMPTZ;
ALTER TABLE partnerships.joint_bidders_2_years
    ADD COLUMN IF NOT EXISTS generation BIGINT NOT NULL DEFAULT 0;
ALTER TABLE partnerships.joint_bidders_3_years
    ADD COLUMN IF NOT EXISTS generation BIGINT NOT NULL DEFAULT 0;

UPDATE partnerships.joint_bidders_recalculation_runs
SET status='aborted',failure_reason='superseded by bounded packet layout 20260722230000',
    retained_until=NOW()+INTERVAL '7 days',updated_at=NOW()
WHERE status='building';
UPDATE partnerships.joint_bidders_recalculation_request request
SET requested_generation=GREATEST(request.requested_generation,
      COALESCE((SELECT MAX(generation)+1 FROM partnerships.joint_bidders_recalculation_runs),1)),
    request_reason='bounded packet layout upgrade',requested_at=NOW()
WHERE request.singleton;
INSERT INTO partnerships.joint_bidders_recalculation_runs(generation,target_threshold,through_year)
SELECT requested_generation,70,GREATEST(2016,EXTRACT(YEAR FROM CURRENT_DATE)::integer)
FROM partnerships.joint_bidders_recalculation_request WHERE singleton
ON CONFLICT(generation) DO NOTHING;

ALTER TABLE partnerships.joint_bidders_triple_packets
    RENAME TO joint_bidders_triple_packets_20260722100000;
ALTER TABLE partnerships.joint_bidders_triple_accumulator
    RENAME TO joint_bidders_triple_accumulator_20260722100000;

CREATE TABLE partnerships.joint_bidders_snapshot_packets (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK(year>=2016),
    month INTEGER NOT NULL CHECK(month BETWEEN 0 AND 12),
    packet_number BIGINT NOT NULL CHECK(packet_number>0),
    first_tender_id BIGINT NOT NULL,
    last_tender_id BIGINT NOT NULL CHECK(last_tender_id>=first_tender_id),
    tender_count INTEGER NOT NULL CHECK(tender_count BETWEEN 1 AND 500),
    input_row_count BIGINT NOT NULL CHECK(input_row_count BETWEEN 0 AND 20000),
    row_count BIGINT NOT NULL CHECK(row_count=input_row_count),
    byte_count BIGINT NOT NULL CHECK(byte_count>=0),
    checksum BIGINT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(run_id,year,month,packet_number),
    UNIQUE(run_id,year,month,last_tender_id)
);

CREATE TABLE partnerships.joint_bidders_pair_packets (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK(year>=2016),
    month INTEGER NOT NULL CHECK(month BETWEEN 0 AND 12),
    scope SMALLINT NOT NULL CHECK(scope IN(2,3)),
    trd_buy_id BIGINT NOT NULL,
    region_id INTEGER NOT NULL,
    candidate_start BIGINT NOT NULL CHECK(candidate_start>=0),
    candidate_end BIGINT NOT NULL CHECK(candidate_end>candidate_start),
    member_count INTEGER NOT NULL CHECK(member_count>=2),
    input_row_count BIGINT NOT NULL CHECK(input_row_count=member_count AND input_row_count<=50000),
    candidate_count BIGINT NOT NULL CHECK(candidate_count=candidate_end-candidate_start AND candidate_count<=50000),
    candidate_checksum BIGINT NOT NULL,
    output_row_count BIGINT NOT NULL CHECK(output_row_count>=0),
    output_checksum BIGINT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(run_id,year,month,scope,trd_buy_id,region_id,candidate_start),
    UNIQUE(run_id,year,month,scope,trd_buy_id,region_id,candidate_end)
);

CREATE TABLE partnerships.joint_bidders_pair_edges (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL,
    month INTEGER NOT NULL,
    scope SMALLINT NOT NULL CHECK(scope IN(2,3)),
    trd_buy_id BIGINT NOT NULL,
    region_id INTEGER NOT NULL,
    participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,
    PRIMARY KEY(run_id,year,month,scope,trd_buy_id,region_id,participant_bin_1,participant_bin_2),
    CHECK(participant_bin_1<participant_bin_2)
);
CREATE INDEX joint_bidders_pair_edges_stats_idx ON partnerships.joint_bidders_pair_edges
    (run_id,year,month,scope,participant_bin_1,participant_bin_2,trd_buy_id);

CREATE TABLE partnerships.joint_bidders_triple_anchor_edges (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK(year>=2016),month INTEGER NOT NULL CHECK(month BETWEEN 0 AND 12),
    anchor_bin TEXT NOT NULL,neighbor_bin TEXT NOT NULL,
    joint_tender_count INTEGER NOT NULL CHECK(joint_tender_count>=3),
    anchor_total INTEGER NOT NULL CHECK(anchor_total>=joint_tender_count),anchor_percentage NUMERIC NOT NULL,
    PRIMARY KEY(run_id,year,month,anchor_bin,neighbor_bin),CHECK(anchor_bin<>neighbor_bin)
);
CREATE TABLE partnerships.joint_bidders_triple_packets (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL CHECK(year>=2016),month INTEGER NOT NULL CHECK(month BETWEEN 0 AND 12),
    anchor_bin TEXT NOT NULL,candidate_start BIGINT NOT NULL CHECK(candidate_start>=0),
    candidate_end BIGINT NOT NULL CHECK(candidate_end>candidate_start),
    candidate_count BIGINT NOT NULL CHECK(candidate_count=candidate_end-candidate_start AND candidate_count<=50000),
    input_row_count BIGINT NOT NULL CHECK(input_row_count BETWEEN 0 AND 50000),
    candidate_checksum BIGINT NOT NULL,validated BOOLEAN NOT NULL DEFAULT false,
    publication_validated BOOLEAN NOT NULL DEFAULT false,
    output_row_count BIGINT NOT NULL CHECK(output_row_count>=0),output_checksum BIGINT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(run_id,year,month,anchor_bin,candidate_start),
    UNIQUE(run_id,year,month,anchor_bin,candidate_end)
);
CREATE INDEX joint_bidders_triple_packets_pending_validation_idx
    ON partnerships.joint_bidders_triple_packets(run_id,year,month,anchor_bin,candidate_start)
    WHERE NOT publication_validated;

CREATE TABLE partnerships.joint_bidders_publication_progress (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    combination_size SMALLINT NOT NULL CHECK(combination_size IN(2,3)),year INTEGER NOT NULL,month INTEGER NOT NULL,
    last_bin_1 TEXT,last_bin_2 TEXT,last_bin_3 TEXT,packet_count BIGINT NOT NULL DEFAULT 0,
    processed_key_count BIGINT NOT NULL DEFAULT 0,checksum BIGINT NOT NULL DEFAULT 0,
    completed BOOLEAN NOT NULL DEFAULT false,updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    PRIMARY KEY(run_id,combination_size,year,month)
);
CREATE INDEX joint_bidders_publication_pending_idx
    ON partnerships.joint_bidders_publication_progress(run_id,combination_size,year,month)
    WHERE NOT completed;
CREATE TABLE partnerships.joint_bidders_triple_finalize_batches (
    run_id BIGINT NOT NULL REFERENCES partnerships.joint_bidders_recalculation_runs(id) ON DELETE CASCADE,
    year INTEGER NOT NULL,month INTEGER NOT NULL,batch_number INTEGER NOT NULL CHECK(batch_number>0),
    row_count BIGINT NOT NULL CHECK(row_count BETWEEN 1 AND 50000),byte_count BIGINT NOT NULL CHECK(byte_count>=0),
    checksum BIGINT NOT NULL,last_bin_1 TEXT NOT NULL,last_bin_2 TEXT NOT NULL,last_bin_3 TEXT NOT NULL,
    completed_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),PRIMARY KEY(run_id,year,month,batch_number),
    UNIQUE(run_id,year,month,last_bin_1,last_bin_2,last_bin_3)
);

CREATE TABLE partnerships.joint_bidders_2_identity (
    id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,year INTEGER NOT NULL,month INTEGER NOT NULL,
    UNIQUE(participant_bin_1,participant_bin_2,year,month)
);
CREATE TABLE partnerships.joint_bidders_3_identity (
    id BIGINT GENERATED BY DEFAULT AS IDENTITY PRIMARY KEY,participant_bin_1 TEXT NOT NULL,
    participant_bin_2 TEXT NOT NULL,participant_bin_3 TEXT NOT NULL,year INTEGER NOT NULL,month INTEGER NOT NULL,
    UNIQUE(participant_bin_1,participant_bin_2,participant_bin_3,year,month)
);
INSERT INTO partnerships.joint_bidders_2_identity(id,participant_bin_1,participant_bin_2,year,month)
SELECT id,participant_bin_1,participant_bin_2,year,month FROM partnerships.joint_bidders_2_years
ON CONFLICT DO NOTHING;
INSERT INTO partnerships.joint_bidders_3_identity(id,participant_bin_1,participant_bin_2,participant_bin_3,year,month)
SELECT id,participant_bin_1,participant_bin_2,participant_bin_3,year,month FROM partnerships.joint_bidders_3_years
ON CONFLICT DO NOTHING;
SELECT setval(pg_get_serial_sequence('partnerships.joint_bidders_2_identity','id'),
  GREATEST(COALESCE((SELECT MAX(id) FROM partnerships.joint_bidders_2_identity),0),1),true);
SELECT setval(pg_get_serial_sequence('partnerships.joint_bidders_3_identity','id'),
  GREATEST(COALESCE((SELECT MAX(id) FROM partnerships.joint_bidders_3_identity),0),1),true);

-- +goose StatementBegin
DO $$ DECLARE constraint_record RECORD; BEGIN
 FOR constraint_record IN SELECT conrelid::regclass table_name,conname,contype
 FROM pg_constraint WHERE conrelid IN('partnerships.joint_bidders_2_years'::regclass,'partnerships.joint_bidders_3_years'::regclass)
 AND contype IN('p','u') LOOP EXECUTE format('ALTER TABLE %s DROP CONSTRAINT %I',constraint_record.table_name,constraint_record.conname); END LOOP;
END $$;
-- +goose StatementEnd
ALTER TABLE partnerships.joint_bidders_2_years ADD PRIMARY KEY(generation,id);
ALTER TABLE partnerships.joint_bidders_3_years ADD PRIMARY KEY(generation,id);
CREATE UNIQUE INDEX joint_bidders_2_generation_key_idx ON partnerships.joint_bidders_2_years
 (generation,participant_bin_1,participant_bin_2,year,month);
CREATE UNIQUE INDEX joint_bidders_3_generation_key_idx ON partnerships.joint_bidders_3_years
 (generation,participant_bin_1,participant_bin_2,participant_bin_3,year,month);
CREATE INDEX joint_bidders_2_generation_publication_idx ON partnerships.joint_bidders_2_years
 (generation,year,month,participant_bin_1,participant_bin_2);
CREATE INDEX joint_bidders_3_generation_publication_idx ON partnerships.joint_bidders_3_years
 (generation,year,month,participant_bin_1,participant_bin_2,participant_bin_3);

CREATE OR REPLACE VIEW partnerships.joint_bidders_2_active AS SELECT live.*
FROM partnerships.joint_bidders_2_years live WHERE EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_request request
WHERE request.singleton AND ((request.active_serving_generation=0 AND live.generation=0) OR
(request.active_serving_generation>0 AND ((live.generation=request.active_serving_generation AND live.year BETWEEN 2016 AND request.active_serving_through_year) OR
(live.generation=0 AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)))));
CREATE OR REPLACE VIEW partnerships.joint_bidders_3_active AS SELECT live.*
FROM partnerships.joint_bidders_3_years live WHERE EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_request request
WHERE request.singleton AND ((request.active_serving_generation=0 AND live.generation=0) OR
(request.active_serving_generation>0 AND ((live.generation=request.active_serving_generation AND live.year BETWEEN 2016 AND request.active_serving_through_year) OR
(live.generation=0 AND live.year NOT BETWEEN 2016 AND request.active_serving_through_year)))));

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.joint_bidders_unrank_pair(participant_count INTEGER,candidate_ordinal BIGINT)
RETURNS TABLE(member_1 INTEGER,member_2 INTEGER) LANGUAGE plpgsql IMMUTABLE STRICT PARALLEL SAFE AS $$
DECLARE total_candidates BIGINT;candidates_before BIGINT;low_value INTEGER;high_value INTEGER;middle_value INTEGER;
BEGIN total_candidates:=participant_count::bigint*(participant_count-1)/2;
 IF participant_count<2 OR candidate_ordinal<0 OR candidate_ordinal>=total_candidates THEN RETURN; END IF;
 low_value:=1;high_value:=participant_count-1;WHILE low_value<=high_value LOOP middle_value:=(low_value+high_value)/2;
 candidates_before:=total_candidates-(participant_count-middle_value+1)::bigint*(participant_count-middle_value)/2;
 IF candidates_before<=candidate_ordinal THEN member_1:=middle_value;low_value:=middle_value+1;ELSE high_value:=middle_value-1;END IF;END LOOP;
 candidates_before:=total_candidates-(participant_count-member_1+1)::bigint*(participant_count-member_1)/2;
 member_2:=member_1+1+(candidate_ordinal-candidates_before)::integer;RETURN NEXT;END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.abort_joint_bidders_recalculation(target_run_id BIGINT,abort_reason TEXT)
RETURNS BOOLEAN LANGUAGE plpgsql AS $$ DECLARE aborted_generation BIGINT;aborted_threshold NUMERIC;aborted_through_year INTEGER;replacement_generation BIGINT;replacement_id BIGINT;
BEGIN PERFORM pg_advisory_xact_lock(4724891851170);
 UPDATE partnerships.joint_bidders_recalculation_runs SET status='aborted',failure_reason=abort_reason,retained_until=NOW()+INTERVAL '7 days',updated_at=NOW()
 WHERE id=target_run_id AND status IN('building','failed') RETURNING generation,target_threshold,through_year INTO aborted_generation,aborted_threshold,aborted_through_year;
 IF aborted_generation IS NULL THEN RETURN false;END IF;
 UPDATE partnerships.joint_bidders_recalculation_request SET requested_generation=GREATEST(requested_generation+1,aborted_generation+1),
 request_reason='automatic replacement after abort: '||abort_reason,requested_at=NOW() WHERE singleton RETURNING requested_generation INTO replacement_generation;
 INSERT INTO partnerships.joint_bidders_recalculation_runs(generation,target_threshold,through_year)
 VALUES(replacement_generation,aborted_threshold,aborted_through_year) ON CONFLICT(generation) DO NOTHING RETURNING id INTO replacement_id;
 RETURN replacement_id IS NOT NULL;END $$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION partnerships.guard_joint_bidders_staging_mutation() RETURNS TRIGGER LANGUAGE plpgsql AS $$
DECLARE target_run_id BIGINT;target_year INTEGER;target_month INTEGER;run_status TEXT;combination SMALLINT;
BEGIN target_run_id:=CASE WHEN TG_OP='DELETE' THEN OLD.run_id ELSE NEW.run_id END;target_year:=CASE WHEN TG_OP='DELETE' THEN OLD.year ELSE NEW.year END;target_month:=CASE WHEN TG_OP='DELETE' THEN OLD.month ELSE NEW.month END;
 SELECT status INTO run_status FROM partnerships.joint_bidders_recalculation_runs WHERE id=target_run_id;
 IF run_status IS DISTINCT FROM 'building' THEN IF TG_OP='DELETE' AND run_status IS NULL THEN RETURN OLD;END IF;RAISE EXCEPTION 'joint bidder staging for terminal run % is immutable',target_run_id;END IF;
 IF TG_TABLE_NAME IN('joint_bidders_snapshot_packets','joint_bidders_pair_packets','joint_bidders_snapshot_batches','joint_bidders_recalculation_batches','joint_bidders_triple_finalize_batches') AND TG_OP IN('UPDATE','DELETE') THEN RAISE EXCEPTION 'joint bidder completed packet metadata is immutable';END IF;
 IF TG_TABLE_NAME='joint_bidders_tender_membership_snapshot' AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_snapshot_batches WHERE run_id=target_run_id AND year=target_year AND month=target_month) THEN RAISE EXCEPTION 'completed joint bidder snapshot batch is immutable';END IF;
 combination:=CASE TG_TABLE_NAME WHEN 'joint_bidders_2_shadow' THEN 2 WHEN 'joint_bidders_triple_anchor_edges' THEN 2 WHEN 'joint_bidders_pair_edges' THEN 2 WHEN 'joint_bidders_3_shadow' THEN 3 ELSE NULL END;
 IF combination IS NOT NULL AND EXISTS(SELECT 1 FROM partnerships.joint_bidders_recalculation_batches WHERE run_id=target_run_id AND combination_size=combination AND year=target_year AND month=target_month) THEN RAISE EXCEPTION 'completed joint bidder shadow batch is immutable';END IF;
 IF TG_TABLE_NAME='joint_bidders_triple_packets' THEN
   IF TG_OP='DELETE' OR (TG_OP='UPDATE' AND (OLD.publication_validated OR NOT NEW.publication_validated OR (OLD.run_id,OLD.year,OLD.month,OLD.anchor_bin,OLD.candidate_start,OLD.candidate_end,OLD.candidate_count,OLD.input_row_count,OLD.candidate_checksum,OLD.validated,OLD.output_row_count,OLD.output_checksum) IS DISTINCT FROM (NEW.run_id,NEW.year,NEW.month,NEW.anchor_bin,NEW.candidate_start,NEW.candidate_end,NEW.candidate_count,NEW.input_row_count,NEW.candidate_checksum,NEW.validated,NEW.output_row_count,NEW.output_checksum))) THEN RAISE EXCEPTION 'joint bidder packet metadata is immutable';END IF;
 END IF;
 IF TG_TABLE_NAME='joint_bidders_publication_progress' THEN IF current_setting('adalqarau.joint_bidders_internal_write',true) IS DISTINCT FROM target_run_id::text THEN RAISE EXCEPTION 'joint bidder publication progress requires controlled writer';END IF;
 IF TG_OP='INSERT' AND (NEW.packet_count<>0 OR NEW.processed_key_count<>0 OR NEW.checksum<>0 OR NEW.completed OR NEW.last_bin_1 IS NOT NULL OR NEW.last_bin_2 IS NOT NULL OR NEW.last_bin_3 IS NOT NULL) THEN RAISE EXCEPTION 'joint bidder publication progress must start empty';END IF;
 IF TG_OP='DELETE' OR (TG_OP='UPDATE' AND (OLD.completed OR NEW.packet_count<>OLD.packet_count+1 OR NEW.processed_key_count<OLD.processed_key_count OR NEW.processed_key_count>OLD.processed_key_count+5000 OR (OLD.packet_count>0 AND (NEW.last_bin_1,NEW.last_bin_2,COALESCE(NEW.last_bin_3,''))<=(OLD.last_bin_1,OLD.last_bin_2,COALESCE(OLD.last_bin_3,''))))) THEN RAISE EXCEPTION 'joint bidder publication progress transition is immutable';END IF;END IF;
 RETURN CASE WHEN TG_OP='DELETE' THEN OLD ELSE NEW END;END $$;
-- +goose StatementEnd

-- Old-layout triggers now point at renamed tables; remove them before installing current guards.
DROP TRIGGER IF EXISTS joint_bidders_snapshot_batch_immutable_trigger ON partnerships.joint_bidders_snapshot_batches;
DROP TRIGGER IF EXISTS joint_bidders_recalculation_batch_immutable_trigger ON partnerships.joint_bidders_recalculation_batches;
DROP TRIGGER IF EXISTS joint_bidders_snapshot_immutable_trigger ON partnerships.joint_bidders_tender_membership_snapshot;
DROP TRIGGER IF EXISTS joint_bidders_pair_shadow_immutable_trigger ON partnerships.joint_bidders_2_shadow;
DROP TRIGGER IF EXISTS joint_bidders_triple_shadow_immutable_trigger ON partnerships.joint_bidders_3_shadow;
CREATE TRIGGER joint_bidders_snapshot_batch_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_snapshot_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_recalculation_batch_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_recalculation_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_snapshot_packet_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_snapshot_packets FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_packet_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_packets FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_snapshot_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_tender_membership_snapshot FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_edge_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_pair_edges FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_pair_shadow_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_2_shadow FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_shadow_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_3_shadow FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_anchor_edge_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_anchor_edges FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_packet_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_packets FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_triple_finalize_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_triple_finalize_batches FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();
CREATE TRIGGER joint_bidders_publication_progress_immutable_trigger BEFORE INSERT OR UPDATE OR DELETE ON partnerships.joint_bidders_publication_progress FOR EACH ROW EXECUTE FUNCTION partnerships.guard_joint_bidders_staging_mutation();

-- +goose StatementBegin
DO $$ BEGIN
 IF to_regclass('partnerships.joint_bidders_snapshot_packets') IS NULL OR to_regclass('partnerships.joint_bidders_pair_packets') IS NULL OR to_regclass('partnerships.joint_bidders_2_identity') IS NULL THEN RAISE EXCEPTION 'joint bidder bounded upgrade catalog is incomplete';END IF;
 IF to_regprocedure('partnerships.abort_joint_bidders_recalculation(bigint,text)') IS NULL THEN RAISE EXCEPTION 'joint bidder abort replacement function is missing';END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
SELECT 1;
