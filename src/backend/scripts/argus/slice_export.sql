-- Exports the procurement facts of one financial year from PostgreSQL as CSV
-- on standard output. Run it through slice_fetch.sh, which passes :year and
-- splits the stream into one file per table.
--
-- The slice is self-contained for contract-level computations: every contract
-- of the year, the amendments of those contracts from other years, and their
-- plans, acts, payments, tender participants, and company cards. It is not
-- enough for indicators that compare across years.
--
-- Everything is read in one read-only snapshot, so the tables agree with each
-- other and with the indicator rows exported alongside. Nothing is written to
-- the database except a temporary table that disappears with the session.

\set ON_ERROR_STOP on
SET statement_timeout = 0;

-- A read-only transaction may fill a temporary table but not create one.
CREATE TEMP TABLE slice_contracts (
    id BIGINT PRIMARY KEY,
    trd_buy_id BIGINT,
    customer_bin TEXT,
    supplier_bin TEXT
);

BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY;

INSERT INTO slice_contracts
SELECT id, trd_buy_id, customer_bin, supplier_bin
FROM contracts
WHERE fin_year = :year
   OR root_id IN (SELECT id FROM contracts WHERE fin_year = :year);

\echo @@slice-table contracts
COPY (SELECT c.* FROM contracts c WHERE c.id IN (SELECT id FROM slice_contracts))
TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table contract_plans
COPY (SELECT p.* FROM contract_plans p WHERE p.contract_id IN (SELECT id FROM slice_contracts))
TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table acts
COPY (SELECT a.* FROM acts a WHERE a.contract_id IN (SELECT id FROM slice_contracts))
TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table contract_payments
COPY (SELECT p.* FROM contract_payments p WHERE p.contract_id IN (SELECT id FROM slice_contracts))
TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table tender_participants
COPY (
    SELECT t.* FROM tender_participants t
    WHERE t.trd_buy_id IN (SELECT trd_buy_id FROM slice_contracts WHERE trd_buy_id > 0)
) TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table company
COPY (
    SELECT c.* FROM company c
    WHERE c.bin IN (
        SELECT customer_bin FROM slice_contracts
        UNION
        SELECT supplier_bin FROM slice_contracts
    )
) TO STDOUT WITH (FORMAT csv, HEADER);

-- Small reference tables are exported whole.
\echo @@slice-table regions
COPY regions TO STDOUT WITH (FORMAT csv, HEADER);

\echo @@slice-table service_config
COPY service_config TO STDOUT WITH (FORMAT csv, HEADER);

-- The indicator as production computed it, for comparison. It is loaded into
-- a table of its own, not into indicators.super_dumping.
\echo @@slice-table prod_super_dumping
COPY (
    SELECT d.* FROM indicators.super_dumping d
    WHERE d.id IN (SELECT id FROM slice_contracts)
) TO STDOUT WITH (FORMAT csv, HEADER);

COMMIT;
