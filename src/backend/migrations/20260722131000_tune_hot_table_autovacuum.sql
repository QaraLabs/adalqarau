-- +goose Up

ALTER TABLE partnerships.partnership_intensity_years SET (
    autovacuum_vacuum_scale_factor = 0.005,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE indicators.anomalous_prices SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE partnerships.joint_bidders_2_years SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE partnerships.joint_bidders_3_years SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE public.company SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE public.contract_plans SET (
    autovacuum_vacuum_scale_factor = 0.02,
    autovacuum_analyze_scale_factor = 0.01
);

ALTER TABLE public.contracts SET (
    autovacuum_vacuum_scale_factor = 0.02,
    autovacuum_analyze_scale_factor = 0.01
);

ALTER TABLE public.tender_participant_sync_queue SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.005
);

ALTER TABLE public.analytics_company_indicator_counts SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.01
);

ALTER TABLE public.analytics_company_indicator_yearly_counts SET (
    autovacuum_vacuum_scale_factor = 0.01,
    autovacuum_analyze_scale_factor = 0.01
);

-- +goose StatementBegin
DO $$
DECLARE
    expected record;
BEGIN
    FOR expected IN
        SELECT *
        FROM (VALUES
            ('partnerships.partnership_intensity_years'::regclass, '0.005'::text, '0.005'::text),
            ('indicators.anomalous_prices'::regclass, '0.01'::text, '0.005'::text),
            ('partnerships.joint_bidders_2_years'::regclass, '0.01'::text, '0.005'::text),
            ('partnerships.joint_bidders_3_years'::regclass, '0.01'::text, '0.005'::text),
            ('public.company'::regclass, '0.01'::text, '0.005'::text),
            ('public.contract_plans'::regclass, '0.02'::text, '0.01'::text),
            ('public.contracts'::regclass, '0.02'::text, '0.01'::text),
            ('public.tender_participant_sync_queue'::regclass, '0.01'::text, '0.005'::text),
            ('public.analytics_company_indicator_counts'::regclass, '0.01'::text, '0.01'::text),
            ('public.analytics_company_indicator_yearly_counts'::regclass, '0.01'::text, '0.01'::text)
        ) AS settings(table_oid, vacuum_scale_factor, analyze_scale_factor)
    LOOP
        IF NOT EXISTS (
            SELECT 1
            FROM pg_catalog.pg_class table_catalog
            WHERE table_catalog.oid = expected.table_oid
              AND table_catalog.relkind IN ('r', 'p')
              AND table_catalog.reloptions @> ARRAY[
                  'autovacuum_vacuum_scale_factor=' || expected.vacuum_scale_factor,
                  'autovacuum_analyze_scale_factor=' || expected.analyze_scale_factor
              ]
        ) THEN
            RAISE EXCEPTION '% does not have the expected autovacuum/analyze settings', expected.table_oid;
        END IF;
    END LOOP;
END
$$;
-- +goose StatementEnd

-- +goose Down

-- These storage parameters are compatible with earlier application versions and
-- remain in place during application rollback. Forward migrations repair drift.
SELECT 1;
