# Data provenance

## Source boundary

AdalQarau ingests procurement records from the Kazakhstan public-procurement
ecosystem at `goszakup.gov.kz`. Depending on the enabled jobs, the analytical
inputs include contracts and amendment chains, plan and line items, buyers,
suppliers, procurement methods, tender participation, payments, acts, regions,
TRU/ENSTRU classifications, and price-reference responses.

The repository contains ingestion and analysis software, not a licensed copy
of the national procurement dataset. The software license does not grant
rights to source data. Deployers and dataset publishers are responsible for
checking the portal's current access terms, applicable law, personal-data
requirements, retention rules, and redistribution rights.

## Derived records

Indicator tables and exports are derived analytical records. They can combine
source rows, normalized identifiers, comparison groups, and configured
thresholds. A derived flag must retain enough information to trace it back to
its source records, but it must not be described as an official GosZakup or
government finding.

Where data is incomplete, absence is not proof of a real-world event. This is
especially important for acts, payments, contact details, participant lists,
and price-comparison groups. For example, “payment with no act in the data” is
deliberately named after the observed data state, not after non-performance.

Missing or `null` GraphQL collections are failed fetches, not authoritative
empty snapshots. A valid empty array can finish a page or reconcile an empty
participant set; an omitted collection must leave existing data intact and
remain retryable.

## Unified portal access

Public GET probes on 29 September 2026 confirmed anonymous JSON access to
`https://zakup.gov.kz/api/core/api/public/` resources `contracts`, `lots`,
`plan-items`, `announcements`, and `organizations`. These are observed frontend
interfaces, not a published bulk-ingestion contract. Contract lists reject
offset 10,000 even when the preceding page advertises that next offset.
No usable incremental cursor or individual payment-transaction resource was
verified. Cumulative paid amounts cannot replace dated payment records.

The detail response's `external_id` can identify a legacy contract, while the
new portal URL uses a different internal ID. Match the source system and verify
that detail mapping before linking identities. Exact contract-number search
worked in the probe; list filtering by `external_id` did not. The platform
combines EGZ, Mitwork, and Samruk-Kazyna, whose IDs and procurement semantics
must not be silently merged.

Accordingly, production ingestion continues through the documented,
token-authenticated [OWS service](https://ows.goszakup.gov.kz/help/). The public
portal can support bounded lookups. A complete replacement requires verified
incremental coverage, stable identities, and payment/participant parity; the
small probes establish none of those guarantees.

## Provenance record for a run

For research, audit, or comparison, preserve at least:

- UTC extraction time and the source watermark or date range;
- AdalQarau release or full Git commit;
- database engine version and migration head;
- indicator key and implementation/configuration version;
- effective thresholds and coefficients, excluding secrets;
- eligibility filters and output grain;
- start/end time, completion state, and relevant input coverage;
- result row count and a deterministic checksum of a stable export;
- known missing fields, delayed feeds, exclusions, and failed jobs.

Do not publish API tokens, OAuth credentials, session data, private endpoints,
internal hostnames, or raw personal/contact values as provenance. Use secret
names or redacted configuration keys, and aggregate coverage measures when raw
records are not appropriate to share.

## Dataset citation

When publishing results, cite the actual source dataset or portal separately
from AdalQarau. State the extraction date, covered years, selection criteria,
and whether the data is a live extract, a fixed snapshot, or synthetic fixture.
Also cite the exact AdalQarau release or commit used to derive the results.
