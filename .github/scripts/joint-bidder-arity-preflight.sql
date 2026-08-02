BEGIN TRANSACTION READ ONLY;
SET LOCAL statement_timeout = '5min';

SELECT CASE
    WHEN pair_relation IS NULL OR triple_relation IS NULL THEN
        $failure$DO $body$ BEGIN
            RAISE EXCEPTION 'joint-bidder arity preflight cannot find a complete legacy or identity schema';
        END $body$;$failure$
    WHEN event_relation IS NULL AND journal_relation IS NULL THEN
        'SELECT 0::bigint AS pair_only, 0::bigint AS triple_only, 0::bigint AS ambiguous, 0::bigint AS missing, 0::bigint AS active_journals'
    WHEN event_relation IS NULL OR journal_relation IS NULL THEN
        $failure$DO $body$ BEGIN
            RAISE EXCEPTION 'joint-bidder arity preflight found an incomplete analyst workflow schema';
        END $body$;$failure$
    ELSE format($query$
        WITH joint_bidder_events AS MATERIALIZED (
            SELECT
                EXISTS(SELECT 1 FROM %s pair WHERE pair.id = event.indicator_id) AS has_pair,
                EXISTS(SELECT 1 FROM %s triple WHERE triple.id = event.indicator_id) AS has_triple
            FROM %s event
            WHERE event.indicator = 7
        )
        SELECT
            COUNT(*) FILTER (WHERE has_pair AND NOT has_triple) AS pair_only,
            COUNT(*) FILTER (WHERE NOT has_pair AND has_triple) AS triple_only,
            COUNT(*) FILTER (WHERE has_pair AND has_triple) AS ambiguous,
            COUNT(*) FILTER (WHERE NOT has_pair AND NOT has_triple) AS missing,
            (SELECT COUNT(*) FROM %s WHERE indicator = 7) AS active_journals
        FROM joint_bidder_events
    $query$, pair_relation, triple_relation, event_relation, journal_relation)
END
FROM (
    SELECT CASE
        WHEN to_regclass('partnerships.joint_bidders_2_identity') IS NOT NULL
         AND to_regclass('partnerships.joint_bidders_3_identity') IS NOT NULL
            THEN to_regclass('partnerships.joint_bidders_2_identity')::TEXT
        WHEN to_regclass('partnerships.joint_bidders_2_years') IS NOT NULL
         AND to_regclass('partnerships.joint_bidders_3_years') IS NOT NULL
            THEN to_regclass('partnerships.joint_bidders_2_years')::TEXT
    END AS pair_relation,
    CASE
        WHEN to_regclass('partnerships.joint_bidders_2_identity') IS NOT NULL
         AND to_regclass('partnerships.joint_bidders_3_identity') IS NOT NULL
            THEN to_regclass('partnerships.joint_bidders_3_identity')::TEXT
        WHEN to_regclass('partnerships.joint_bidders_2_years') IS NOT NULL
         AND to_regclass('partnerships.joint_bidders_3_years') IS NOT NULL
            THEN to_regclass('partnerships.joint_bidders_3_years')::TEXT
    END AS triple_relation,
    to_regclass('public.indicator_events')::TEXT AS event_relation,
    to_regclass('public.e2e_indicator_rollback_journal')::TEXT AS journal_relation
) relations
\gexec

COMMIT;
