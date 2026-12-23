-- How often a customer and a supplier contract with each other in a
-- financial year. Deleted contracts are not counted. `root_count` counts all
-- their root contracts. The shares are those of the partnership-intensity indicator, for
-- every pair and not only the reported ones: the pair's original one-year
-- contracts of the ordinary type from 2016 on, as a share of all such
-- contracts of the customer and of the supplier in the year.
--
-- This is only the query for the pairs of financial year @year. Nothing is
-- shared between years and counting every pair at once does not fit the
-- memory budget, so run.go creates ${build}.suspicious_contracts_pairs
-- from it and fills it one year at a time.
SELECT
    customer_bin,
    supplier_bin,
    fin_year,
    root_count,
    pair_count,
    if(pair_count > 0, pair_count / sum(pair_count) OVER (PARTITION BY customer_bin, fin_year), 0.) AS customer_share,
    if(pair_count > 0, pair_count / sum(pair_count) OVER (PARTITION BY supplier_bin, fin_year), 0.) AS supplier_share
FROM (
    SELECT
        customer_bin,
        supplier_bin,
        fin_year,
        count() AS root_count,
        countIf(ref_contract_year_type_id = 1 AND ref_contract_type_id = 1 AND fin_year >= 2016) AS pair_count
    FROM ${build}.contracts
    WHERE fin_year = @year
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
    GROUP BY customer_bin, supplier_bin, fin_year
)
-- Memory follows the number of threads counting pairs.
SETTINGS max_threads = 2
