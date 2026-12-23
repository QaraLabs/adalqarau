-- Suppliers that share a contact detail with one to nine other suppliers: an
-- email, a phone number, a web domain, or a legal address.
--
-- Suppliers are the supplier BINs of root contracts that are not deleted, and
-- deleted contracts are read nowhere below. Email, phone, and web site come
-- from the supplier's company card; the legal address is the one on the
-- supplier's most recently updated root contract. A contact used by more
-- than ten suppliers is a shared service, not a link, and is ignored. A
-- shared address alone is weak, so two suppliers at one address are linked
-- only if they also applied to the same tender or have root contracts with
-- the same customer.
--
-- One signal is a supplier, a contact, and the suppliers linked to it through
-- that contact. The contact itself is not stored: a signal says that a
-- detail of a given kind is shared, and the reviewer looks it up at the
-- source.

-- Members of every contact shared by two to ten suppliers.
CREATE OR REPLACE TABLE ${build}.shared_supplier_contacts_members
ENGINE = MergeTree
ORDER BY (contact_type, contact_hash, supplier_bin)
AS
WITH suppliers AS (
    SELECT DISTINCT supplier_bin
    FROM ${build}.contracts
    WHERE supplier_bin != ''
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
),
cards AS (
    -- Every card of a supplier counts: a contact on an older card still links.
    -- Contacts are typed by hand. Every run of whitespace becomes one space
    -- before spaces are trimmed, because trimBoth leaves line breaks and tabs.
    SELECT
        bin,
        trimBoth(replaceRegexpAll(email, '\\s+', ' ')) AS clean_email,
        phone,
        trimBoth(replaceRegexpAll(website, '\\s+', ' ')) AS clean_website
    FROM ${build}.company_cards
    WHERE bin IN suppliers
),
contacts AS (
    SELECT bin AS supplier_bin, 'email' AS contact_type, lowerUTF8(clean_email) AS contact
    FROM cards
    WHERE clean_email != ''
    UNION ALL
    -- A phone number is its digits, and only a full number of 10 or 11
    -- digits identifies a line.
    SELECT bin AS supplier_bin, 'phone' AS contact_type, replaceRegexpAll(phone, '[^0-9]', '') AS contact
    FROM cards
    WHERE length(contact) IN (10, 11)
    UNION ALL
    -- A domain is the host of the web site or of the email address: without
    -- scheme, leading www, path, or port.
    SELECT
        bin AS supplier_bin,
        'domain' AS contact_type,
        lowerUTF8(splitByChar(':', splitByChar('/', replaceRegexpOne(
            replaceRegexpOne(source, '(?i)^[a-z][a-z0-9+.-]*://', ''),
            '(?i)^www\\.', ''
        ))[1])[1]) AS contact
    FROM cards
    ARRAY JOIN [clean_website, splitByChar('@', clean_email)[2]] AS source
    WHERE source != ''
    UNION ALL
    SELECT
        supplier_bin,
        'address' AS contact_type,
        lowerUTF8(trimBoth(replaceRegexpAll(argMax(supplier_legal_address, (last_update_date, id)), '\\s+', ' '))) AS contact
    FROM ${build}.contracts
    WHERE supplier_bin != ''
      AND supplier_legal_address != ''
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
    GROUP BY supplier_bin
)
SELECT
    contact_type,
    lower(hex(MD5(contact))) AS contact_hash,
    arrayJoin(members) AS supplier_bin
FROM (
    -- Collecting stops at eleven: a larger group is dropped whatever its size.
    -- A site such as "http://" and a blank address leave no contact to share.
    SELECT contact_type, contact, groupUniqArray(11)(supplier_bin) AS members
    FROM contacts
    WHERE contact != ''
    GROUP BY contact_type, contact
    HAVING length(members) BETWEEN 2 AND 10
);

-- Linked pairs, in both directions. Address pairs are checked against
-- tenders and customers of the address members only. Tenders are read in the
-- order they are stored, and only the tenders that two address members
-- applied to are kept, so the applications of all history are never held at
-- once.
CREATE OR REPLACE TABLE ${build}.shared_supplier_contacts_pairs
ENGINE = MergeTree
ORDER BY (contact_type, contact_hash, supplier_bin, related_supplier_bin)
AS
WITH candidates AS (
    SELECT
        a.contact_type AS contact_type,
        a.contact_hash AS contact_hash,
        a.supplier_bin AS supplier_bin,
        b.supplier_bin AS related_supplier_bin
    FROM ${build}.shared_supplier_contacts_members AS a
    INNER JOIN ${build}.shared_supplier_contacts_members AS b
        ON b.contact_type = a.contact_type AND b.contact_hash = a.contact_hash
    WHERE a.supplier_bin != b.supplier_bin
),
address_members AS (
    SELECT supplier_bin
    FROM ${build}.shared_supplier_contacts_members
    WHERE contact_type = 'address'
),
co_applicants AS (
    -- The address members that applied to one tender.
    SELECT trd_buy_id, groupUniqArray(supplier_bin) AS bins
    FROM ${build}.tender_participants
    WHERE supplier_bin IN address_members
    GROUP BY trd_buy_id
    HAVING length(bins) >= 2
),
customers AS (
    SELECT DISTINCT customer_bin, supplier_bin
    FROM ${build}.contracts
    WHERE supplier_bin IN address_members
      AND customer_bin != ''
      AND id = root_id
      AND parent_id = 0
      AND NOT deleted
),
linked AS (
    SELECT pair.1 AS supplier_bin, pair.2 AS related_supplier_bin
    FROM co_applicants
    ARRAY JOIN arrayFilter(
        x -> x.1 != x.2,
        arrayFlatten(arrayMap(a -> arrayMap(b -> (a, b), bins), bins))
    ) AS pair
    WHERE pair IN (
        SELECT supplier_bin, related_supplier_bin
        FROM candidates
        WHERE contact_type = 'address'
    )
    UNION DISTINCT
    SELECT p.supplier_bin AS supplier_bin, p.related_supplier_bin AS related_supplier_bin
    FROM customers AS t
    INNER JOIN candidates AS p ON p.supplier_bin = t.supplier_bin
    WHERE p.contact_type = 'address'
      AND (t.customer_bin, p.related_supplier_bin) IN customers
)
SELECT contact_type, contact_hash, supplier_bin, related_supplier_bin
FROM candidates
WHERE contact_type != 'address'
   OR (supplier_bin, related_supplier_bin) IN linked
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000;

-- One row per supplier and shared contact. The key is the same digest
-- PostgreSQL stored as evidence_key, so a signal keeps its identity.
CREATE OR REPLACE TABLE ${build}.shared_supplier_contacts
ENGINE = MergeTree
ORDER BY evidence_key
AS
SELECT
    -- Identifies the row across builds; 53 bits stay exact in JavaScript and Excel.
    toInt64(bitShiftRight(sipHash64(evidence_key), 11)) AS id,
    lower(hex(MD5(concat('shared_supplier_contacts|', p.contact_type, '|', p.contact_hash, '|', p.supplier_bin)))) AS evidence_key,
    p.supplier_bin AS supplier_bin,
    any(own.name_ru) AS supplier_name,
    p.contact_type AS contact_type,
    toUInt32(count() + 1) AS group_size,
    arraySort(groupArray((p.related_supplier_bin, related.name_ru))) AS linked,
    arrayMap(x -> x.1, linked) AS related_supplier_bins,
    arrayMap(x -> x.2, linked) AS related_supplier_names,
    -- The supplier first, then the linked suppliers in BIN order.
    arrayConcat([supplier_bin], related_supplier_bins) AS supplier_bins,
    arrayConcat([supplier_name], related_supplier_names) AS supplier_names
FROM ${build}.shared_supplier_contacts_pairs AS p
LEFT JOIN ${build}.companies AS own ON own.bin = p.supplier_bin
LEFT JOIN ${build}.companies AS related ON related.bin = p.related_supplier_bin
GROUP BY p.contact_type, p.contact_hash, p.supplier_bin;

-- Where and when the suppliers of a signal hold root contracts: one row per
-- signal, financial year, and region, carrying the signal itself so that a
-- regional read needs no join. method_months pairs the month a contract was
-- created (Asia/Almaty, 0 when unknown) with its procurement method as
-- "month|method", for reads that filter on both at once.
--
-- The contracts of every signal are stored first, by signal, year, and
-- region, so that each row is aggregated in that order and finished before
-- the next starts. Every row collects several lists and the number of rows
-- grows with history; aggregated at once they did not fit in memory, even
-- when spilled to disk. A contract has one supplier and a signal lists a
-- supplier once, so a contract reaches a signal once.
CREATE OR REPLACE TABLE ${build}.shared_supplier_contact_dimension_contracts
ENGINE = MergeTree
ORDER BY (evidence_key, year, region_id, id)
AS
SELECT
    m.evidence_key AS evidence_key,
    c.fin_year AS year,
    c.region_id AS region_id,
    c.id AS id,
    m.own AS own,
    c.fakt_trade_name AS fakt_trade_name,
    c.month AS month,
    c.trd_buy_id AS trd_buy_id,
    c.trd_buy_number_anno AS trd_buy_number_anno
FROM (
    SELECT
        id, supplier_bin, fin_year, region_id, fakt_trade_name, trd_buy_id, trd_buy_number_anno,
        toInt64(ifNull(toMonth(toTimeZone(crdate, 'Asia/Almaty')), 0)) AS month
    FROM ${build}.contracts
    WHERE id = root_id
      AND parent_id = 0
      AND NOT deleted
      AND fin_year > 0
      AND region_id > 0
) AS c
INNER JOIN (
    SELECT evidence_key, arrayJoin(supplier_bins) AS member_bin, member_bin = supplier_bin AS own
    FROM ${build}.shared_supplier_contacts
) AS m ON m.member_bin = c.supplier_bin
SETTINGS max_threads = 2, min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864;

CREATE OR REPLACE TABLE ${build}.shared_supplier_contact_dimensions
ENGINE = MergeTree
ORDER BY (year, region_id, evidence_key)
AS
SELECT
    -- The signal's identifier, the same on each of its dimension rows.
    s.id AS id,
    d.evidence_key AS evidence_key,
    d.year AS year,
    d.region_id AS region_id,
    s.supplier_bin AS supplier_bin,
    s.supplier_name AS supplier_name,
    s.contact_type AS contact_type,
    s.group_size AS group_size,
    s.supplier_bins AS supplier_bins,
    s.supplier_names AS supplier_names,
    d.supplier_present AS supplier_present,
    d.contract_ids AS contract_ids,
    d.trade_methods AS trade_methods,
    d.months AS months,
    d.method_months AS method_months,
    d.trd_buy_ids AS trd_buy_ids,
    d.trd_buy_number_annos AS trd_buy_number_annos
FROM (
    SELECT
        evidence_key,
        year,
        region_id,
        CAST(max(own) AS Bool) AS supplier_present,
        arraySort(groupArray(id)) AS contract_ids,
        arraySort(groupUniqArray(toString(fakt_trade_name))) AS trade_methods,
        arraySort(groupUniqArray(month)) AS months,
        arraySort(groupUniqArray(concat(toString(month), '|', fakt_trade_name))) AS method_months,
        arraySort(groupUniqArrayIf(trd_buy_id, trd_buy_id != 0)) AS trd_buy_ids,
        arraySort(groupUniqArrayIf(trd_buy_number_anno, trd_buy_number_anno != '')) AS trd_buy_number_annos
    FROM ${build}.shared_supplier_contact_dimension_contracts
    GROUP BY evidence_key, year, region_id
) AS d
INNER JOIN ${build}.shared_supplier_contacts AS s ON s.evidence_key = d.evidence_key
SETTINGS optimize_aggregation_in_order = 1, aggregation_in_order_max_block_bytes = 5000000,
    min_insert_block_size_rows = 131072, min_insert_block_size_bytes = 67108864
