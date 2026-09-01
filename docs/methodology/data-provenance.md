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
