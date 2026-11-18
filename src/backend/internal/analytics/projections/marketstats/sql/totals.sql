-- Distinct suppliers and customers over every range of financial years from
-- min_year to max_year, for the totals of the overview. They cannot be added up
-- from the yearly counts: an organization active in several years would be
-- counted once for each of them.
--
-- Each organization gets the set of years it has contracts in, as the bits of
-- one number. A range counts the organizations whose set meets the range, so
-- the contracts are read once and the memory is one number per organization,
-- not one set per range.
CREATE OR REPLACE TABLE ${build}.market_totals
(
    from_year UInt16,
    to_year UInt16,
    unique_suppliers UInt64,
    unique_customers UInt64
)
ENGINE = MergeTree
ORDER BY (from_year, to_year);

INSERT INTO ${build}.market_totals
WITH
    ranges AS (
        -- The bits from - min_year through to - min_year, both inclusive.
        SELECT
            toUInt16(@min_year + a) AS from_year,
            toUInt16(@min_year + b) AS to_year,
            bitXor(bitShiftLeft(toUInt64(1), b + 1) - 1, bitShiftLeft(toUInt64(1), a) - 1) AS mask
        FROM (SELECT number AS a FROM numbers(toUInt64(@max_year - @min_year) + 1)) AS starts
        CROSS JOIN (SELECT number AS b FROM numbers(toUInt64(@max_year - @min_year) + 1)) AS ends
        WHERE b >= a
    ),
    supplier_years AS (
        SELECT groupBitOr(bitShiftLeft(toUInt64(1), fin_year - @min_year)) AS years
        FROM ${build}.contracts
        WHERE fin_year BETWEEN @min_year AND @max_year
        GROUP BY supplier_bin
    ),
    customer_years AS (
        SELECT groupBitOr(bitShiftLeft(toUInt64(1), fin_year - @min_year)) AS years
        FROM ${build}.contracts
        WHERE fin_year BETWEEN @min_year AND @max_year
        GROUP BY customer_bin
    )
SELECT s.from_year, s.to_year, s.unique_suppliers, c.unique_customers
FROM (
    SELECT from_year, to_year, countIf(bitAnd(years, mask) != 0) AS unique_suppliers
    FROM ranges CROSS JOIN supplier_years
    GROUP BY from_year, to_year
) AS s
INNER JOIN (
    SELECT from_year, to_year, countIf(bitAnd(years, mask) != 0) AS unique_customers
    FROM ranges CROSS JOIN customer_years
    GROUP BY from_year, to_year
) AS c USING (from_year, to_year);
