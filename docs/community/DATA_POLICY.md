# Data policy

AdalQarau processes public-procurement records and derived analytical results.
The software license does not grant rights to any dataset, upstream API,
document, personal data, or export processed by a deployment.

## Repository data

The repository must not contain production databases, real credentials,
private exports, access-controlled documents, or raw sensitive payloads. Test
fixtures should be synthetic or demonstrably public, minimal, and attributed
where attribution is required.

## Operator responsibilities

Each operator is responsible for confirming that collection, storage,
transformation, retention, publication, and cross-border transfer are lawful and
consistent with upstream terms. Operators should minimize personal data,
restrict access by role and region, protect backups and exports, and define
retention and deletion procedures appropriate to their deployment.

Credentials for procurement sources, Google OAuth, Telegram, object storage,
and databases belong in deployment secret storage, never in Git or logs.

## Provenance and interpretation

Derived results should retain enough provenance to identify the source record,
collection time, detector version, and evidence used. Corrections in an upstream
source should be handled without silently rewriting published conclusions.

Source records may be incomplete, delayed, duplicated, or inconsistent. Risk
indicators prioritize records for human review; they are not findings of
corruption, collusion, fraud, or another legal violation. Public claims should
state material coverage gaps, false-positive risks, and the observation date.

Report suspected exposure of private or restricted data through
[`SECURITY.md`](../../SECURITY.md), not a public issue.
