-- Customer-supplier pairs of financial year @year by the trade method of
-- their contracts. A pair counts once under every trade method of any of its
-- contracts of the year, amendments included and deleted ones left out.
--
-- Only pairs the partnership-intensity indicator considers count: those with
-- an original one-year contract of the ordinary contract type in the year,
-- from 2016 on. Every such pair counts, whether or not the indicator reports
-- it, as in PostgreSQL. Pairs without a BIN on one side count with an empty
-- BIN, as PostgreSQL counts its empty BINs.
--
-- PostgreSQL counts a pair once per Kazakh name of the method; the source has
-- one Kazakh name per method, and the count keeps that rule.
--
-- The pairs of one year are held in memory at a time.
INSERT INTO ${build}.partnership_by_trade_method
SELECT
    fakt_trade_name AS trade_method,
    max(fakt_trade_name_kk) AS trade_method_kk,
    toUInt16(@year) AS fin_year,
    uniqExact(customer_bin, supplier_bin, fakt_trade_name_kk) AS pair_count
FROM ${build}.contracts AS c
-- Qualified: fin_year alone would name the output column above.
WHERE c.fin_year = @year
  AND NOT c.deleted
  AND c.fakt_trade_name != ''
  AND (c.customer_bin, c.supplier_bin) IN (
    SELECT o.customer_bin, o.supplier_bin
    FROM ${build}.contracts AS o
    WHERE o.fin_year = @year
      AND o.fin_year >= 2016
      AND o.id = o.root_id
      AND o.parent_id = 0
      AND NOT o.deleted
      AND o.ref_contract_year_type_id = 1
      AND o.ref_contract_type_id = 1
  )
GROUP BY fakt_trade_name;
