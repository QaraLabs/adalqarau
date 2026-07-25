BEGIN;

SELECT pg_advisory_xact_lock(4097083626);
LOCK TABLE public.goose_db_version IN ACCESS EXCLUSIVE MODE;

DO $$
DECLARE
    applied_versions BIGINT[];
BEGIN
    SELECT array_agg(version_id ORDER BY version_id)
    INTO applied_versions
    FROM public.goose_db_version
    WHERE is_applied;

    IF EXISTS (
        SELECT 1 FROM public.goose_db_version WHERE NOT is_applied
    ) OR applied_versions IS DISTINCT FROM ARRAY[
        0,
        20260625000000, 20260626000000,
        20260627000000, 20260627001000, 20260627002000, 20260627003000,
        20260627004000, 20260627005000, 20260627006000, 20260627007000,
        20260627008000, 20260627009000, 20260629090000, 20260630160000,
        20260708090000, 20260713170000,
        20260715120000, 20260715120001, 20260715130000,
        20260715140000, 20260715140001,
        20260716130000, 20260716130001, 20260716130002, 20260716130400,
        20260716130500, 20260716131000, 20260716150000, 20260716151000,
        20260716152000,
        20260722100000, 20260722110000, 20260722120000, 20260722130000,
        20260722131000, 20260722140000, 20260722141000, 20260722230000,
        20260723010000, 20260723120000
    ]::BIGINT[] THEN
        RAISE EXCEPTION 'refusing Goose history compaction: applied version set differs from the reviewed legacy head';
    END IF;

    IF (
        SELECT count(*)
        FROM public.goose_db_version
        WHERE is_applied AND version_id = 20260723120000
    ) <> 1 THEN
        RAISE EXCEPTION 'refusing Goose history compaction: expected exactly one applied baseline head';
    END IF;
END
$$;

DELETE FROM public.goose_db_version
WHERE NOT (is_applied AND version_id = 20260723120000);

DO $$
BEGIN
    IF (
        SELECT count(*) = 1
           AND min(version_id) = 20260723120000
           AND bool_and(is_applied)
        FROM public.goose_db_version
    ) IS NOT TRUE THEN
        RAISE EXCEPTION 'Goose history compaction postcondition failed';
    END IF;
END
$$;

COMMIT;
