BEGIN TRANSACTION READ ONLY;
SET LOCAL statement_timeout = '5min';

SELECT CASE
    WHEN pair_relation IS NULL OR triple_relation IS NULL THEN
        $failure$DO $body$ BEGIN
            RAISE EXCEPTION 'joint-bidder arity preflight cannot find a complete legacy or identity schema';
        END $body$;$failure$
    ELSE format($query$
        WITH joint_bidder_events AS MATERIALIZED (
            SELECT
                EXISTS(SELECT 1 FROM %s pair WHERE pair.id = event.indicator_id) AS has_pair,
                EXISTS(SELECT 1 FROM %s triple WHERE triple.id = event.indicator_id) AS has_triple
            FROM indicator_events event
            WHERE event.indicator = 7
        )
        SELECT
            COUNT(*) FILTER (WHERE has_pair AND NOT has_triple) AS pair_only,
            COUNT(*) FILTER (WHERE NOT has_pair AND has_triple) AS triple_only,
            COUNT(*) FILTER (WHERE has_pair AND has_triple) AS ambiguous,
            COUNT(*) FILTER (WHERE NOT has_pair AND NOT has_triple) AS missing,
            (SELECT COUNT(*) FROM e2e_indicator_rollback_journal WHERE indicator = 7) AS active_journals
        FROM joint_bidder_events
    $query$, pair_relation, triple_relation)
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
    END AS triple_relation
) relations
\gexec

COMMIT;
