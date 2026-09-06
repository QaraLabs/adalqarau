# Active tender scan ceiling: investigation 16

Status: draft spike, 2026-09-06. No production behavior change. The failure is
reproduced offline; occurrence and frequency in production are unmeasured.

## Confirmed behavior

`internal/adapter/goszakup/active_tenders.go` selects a publication date range,
including nested lots/plans for every raw record, then filters statuses and
application deadlines locally. Its page cursor correctly follows the last raw
record, including when records are rejected locally.

`internal/service/active_tenders/service.go` defaults to 365 days and 50 pages
of 200 records. If the first 10,000 raw records are closed, one active tender
at raw ID 10,001 is never fetched. Even exactly 10,000 records cannot prove
completion without the next request. Raising the cap merely moves this boundary.

The existing safety behavior is correct: cap exhaustion, a nonadvancing cursor,
or upstream errors prevent `ReplaceWindow`. The repository performs replacement
and reconciliation in one transaction. Publishing an incomplete candidate set
would incorrectly remove previously valid records.

## Primary contract evidence

Reviewed official documentation on 2026-09-06:

- [OWS v3 TrdBuyFiltersInput](https://ows.goszakup.gov.kz/help/v3/schema/trdbuyfiltersinput.doc.html)
  declares `refBuyStatusId: [Int]`, `publishDate: [String]`, and KATO filters.
  It declares no `endDate` filter. The schema alone does not establish complete
  status ID membership or how date boundaries behave at runtime.
- [OWS v3 Query](https://ows.goszakup.gov.kz/help/v3/schema/query.doc.html)
  documents a maximum of 200 records and the previous page's last ID as `after`.
  It has no root `RefBuyStatus` field; do not invent a GraphQL dictionary query.
- [OWS v3 RefBuyStatus](https://ows.goszakup.gov.kz/help/v3/schema/refbuystatus.doc.html)
  exposes `id`, `nameRu`, `nameKz`, and `code`, but no dictionary values. A small,
  unauthenticated request to `/v3/refs/ref_buy_status` returned HTTP 401. This
  proves neither dictionary contents nor endpoint behavior after authorization.

The repository contains no verified ID map corresponding to all four accepted
Russian status names. IDs in documentation for older API versions are not a
sufficient basis for changing v3 selection. No credentials or procurement scans
were used in this investigation.

## Decision required and smallest candidate

Prefer pushing the existing accepted-status set into the documented
`refBuyStatusId` filter, while retaining local status/date validation. First
obtain a complete versioned reference dictionary from the supported v3 API or
provider, verify all four currently accepted names (including legacy
`Опубликовано`), and establish a maintenance rule for dictionary changes.
A handful of observed tender rows cannot prove the complete ID set.

The proposed query shape is supported by the documented schema; status values
are intentionally not fabricated:

```graphql
query ActiveTenders($publishDate: [String!], $statuses: [Int!], $limit: Int!, $after: Int) {
  TrdBuy(filter: { publishDate: $publishDate, refBuyStatusId: $statuses }, limit: $limit, after: $after) {
    id refBuyStatusId publishDate endDate kato
    RefBuyStatus { nameRu nameKz }
  }
}
```

This is a selection prototype, not a replacement for the full projection.
Retain nested lot/plan fields in the eventual adapter implementation. Do not
use only this reduced projection for reconciliation.

Filtering statuses removes tenders in closed statuses from the page budget,
but expired tenders retaining an accepted status can still exhaust it. Before
calling this a complete operational fix, measure page counts using an approved
bounded probe or provider counts, recording aggregates only. Confirm runtime
pagination/date semantics and dictionary completeness without publishing probe
results as the live snapshot.

If accepted-status scans still exceed the budget, decide the maximum acceptable
snapshot age before implementing resumable scans. Use the existing cron and
PostgreSQL: persist run ID, fixed window bounds, raw cursor, staged tenders/items,
and completion state; checkpoint rows and cursor atomically per page; reconcile
only after successful exhaustion. Serialize runs, discard/restart stale runs,
and verify candidates against current status/deadline before publication.
Source mutation during pagination still needs an explicit consistency policy;
a cursor alone is not a point-in-time snapshot. Do not add this machinery until
the status-filter measurement and freshness decision justify it.

Neither candidate changes the publication window, KATO-derived regional scope,
or historical-price queries scoped to the authenticated user's regions. Do not
add a global historical-price fallback, silently narrow the 365-day window,
remove the cap, or publish partial results.

## Executable evidence and implementation acceptance

Run from `src/backend`:

```sh
GOMAXPROCS=2 go test -p 2 ./internal/service/active_tenders ./internal/adapter/goszakup
```

Added tests reproduce the 50-page closed-set failure with one later active
record, assert existing snapshot preservation on cap/upstream failure, check raw
cursor advancement through empty filtered pages, and exercise the real HTTP
adapter with one accepted row followed by 199 closed rows and KATO mapping.
Existing checks cover the four accepted status names and Almaty date parsing.
These are characterization/safety tests, not evidence the ceiling is fixed.

Before promoting a production fix, add a source-filter fixture containing more
than 10,000 closed records and a small accepted set, asserting the complete
accepted set reaches reconciliation within the unchanged budget. Verify empty
filtered pages, raw tail cursor, exact-full final pages, each legacy status,
RFC3339 and local timestamps, deadline equality, future publication dates,
malformed dates, upstream GraphQL errors, and no replacement on incomplete scans.

## Local validation

- `nix develop -c just backend-generate`: passed (ignored generated files only).
- `nix develop -c just format`: passed.
- Targeted Go tests, `go vet`, and package build: passed with `GOMAXPROCS=2`.
- Scoped golangci-lint reports three existing unchecked `resp.Body.Close`
  errors in `client.go:145`, `journal.go:143`, and `procurement.go:509`.
  These files are unchanged; no cleanup is bundled into this spike.
- Changed-line golangci-lint against baseline `8384a68b`: passed, zero issues.
