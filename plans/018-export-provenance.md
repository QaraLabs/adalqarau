# Plan 018: Design provenance attached to Excel exports

> Design/spike proposal only. Approval of this document does not authorize building
> an immutable data platform. Follow the steps below, record decisions in this
> file, and stop before implementation until the product choices are accepted.
> The coordinating task owns the index; do not edit `plans/README.md`.
>
> Drift check: `git diff --stat 8384a68b..HEAD -- src/backend/internal/model/export src/backend/internal/model/serviceconfig src/backend/internal/service/unload_excel src/backend/internal/repository/unload_excel src/backend/internal/adapter/excel src/backend/queries/syncpipeline.sql src/backend/queries/risk_indicators.sql src/backend/queries/roadmap_indicators.sql src/backend/internal/tools/version docs/methodology/validation-and-reproducibility.md`
> Compare changed files with the excerpts below; unresolved mismatches require a
> revised proposal, not speculative implementation.

## Status

- Status: PROPOSED — decision record and implementation handoff, no runtime changes.
- Priority: P3, direction; confidence HIGH in the provenance gap, product priority undecided.
- Effort: M (coarse, for a bounded metadata slice); risk MED (privacy, interpretation, streaming lifecycle).
- Planned at: `8384a68b`, 2026-09-06.
- Dependencies, explicitly **not merged** when inspected: individual snapshot work
  on [open PR #456](https://github.com/QaraLabs/adalqarau/pull/456),
  `codex/improve-09-export-snapshot` (observed `e5283aaf`), stacked on
  [open PR #444](https://github.com/QaraLabs/adalqarau/pull/444)
  (`codex/improve-05-ci-integrations`, integration gate, not the snapshot implementation);
  [open PR #447](https://github.com/QaraLabs/adalqarau/pull/447)
  (`codex/improve-01-company-regions`, regional scoping).
  Recheck their final contracts before any implementation; this document is based
  on the baseline, not those unmerged changes.

## Why this matters

[The roadmap](../docs/community/ROADMAP.md) asks for stable, explainable export
results. An analyst currently has to separately record the software revision,
input coverage, calculation timing, filters, counts, and checksums. A small
provenance sheet could keep this context with the readable workbook. It would
identify what was exported and the limits of comparison; it would not make a
later live query reproduce historical data.

## Current state and conventions

All paths below are repository-relative. Read the root `AGENTS.md`, `README.md`,
`CONTEXT.md`, and closer agent guides before later source changes.

- `docs/community/ROADMAP.md:22`: “expand export and report workflows with stable,
  explainable results”. This is direction, not a delivery commitment.
- `docs/methodology/validation-and-reproducibility.md:39–56`:

  ```text
  3. Load a lawfully obtained fixed snapshot or a documented synthetic fixture.
  4. Record source coverage, extraction watermark, database version, and
     non-secret effective configuration.
  ...
  A rerun against a changing live source is not an exact reproduction. Exact
  comparison requires a fixed input snapshot or a versioned extract.
  ```

- `CONTEXT.md` defines an unload as an asynchronously generated Excel export
  with tracked lifecycle; authenticated context owns region/role access. A risk
  indicator is a signal for human review, not proof of a legal violation.
- `src/backend/internal/model/export/filter.go:10–36` owns the actual filter:

  ```go
  Regions         region.Regions `json:"regions"`
  Year            int32          `json:"year"`
  FaktTradeMethod string         `json:"faktTradeMethod"`
  Years           []int32        `json:"years,omitempty"`
  Months          []int32        `json:"months,omitempty"`
  TradeMethods    []string       `json:"tradeMethods,omitempty"`
  ```

  It also carries search fields, BINs, participant count, joint-tender minimum,
  deviation bounds/type, risk-score bounds, TRU prefix, sort and pagination.
  Do not serialize the entire `Unload`: its URL/author and private lease,
  owner, bucket and key fields have no place in workbook provenance.
- `src/backend/internal/repository/unload_excel/all_indicators_snapshot.go:67–68`:

  ```go
  snapshotCtx, cancel := context.WithTimeout(ctx, deadline)
  tx, err := r.txSource.BeginTx(snapshotCtx, pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly})
  ```

  The combined export owns bounded transaction readers and rolls back in
  `Close`. Returning an `io.PipeReader` does not finish extraction. Individual
  snapshot generalization is a dependency above, not a baseline guarantee.
- `src/backend/internal/service/unload_excel/service.go:121` provides
  `AllIndicatorsSources.Open`; the adapter in
  `src/backend/internal/adapter/excel/unloadrenderer/renderer.go` translates service
  source types to Excel types. Keep domain metadata types in model, orchestration
  and outbound ports in service, SQL in repository, formatting in adapter.
- `src/backend/internal/adapter/excel/all_stream.go:60` prepares sources, streams
  seven logical series (contract changes, customer/supplier pairs, early payments,
  dumping, minimal dumping, contracts, payments), and closes the workbook/sources.
  `writeSheetSeries`, `streamingXLSX.NewSheet`, and `streamingSheet.WriteRow`
  already create human-readable worksheets using `archive/zip` and `encoding/xml`.
  There is no existing provenance sheet. `workbook.go`'s Excelize constructor is
  not the common streaming writer; do not switch engines just to add metadata.
- `src/backend/internal/adapter/excel/single_stream.go:30–37`:

  ```go
  go func() {
      workbook := newStreamingXLSX(ctx, writer)
      err := writeSheetSeries(ctx, workbook, baseSheet, maxDataRows, headers, source, buildRow, styles, hyperlinkColumns)
      if err == nil {
          err = workbook.Close()
      }
      _ = writer.CloseWithError(err)
  }()
  ```

  Preserve error-through-pipe behavior. `ProcessSingleUnloadRequest` in
  `src/backend/internal/service/unload_excel/process_unload_requests.go` generates,
  uploads and completes under lease/spool ownership; errors use operation context
  (`fmt.Errorf("generate Excel file for unload %d: %w", unload.ID, generateErr)`).
- `src/backend/internal/tools/version/version.go:8–16` already exposes
  `Version = "dev"`, `Commit = "unknown"`, `BuildTime = "unknown"`, injected by
  `justfile` ldflags. Preserve those unknown states. The export build revision is
  not necessarily the revision that calculated existing indicator rows.
- `src/backend/queries/syncpipeline.sql:145–153` advances
  `cron_info.last_sync_time` for `entity_type = 'contract'` from completed
  incremental runs' `MAX(sync_to)`. That is a contract synchronization checkpoint,
  not proof all procurement sources or historical dates are complete.
- `src/backend/queries/risk_indicators.sql:1860–1862` has
  `GetUnitQuantityAnomaliesLastUpdated` using `MAX(calculated_at)`;
  `src/backend/queries/roadmap_indicators.sql:480–492` has analogous per-indicator
  maxima. A maximum is the latest observed row calculation time, not an atomic
  generation ID and not proof that every exported row shares that time.
- `src/backend/internal/model/serviceconfig/service_config.go` defines typed
  threshold keys and default resolution. A configuration read today does not
  establish which configuration produced existing materialized results.
- `docs/community/DATA_POLICY.md` requires provenance and data minimization;
  operators own retention. Downloads already honor `StorageObject.ExpiresAt`
  through `src/backend/internal/service/unload_excel/get_download_url.go`.

## Options and product choices

| Option | Benefit | Cost / limitation |
| --- | --- | --- |
| Visible final XLSX sheet (recommended) | One file, existing streaming writer, readable in ordinary spreadsheet software; metadata travels with evidence | Additional sheet can affect consumers that assume a fixed sheet count |
| XLSX custom document properties | Native package feature, no sheet | Poor discoverability and awkward structured per-series metadata; do not implement a second representation |
| JSON sidecar | Convenient external machine processing | Two artifacts to authorize, publish, retain and download consistently; easy to detach from evidence |

Recommended first slice: one final sheet named `Контекст выгрузки`, with stable
machine keys plus Russian readable labels matching current exports. Keep existing
data sheets, order, columns, styles and hyperlinks intact. Keep the normal download
flow unchanged; no JSON dialogs, checksum settings or technical toggles. Add a
short explanation that the export records observed facts and may contain incomplete
provenance. Unknown source/calculation history must remain visible.

Decisions required before implementation:

1. Accept the additional visible sheet and its name, including the sheet-count
   compatibility change. Recommend yes, appended after existing evidence sheets.
2. Accept incomplete historical provenance instead of blocking otherwise valid
   exports. Recommend explicit `unknown`/`not_recorded` values with a short reason.
3. Accept content checksums as described below, rather than byte-identical XLSX
   reproducibility or a downloadable fixed source snapshot. Recommend yes.
4. Decide pilot coverage. Recommend combined export first after snapshot/scope
   prerequisites, then individual exports through the same writer seam. Do not
   label unsupported exports as provenance-enabled; document supported indicators.

A prior one-off archive request to omit technical companion files concerns that
archive's deliverable. It is not evidence of a general ban on embedded provenance;
this remains a new product choice. Do not silently add sidecars to past archives.

## Proposed metadata contract (design, not a new RPC schema)

Use a typed internal structure; version the sheet vocabulary as `schema_version=1`.
No new protobuf fields or database migration are necessary for this first slice.
A future retained input snapshot would require a separate approved design.

| Field group | Exact semantics |
| --- | --- |
| Export identity/time | Public unload ID; `export_started_at` and snapshot observation time in UTC RFC3339; actual `Version`, `Commit`, `BuildTime`; database numeric version only, no server banner or host |
| Request | Indicator; normalized effective years/months, trade methods, existing search fields, BIN selections, participant and joint-tender count, deviation/risk bounds, TRU prefix; effective sort including deterministic tie-break key. Record absent as absent, not invented defaults |
| Authorized scope | Effective region intersection actually used by readers; explicit `all_regions` only when backend authorization grants it. Do not export the user's full entitlement list, login, role or supplied unchecked scope. Requested filters that were reduced must be described as effective filters |
| Source coverage | One entry per contributing source family; observed coverage interval and completion state only if supported by recorded evidence, otherwise `unknown`; label contract checkpoint as `contract_sync_checkpoint`, never universal extraction watermark |
| Input reference | `input_mode=live_snapshot`; `fixed_input_id=not_recorded` unless an independently verified immutable extract exists. Do not put object keys, URLs, transaction IDs, or database snapshots in this field |
| Calculation | Per included indicator: observed min/max row `calculated_at` within exported scope if available; zero rows means `no_rows`, absent history means `not_recorded`. Optional global last-calculation maximum must be separately labeled global. Calculation build/config identity remain `not_recorded` unless bound to recorded history |
| Configuration | Only the allowlist below; distinguish `observed_at_export` from `used_for_calculation`. Include typed effective value, default/database origin, observation time; never imply current defaults were historical inputs |
| Counts | Per logical series and physical sheet: emitted data rows excluding header/metadata, declared grain and stable identity fields. Empty series get zero even if no sheet was emitted; split sheets sum to logical count |
| Integrity | SHA-256 by ZIP entry for every evidence worksheet XML and its worksheet relationship XML if present; algorithm and entry paths included. Metadata sheet excluded. Clearly label as evidence XML bytes, not full XLSX or input-data checksum |
| Limits | Unknown/missing coverage and history, live-input caveat, detector human-review disclaimer; no historical eligibility/deduplication counts fabricated from final rows |

### Exact safe configuration allowlist

Use only these keys from `src/backend/internal/model/serviceconfig/service_config.go`,
and only those relevant to the included indicators. Use the same typed/default
resolution as the calculation service; STOP if the source cannot be identified.
Code-defined constants remain identified by source revision, not copied into a
second configurable rules catalog.

```text
contract_diff_percentage_threshold
dumping_percentage_threshold
minimal_dumping_percentage_threshold
frequent_cobidders_threshold
customer_supplier_pairs_threshold
customer_supplier_pairs_min_count
problematic_contracts_payment_days
anomalous_price_percentage_threshold
anomalous_price_min_price
indicator_sum_threshold
contract_fragmentation_min_sum
contract_fragmentation_max_sum
contract_fragmentation_month_range
seasonal_year_end_min_total_sum
seasonal_year_end_december_share_threshold
seasonal_year_end_min_payment_count
duplicate_plan_costs_min_duplicate_count
unit_quantity_anomaly_min_group_size
unit_quantity_anomaly_zscore_threshold
```

No environment/config dumps, URLs, credentials, tokens, infrastructure names,
cron errors, arbitrary descriptions, raw payloads or deployment settings. Filter
text is already part of the authorized export context, but write it as literal
text (including leading `=`, `+`, `-`, `@`), never formulas/hyperlinks. Do not log it.

### Grain and checksum rules

Combined export series have different grains: amendment chain/change record,
customer/supplier pair, early-payment evidence record, dumping contract record,
minimal-dumping contract record, contract, and payment keyed by contract/date.
Use the actual export source identity, not row position, and verify multiplicity
against its SQL. For later individual exports inventory each source independently
(e.g. bidder groups, plan duplicates, or customer/year aggregates). Never call the
sum of mixed series “unique contracts”; do not introduce a deduplication query
merely to manufacture a headline total.

Hash the exact **uncompressed** XML bytes written to each evidence sheet entry
and optional relationship entry using standard `crypto/sha256` and `io.MultiWriter`.
Finalize each entry before recording its digest, then write metadata last. Exclude
metadata and workbook-wide package/style properties from this checksum contract;
it detects evidence entry changes, not every possible file modification and not
a malicious editor who can also replace digests. ZIP compression/timestamps are
irrelevant. A full-file SHA-256 can be computed by a recipient externally; never
embed a checksum of the workbook inside that same workbook. Comparisons of these
hashes require the same renderer version and ordering; cross-version semantic
comparison is explicitly out of scope.

## Ordered design/spike steps

Only modify `plans/018-export-provenance.md` in this proposal. The prospective
source locations below define the handoff, not permission to edit them now.

### 1. Reconcile dependencies and map availability

Read the files above and the final snapshot/scope changes. Build a table here for
all seven combined series: repository query, stable key, grain, available row
calculation timestamps, source checkpoint coverage, and historical configuration
binding. Record missing fields as unavailable; do not add a database generation
engine to fill gaps. Establish whether source metadata can be read through the
same snapshot query object, before its close. Current configuration must not be
read from a stale singleton cache and described as snapshot-observed.

Verify: run the drift check above, `git rev-parse --short HEAD`,
`gh pr view 444 --json state,headRefName`, and
`gh pr view 447 --json state,headRefName`. Expected: recorded current states and a
completed availability table; changed ownership/semantics require revised scope.

### 2. Freeze the smallest approved contract

Record accepted decisions 1–4, sheet key/value examples using synthetic data, and
exact series identities from step 1. Confirm no API/migration change, single-object
publication and existing expiry. If product needs fixed inputs or historical
calculation config, record a separate follow-up and stop this implementation path.

Verify: `rg -n 'schema_version|input_mode|used_for_calculation|not_recorded|Decisions required' plans/018-export-provenance.md`
returns the contract entries; decision outcomes and availability table must be
explicit before the document can become an implementation plan.

### 3. Prepare a bounded implementation handoff after approval

Expected owners: internal typed metadata under
`src/backend/internal/model/export`; collection in
`src/backend/internal/service/unload_excel`; snapshot-only query adaptation in
`src/backend/internal/repository/unload_excel` and the existing SQL queries;
translation in `src/backend/internal/adapter/excel/unloadrenderer/renderer.go`;
sheet/count/digest writing at `all_stream.go` and later `single_stream.go`.
Pass metadata explicitly through renderer/source types, not context values or
process-wide state. Never make the model depend on bootstrap/version injection.
Composition can pass existing build values into the service once.

Metadata reads must finish within the extraction snapshot and existing deadline;
render final metadata after data entry counters/digests finish. Missing historical
watermarks are valid unknown metadata. Query errors, cancellation, checksum/write
failures and malformed required typed config are failures, not silently unknown.
Propagate through the existing pipe, lease, retry and staging cleanup lifecycle;
never publish an export marked completed with failed metadata. Retried attempts
get fresh snapshot metadata and counters. Keep memory O(number of sheets), bounded
by existing export limits; do not buffer every row or the whole workbook.

Verify handoff commands (future source change, not executed for this proposal):

```sh
just backend-generate
cd src/backend
go test ./internal/model/export ./internal/adapter/excel ./internal/service/unload_excel ./internal/repository/unload_excel
```

Expected exit 0. Generated sqlc/service mocks use repository generation; do not
hand-edit them. If query changes are unnecessary, skip new SQL entirely.

## Test plan for the approved implementation

Use `src/backend/internal/adapter/excel/all_stream_test.go` and
`single_stream_test.go` as patterns: synthetic batch sources, `excelize.OpenReader`,
`require`/`assert`, `t.Parallel`, cleanup. Add focused tests in
`src/backend/internal/adapter/excel/provenance_test.go` and
`src/backend/internal/service/unload_excel/provenance_test.go` only once approved.
Required cases:

- Valid workbook, unchanged evidence values/styles/links, appended metadata sheet;
  empty and split sheets have exact data-only counts and explicit grain.
- Read `archive/zip` entries independently and recompute SHA-256; all declared
  evidence/relationship digests match, metadata entry is absent from digest set;
  change one evidence value and its digest changes.
- Missing watermark/build/history never becomes current time or an exact-replay
  claim; current config has export-observed label and historical config unknown.
- Allowlist rejects a synthetic secret key and contains no infrastructure values;
  formula-like search text is stored as a string. Metadata reveals only effective
  authorized scope, including regional intersection/denied scope regression cases.
- Mutation between pages does not mix provenance and rows; failure/cancellation
  closes transaction/pipe and no completed object is published; retry resets state.

Extend the existing integration regression in
`src/backend/internal/service/unload_excel/all_indicators_snapshot_integration_test.go`.
Use its disposable PostgreSQL fixture and required environment variable
`ALL_INDICATORS_TEST_DATABASE_URL`; never production data. After prerequisites land,
reuse their CI service/gate instead of introducing a second database harness.

```sh
# From src/backend, with a disposable PostgreSQL 18 URL already configured:
test -n "$ALL_INDICATORS_TEST_DATABASE_URL"
go test -json -count=1 -timeout=6m ./internal/service/unload_excel -run '^TestAllIndicatorsSnapshot' > /tmp/018-export-provenance-tests.json
```

Expected all named snapshot tests, including the provenance mutation case, have
`Action=pass`; any `Action=skip` fails acceptance. Check JSON with the existing
CI required-test pattern, not merely process exit 0. Full final source gate from
repository root: `just format`, `just backend-test`, `just backend-lint` → exit 0;
`git diff --check` → no output. If these cannot run, report the missing prerequisite
and keep implementation unverified.

## Compatibility, rollout, privacy and retention

Pilot only newly generated combined exports after prerequisites; existing stored
files remain downloadable without this sheet and must be identified as legacy if
provenance is discussed. Keep the same XLSX MIME type, download naming and RPCs.
Communicate added-sheet compatibility to consumers; verify readers select evidence
sheets by name, not a hard-coded total. Reverting the writer affects future exports
only; do not rewrite already published files or released migrations.

Embedded metadata inherits the same authorization, expiry, object cleanup and
retention as its workbook. Do not retain a second metadata copy, raw input extract
or identity history. Downloaded copies follow the operator's data policy. If a
sidecar is later selected, pause and design atomic publication, ownership and
matched deletion first; this proposal does not authorize a second object lifecycle.

## Done criteria for this proposal

- [x] Only `plans/018-export-provenance.md` differs from `8384a68b`.
- [x] `git diff --check 8384a68b -- plans/018-export-provenance.md` exits 0.
- [x] All relative Markdown links resolve; cited excerpts/paths were checked at baseline.
- [x] Product choices, unknown historical fields, exact allowlist, row grains,
  checksum exclusions and unmerged dependencies are explicit.
- [ ] Draft PR is a design proposal; no source changes, migrations, deployments,
  installation, builds, or claims that proposed tests passed.

## STOP conditions and maintenance

Stop if provenance cannot share the export snapshot, effective scope is ambiguous,
source permissions require new exposure, the build/calculation revision cannot be
distinguished, or an implementation needs new input retention/API fields. Stop
when a verification fails twice; report concrete failure rather than broadening
scope. Do not infer historical thresholds, generation IDs or completeness from
current maxima/config. Per-indicator inventory and decisions remain work for the
approved spike, not settled facts in this proposal.

Review new indicators, renderer formatting/order changes and source pipeline
changes against the allowlist, grain inventory and checksum schema. Defer exact
historical reruns, immutable generations, scheduled reports, sidecar APIs,
signatures, cross-version semantic diffing and a generic report-generation engine.
