---
title: "fix: Bring interactive analysis APIs under the latency SLO"
type: fix
status: active
date: 2026-07-16
deepened: 2026-07-16
---

# fix: Bring interactive analysis APIs under the latency SLO

## Overview

Production E2E measured 46 Connect procedures across 304 calls. Two synchronous user flows are critically slow: unit-price comparison takes 118.7–125.0 seconds and often reaches the request deadline, while company search takes 4.5–56.4 seconds, including 30.1 seconds until empty-search results are visible. Six additional interactive RPCs crossed the declared one-second server-processing target.

This plan first makes the evidence reproducible, then fixes the two severe query families independently, adds bounded failure behavior, and only changes secondary RPCs when repeated representative samples confirm a stable breach. SQL shape changes precede index changes; any large-table index must be justified by production-safe plans and replica measurements.

---

## Problem Frame

The current UI blocks analysts on synchronous PostgreSQL reads. The comparison modal can remain unusable for minutes, and the default company-search screen can fail its existing 15-second browser assertion before showing any company. The legacy performance matrix missed the empty company-search bootstrap and did not sample the comparison RPC, so a green suite did not cover the failing paths.

The project already classifies both RPCs and all six secondary RPCs as interactive with a server-processing P95 target of 1,000 ms. Browser elapsed time is a separate user-experience metric: it includes debounce, frontend server-function overhead, network and rendering and must not replace the server SLO.

---

## Requirements Trace

- **R1. Severe endpoint SLO:** `SearchCompanies` and `GetUnitQuantityAnomalyComparison` must achieve representative server-processing P95 <=1,000 ms with at least five warm-ups and 30 measured calls on an immutable production-sized dev/replica snapshot.
- **R2. Bounded UX:** empty company search must render data or an actionable error within three seconds from debounce completion; comparison page 1 must do so within three seconds from the user action that opens it. No request may spin until the current ~125-second global deadline.
- **R3. Behavioral parity:** preserve response membership, exact company-search totals, comparison page totals, deterministic ordering, deep-page behavior, wildcard literal handling, exact/prefix/name search branches, indicator exclusions, requested sort, anomaly identity and region authorization.
- **R4. Scope safety:** region-scoped comparison responses must not return out-of-scope positions, and their page total must describe only the permitted live cohort. Target access requires both the anomaly snapshot region and its current source-contract region to be allowed; disagreement, absence or denial maps to the same not-found contract. Calculation-snapshot aggregate fields require an explicit authorization sign-off before rollout; if national aggregates are not authorized, they must be recomputed or suppressed consistently rather than partially relabelled as scoped.
- **R5. Operational safety:** production investigation uses plain `EXPLAIN` only. `EXPLAIN (ANALYZE, BUFFERS)`, repeated timings and cold/warm comparisons run only on a safe replica or representative development snapshot.
- **R6. Evidence-led indexes:** no production index is built until a candidate created experimentally on a safe replica (or approved hypothetical-index equivalent) proves planner selection and runtime benefit and the proposal records estimated size, build duration, disk/WAL/replica-lag budget and forward-repair/emergency-removal paths.
- **R7. Secondary endpoints:** all six secondary RPCs receive repeated samples; implementation changes are made only for endpoints whose representative P95 remains above 1,000 ms.
- **R8. Cancellation:** reaching an endpoint budget must propagate cancellation to PostgreSQL; expensive reads are not automatically retried. Modal close, navigation and superseding search parameters must suppress stale responses and cancel database work only when an integration test proves the deployed TanStack server-function/Connect transport carries abort propagation end to end. Layered database, handler/server-function, browser and infrastructure deadlines make the shortest inherited deadline win.

---

## Scope Boundaries

- Do not relax the one-second policy or reclassify these reads as long-completion exclusions.
- Do not hide slow SQL behind longer frontend timeouts, optimistic loading states or cache-only acceptance evidence.
- Do not silently replace exact totals with estimates or alter pagination semantics.
- Do not add speculative trigram/GIN or broad covering indexes to the 31-million-row `contract_plans` table.
- Do not redesign the protobuf API unless measured evidence proves the current pagination contract cannot meet the SLO.
- Do not combine unrelated secondary RPC rewrites into the severe-endpoint release merely because they appeared in the same audit.

### Deferred to Follow-Up Work

- Async or streaming comparison responses: consider only if an evidence-backed indexed synchronous page still cannot meet the interactive SLO.
- Approximate company-search totals: requires a separate product/API decision and is not part of this fix.
- Full representative distributions for all remaining targeted RPCs: continue expanding coverage after the eight audited endpoints.

---

## Context & Research

### Relevant Code and Patterns

- `docs/api-latency-slo.md` defines the measurement boundary, safe-environment rules and rollout discipline.
- `docs/api-latency-slo-policy.json` classifies the affected RPCs and sets the one-second P95 target.
- `src/frontend/e2e/search-performance.spec.ts` already collects `Server-Timing` samples but times only the `Береке` search branch; its empty bootstrap is currently outside the assertion.
- `src/backend/queries/company_indicators.sql` has specialized exact-BIN, prefix, name, top-by-count and top-by-risk queries. Preserve specialization rather than replacing them with a generic OR-heavy query.
- `src/backend/internal/service/company_indicators/store/search_companies.go` owns branch selection and result mapping.
- `src/backend/queries/risk_indicators.sql` separates anomaly lookup, region-scoped count and comparison page selection; the page is materialized before company-name hydration.
- `src/backend/internal/service/risk_indicators/service.go` already skips the exact count for unrestricted admins and uses stored `group_size`.
- `src/backend/migrations/20260715130000_protected_indicator_year_status_indexes.sql` is the model for an idempotent, concurrent indicator index migration.
- `src/frontend/src/components/indicators/unit-quantity-comparison-dialog.tsx` and `src/frontend/src/routes/_auth/indicators/-company-search-list.tsx` are the affected browser flows.

### Institutional Learnings

- Comparison groups can reach 95,887 rows; `contract_plans` is approximately 31 million rows / 33 GB. Prior sessions observed `DataFileRead`, so a broad index build is an operational event, not a routine code change.
- The earlier comparison rewrite removed duplicate unrestricted counts and post-page hydration but did not remove the dominant candidate scan/sort.
- Earlier company-search work improved query shape without representative after-change latency. Correct shape and unit tests are not performance evidence.
- Existing comparison-related indexes use `pln_point_year` and `price`, while the current comparison filters through `contracts.fin_year` and accepts amount/sum-derived prices. Planner applicability must be proved rather than assumed.

### External Research

Not required. The repository already has explicit PostgreSQL, sqlc, E2E, migration and deployment patterns for this exact performance domain.

---

## Key Technical Decisions

| Decision | Rationale |
|---|---|
| Treat each company-search branch as a separate workload | Empty ranking, exact BIN, numeric prefix and name search have different predicates and planner needs. One aggregate percentile would conceal regressions. |
| Optimize page selection before enrichment | Both domains already follow this pattern partially; expensive company/risk hydration must run only for the selected page. |
| Keep exact totals and deterministic offset pagination | These are current API/UI contracts and already have deep-page assertions. |
| Use one response-envelope statement for comparison target, live page total and page | It makes target authorization, live cohort membership and pagination total share one database snapshot. The anomaly's stored `group_size`, average, standard deviation and z-score remain calculation-snapshot statistics; `page.total_count` is the exact live total for the caller's scope. |
| Use concrete layered deadlines | Default budgets are PostgreSQL/service 2.0s, Go RPC 2.25s, frontend server-function 2.5s and browser terminal state 3.0s; the existing infrastructure timeout remains outermost. Shorter inherited deadlines always win. These are configurable safety ceilings after the query meets P95 <=1s, not substitutes for the SLO. |
| Require query evidence before migrations | The existing large-table indexes do not obviously match the production predicates; replica plans decide between a narrow index and query rewrite. If neither meets the SLO, implementation stops for a separate projection/API plan. |
| Keep secondary fixes evidence-gated | Five secondary RPCs had only one cold observation; changing schema before repeated samples risks solving noise. |

---

## Open Questions

### Resolved During Planning

- **Does the one-second target include cache misses?** Yes. Cache hit/miss/bypass must report fresh `http` timing; warm P95 is the release gate and cold misses are reported separately rather than ignored.
- **How should an out-of-range page behave?** Preserve the current contract: return the requested empty page with truthful totals.
- **How should a region-scoped user see an out-of-scope anomaly?** Return the existing not-found behavior, while feature-access denial remains a permission error.
- **Should an expensive read retry automatically?** No. The user receives one bounded request and an explicit retry action.
- **Should every indicator-exclusion combination get its own index?** No. Preserve the dynamic branch and use indexes only for evidence-backed common access paths.

### Deferred to Implementation

- **Which comparison index is selected?** Decide after identical-parameter plain production plans and replica `ANALYZE, BUFFERS` evidence. This plan permits only an evidence-backed indexed live-query strategy. A maintained projection would change ownership, generation consistency, storage and refresh semantics and therefore requires a separate plan if indexed live access cannot meet the SLO.
- **Which secondary RPCs require code or schema changes?** Decide after 30-sample representative distributions separate cold cache misses from stable query latency.
- **Whether company-name search needs a text-search index:** decide from replica plans for common and rare Cyrillic names, including index size and write cost.

---

## High-Level Technical Design

> *This illustrates the intended approach and is directional guidance for review, not implementation specification. The implementing agent should treat it as context, not code to reproduce.*

```mermaid
flowchart TB
    Browser[Browser flow] --> ServerFn[TanStack server function]
    ServerFn --> RPC[Connect RPC with layered deadline]
    RPC --> Branch{Workload branch}
    Branch --> Search[Exact / prefix / name / empty ranking]
    Branch --> Comparison[Unrestricted / region-scoped comparison]
    Search --> Page[Select ordered page and exact total]
    Comparison --> Page
    Page --> Hydrate[Hydrate only page rows]
    Hydrate --> Timing[Server-Timing and structured duration]
    Timing --> Guardrail[30-sample replica SLO guardrail]
```

---

## Dependencies / Prerequisites

- A named database/platform owner must provision and attest an immutable production-sized dev/replica snapshot before U1 starts. Attestation includes schema, index definitions, statistics freshness, relevant PostgreSQL settings, data cardinality/skew, safe lifecycle database access, monitoring visibility and permission to create/drop experimental indexes on that disposable replica.
- If the representative environment is unavailable or materially diverges from production, implementation stops after harness work; U2/U3 physical design and all production migrations remain No-Go.
- R6 prohibits **production** index construction before evidence. Candidate indexes may be created experimentally on the safe replica, or evaluated with approved hypothetical-index tooling, to prove planner selection, runtime benefit, size and operational cost.
- A security owner must decide whether region-scoped users are authorized to receive national calculation-snapshot aggregates before U3 rollout. The default is fail closed: no production widening while this decision is unresolved.

---

### Implementation evidence update — 2026-07-16

The environment gate was explicitly overridden by the operator for a bounded
production maintenance investigation with downtime permitted and no data
removal. The selected indexes were built concurrently and validated in the
production catalog; the API was restored healthy on the previous image after
maintenance. National company-search cells and unrestricted comparison page 1
have sub-second single-execution database plans and exact reference-row
comparisons. This is not acceptance evidence: the new code is not deployed and
the mandatory 30-attempt replica run has not occurred. Region-scoped comparison
remains blocked because its exact count exceeded 30 seconds; an experimental
407 MB covering index did not help and was removed.

## Implementation Units

```mermaid
flowchart TB
    U1[U1 Evidence and characterization]
    U2[U2 Company search]
    U3[U3 Comparison]
    U4[U4 Backend containment]
    U5[U5 Secondary endpoint triage]
    U6[U6 Severe rollout and verification]
    U7[U7 Secondary rollout]
    U9[U9 Browser recoverability]
    U1 --> U2
    U1 --> U3
    U1 --> U5
    U2 --> U4
    U3 --> U4
    U4 --> U9
    U2 --> U6
    U3 --> U6
    U4 --> U6
    U9 --> U6
    U5 --> U7
```

- [ ] U1. **Freeze representative fixtures and close latency-test blind spots**

**Goal:** Produce comparable before/after evidence and make the two failing browser/API paths impossible to omit from the performance suite.

**Requirements:** R1, R3, R5

**Dependencies:** Attested representative snapshot and owners from Dependencies / Prerequisites

**Files:**
- Modify: `src/frontend/e2e/search-performance.spec.ts`
- Modify: `src/frontend/e2e/support/env.ts`
- Modify: `src/frontend/.env.e2e.example`
- Modify: `docs/api-latency-slo.md`
- Test: `src/frontend/e2e/support/security.test.ts`

**Approach:**
- Add snapshot-specific fixture inputs for a high-cardinality unit anomaly and any required deep-page anchors without embedding production identifiers in source.
- Sample company search independently for empty top-by-count, empty top-by-risk, exact BIN, numeric prefix, common/rare name and exclusion variants. Move the empty bootstrap under an explicit timing assertion.
- Sample unrestricted comparison page 1 and a deep page. Exercise region-scoped SQL with the same fixture on the replica even if the current dedicated browser principal is national.
- Separate **pre-fix characterization** from **post-fix acceptance**. Characterization uses a small bounded sample, records successful duration versus deadline-censored calls, and stops at a declared safety ceiling so the known two-minute query is not repeated 30 times. Acceptance runs only after the candidate fix and uses exactly 30 post-warm-up attempts per required workload cell; any unexpected error, deadline, missing or malformed timing header fails the cell and is never replaced by an extra successful attempt.
- The mandatory 30-attempt acceptance cells supported by the current national E2E principal are: exact BIN, numeric prefix, name, empty count/no-exclusions, empty risk/no-exclusions, representative count/with-exclusions, representative risk/with-exclusions and unrestricted high-cardinality comparison page 1. Region-scoped high-cardinality comparison remains mandatory replica plan/correctness evidence and becomes its own 30-attempt cell only when a dedicated scoped principal is provisioned. Other cohort sizes, deep/beyond-last pages, wildcard cases and exclusion combinations are correctness/plan fixtures unless U1 evidence promotes them to a separate latency cell.
- Keep cache/request classes separate: authenticated bypass, public cold miss, public warm hit, database-warm execution and declared cold/read-pressure characterization are never aggregated into one percentile. Record browser elapsed time separately.
- Capture production plain plans and replica `EXPLAIN (ANALYZE, BUFFERS)` using identical parameters, snapshot, statistics, prepared-plan mode, cache policy and concurrency. Store conclusions, not sensitive payloads, in the SLO record.
- Freeze ordered IDs and exact totals for every fixture so rewrites can be checked for semantic equivalence.

**Execution note:** Characterization-first. Do not change query shape until the baseline assertions and fixture outputs exist.

**Patterns to follow:**
- Environment validation and credential isolation in `src/frontend/e2e/support/env.ts`.
- Percentile collection and inventory annotations in `src/frontend/e2e/search-performance.spec.ts`.
- Evidence boundaries documented in `docs/api-latency-slo.md`.

**Test scenarios:**
- Happy path: each search branch returns the frozen total and ordered page while emitting exactly one timing sample per request.
- Edge case: empty query under both sorts and with exclusions remains timed, deterministic and nonempty where the fixture declares data.
- Edge case: exact BIN, prefix, literal `%_`, common name, rare name, first/deep/beyond-last page preserve totals and order.
- Integration: small, median, P95-cardinality and largest comparison cohorts return the frozen anomaly, total and ordered page for first, middle, near-last and beyond-last pages.
- Integration: characterization records deadline-censored calls without pretending they are successful latency samples; post-fix acceptance rejects any censored or missing timing sample.
- Error path: the latency runner rejects missing fixture IDs, production-labelled environments, known production tunnels, insufficient acceptance sample counts and mutation-enabled configurations.

**Verification:**
- The severe endpoints fail the pre-fix guardrail for the measured reason, not setup or authentication.
- Before evidence identifies dominant plan nodes, actual/estimated rows, loops, heap blocks, temporary bytes, sort method/memory, source-scan execution count, generic/custom prepared-plan behavior and whether each expected index is selected.

---

- [ ] U2. **Optimize company search by workload branch**

**Goal:** Bring empty ranking and all direct search branches below the one-second P95 without changing search semantics.

**Requirements:** R1, R3, R6

**Dependencies:** U1

**Files:**
- Modify: `src/backend/queries/company_indicators.sql`
- Modify: `src/backend/internal/service/company_indicators/store/search_companies.go`
- Test: `src/backend/internal/service/company_indicators/store/search_companies_test.go`
- Test: `src/backend/internal/service/company_indicators/store/risk_label_params_test.go`
- Test: `src/backend/internal/service/company_indicators/search_companies_validation_test.go`
- Conditional create: `src/backend/migrations/<new timestamp>_company_search_performance_indexes.sql`
- Test: `src/backend/internal/db/schema_test.go`

**Approach:**
- Retain specialized exact-BIN, prefix and name statements, and make empty ranking explicit across four logical workloads: count/no-exclusions, risk/no-exclusions, count/with-exclusions and risk/with-exclusions. Repository dispatch must keep common fast paths free of runtime exclusion expressions.
- Treat `(bin, pid)` as result identity. For empty search, select the ordered `(bin, pid)` page before localized-name hydration without changing multiplicity or tie ordering when one BIN has multiple company rows.
- Use stored `analytics_company_indicator_counts.total_count` only if its generation SQL and search ranking share one structurally identical database definition and refresh/readiness tests enforce that invariant, including nonzero joint-bidder pair/triple data. Otherwise retain and optimize the current expression. A maintained search-ranking aggregate is outside this plan and requires a separate lifecycle/consistency plan if exact live ranking cannot meet the SLO.
- For exact/prefix/name search, match `(bin, pid)` identities first, compute the exact total once, select the deterministic page, then join indicator counts, risk labels and localized names only for page rows where the selected plan permits it.
- Keep dynamic exclusions correct. If their full-set ranking remains expensive, optimize the shared filtered candidate set; do not create an index per exclusion combination.
- Build candidate indexes only on the disposable/safe replica first. Add a production migration only after identical-parameter replica plans prove selection and benefit. Candidate text/ranking indexes are separate concurrent migrations with explicit ready/valid checks and forward-repair paths.
- Preserve final tie-breakers (`name_ru`, BIN and PID after requested ranking fields) and current empty-page behavior.
- Falsification gate: if any required branch/exclusion workload cannot meet the SLO with exact totals inside approved resource ceilings, stop U2 and open a separate product/API or maintained-ranking-aggregate decision; do not hide the failure with page-only timing or estimated totals.

**Execution note:** Start from frozen result tests, then change one search branch at a time and compare its plan before moving to the next.

**Patterns to follow:**
- Branch dispatch in `src/backend/internal/service/company_indicators/store/search_companies.go`.
- Page-before-hydration SQL used elsewhere in `src/backend/queries/company_indicators.sql`.
- Exact catalog-validation rigor in `src/backend/migrations/20260716130002_unload_creation_notification_index.sql`, while explicitly avoiding its pre-drop pattern for healthy existing latency indexes.

**Test scenarios:**
- Happy path: empty top-by-count and top-by-risk return the same frozen first/deep pages and totals before and after the rewrite.
- Happy path: exact 12-digit BIN returns only that BIN; numeric prefix returns only matching prefixes; Cyrillic name search returns the frozen result set.
- Edge case: no exclusions, each individual exclusion, representative multiple exclusions and all exclusions preserve current API behavior.
- Edge case: tied total/risk scores, duplicate names and multiple company rows per BIN remain stable across repeated pages with no expansion or overlap.
- Edge case: literal `%`, `_` and `\\` remain escaped; a beyond-last page is empty with the exact total.
- Error path: cancelled or deadline-exceeded database calls return the existing internal error mapping and stop query work.
- Integration: generated sqlc code maps the rewritten one-row-empty and populated result shapes without losing `result_count`.

**Verification:**
- Every logical search workload has an after plan showing bounded page hydration and no repeated per-row aggregate; stored-total substitution has a zero-row semantic mismatch proof.
- On the immutable snapshot, every branch meets P95 <=1,000 ms and returns frozen totals/IDs.

---

- [ ] U3. **Bound unit-price comparison candidate work**

**Goal:** Return a comparison page in under the SLO for both unrestricted and region-scoped access without scanning or hydrating unrelated contract plans.

**Requirements:** R1, R3, R4, R6

**Dependencies:** U1

**Files:**
- Modify: `src/backend/queries/risk_indicators.sql`
- Modify: `src/backend/internal/service/risk_indicators/service.go`
- Modify: `src/backend/internal/service/risk_indicators/queries_sqlc.go`
- Test: `src/backend/internal/service/risk_indicators/service_test.go`
- Test: handler/Connect integration tests under `src/backend/internal/app/risk_indicators/`
- Conditional create: `src/backend/migrations/<new timestamp>_unit_quantity_comparison_performance_indexes.sql`
- Test: `src/backend/internal/db/schema_test.go`

**Approach:**
- Replace the three repository calls with one response-envelope statement. It must return target anomaly fields and exact live `page.total_count` even when the requested page has no positions, expose an explicit `has_position` discriminator for sqlc mapping, and return no envelope when the authorized target is missing.
- Compute unrestricted and region-scoped page totals from the same live candidate relation used by the page. Keep the anomaly's stored `group_size`, average, standard deviation and z-score as calculation-snapshot statistics; do not overwrite them with a scoped live count.
- Preserve cohort semantics: same TRU code, unit code and contract financial year, root/base contract constraints, active/nondeleted positive-quantity and positive-amount rows.
- Freeze the exact current ordering contract: `suspicious DESC`, computed `unit_price DESC`, `contract_plan_id`, then `contract_id`, including numeric cast/null behavior. Select the page before localized company hydration.
- Compare candidate-sharing shapes on the replica: materialized candidate relation, inlined/recomputed relation, count plus page subqueries and window count. Accept only a plan with one bounded source scan, no material temp spill and quantitative heap/read limits for each fixture.
- Use replica evidence to choose a narrow live-query index that avoids `DataFileRead`. Measure the before/after plan and write-path impact for `ListUnitQuantityAnomalies` as part of this gate because it shares the indicator table and indexes. A maintained projection is outside this plan; if indexed live access cannot meet the SLO, stop and produce a dedicated projection plan covering generation identity, atomic publication, rebuild, retention and storage.
- Do not substitute `contract_plans.pln_point_year` for `contracts.fin_year` unless fixture equivalence and domain tests prove they are interchangeable.
- For scoped callers, require both `unit_quantity_anomalies.region_id` and the current source contract region to be allowed before returning the envelope; source absence or any disagreement outside scope maps to not found. Candidate rows use the same trusted live-contract scope.
- Resolve the prerequisite authorization decision for stored calculation-snapshot aggregates. If national group size/average/stddev/z-score are not authorized, expand U3/protobuf/frontend scope to recompute or suppress them consistently before rollout; do not ship a partial field-by-field reinterpretation.
- Ensure trusted context-derived region predicates constrain target lookup, live count and page candidates identically, including NULL, empty, single and multiple region sets.

**Execution note:** Preserve query semantics with characterization fixtures before combining statements or changing physical access.

**Patterns to follow:**
- Response-envelope mapping used by company-search queries that preserve totals when a page is empty.
- Exact ordering and page-before-company hydration in `src/backend/queries/risk_indicators.sql`.

**Test scenarios:**
- Happy path: unrestricted first/middle/near-last pages return the frozen live total, suspicious row and exact order while retaining calculation-snapshot statistical fields.
- Happy path: region-scoped response returns only allowed contracts and an exact scoped `page.total_count`; anomaly statistical fields preserve their documented calculation-snapshot meaning.
- Edge case: tie-heavy unit prices preserve `contract_plan_id` then `contract_id` ordering across adjacent pages with no overlap.
- Edge case: an empty beyond-last page still returns the anomaly envelope and exact live total; a hidden, stale or out-of-scope anomaly returns no envelope and maps to not found.
- Edge case: NULL/unrestricted, empty, one-region, multi-region and duplicate-region principals pass through the Connect handler to the database correctly; both snapshot and current source-contract regions must be allowed, and drift/absence remains indistinguishable from not found.
- Security: missing, hidden, stale and out-of-scope IDs share the same Connect code/body/header contract; repeated timing observations show no material enumeration oracle. Region-scoped aggregate fields match the prerequisite authorization decision.
- Edge case: candidates whose amount comes from `amount`, `sum1` and `price * count`, plus zero/null/deleted/inactive rows, preserve inclusion semantics.
- Error path: target/count/page/hydration cancellation is propagated and wrapped with the correct operation context.
- Integration: small, skewed and largest representative groups meet the SLO without temporary-file spill, repeated source scans or unbounded heap reads; `ListUnitQuantityAnomalies` retains its frozen plan/results and does not regress above its baseline P95.

**Verification:**
- Replica plans show one bounded live-cohort scan, exact page totals and hydration of at most the requested page.
- The combined repository interface removes the old lookup/count/list calls without losing beyond-last envelopes or not-found behavior.
- Region authorization and page totals remain correct, and representative P95 is <=1,000 ms.

---

- [ ] U4. **Contain severe reads with backend budgets**

**Goal:** Prevent future query regressions from consuming a PostgreSQL connection for minutes and return one controlled timeout without automatic backend retry.

**Requirements:** R2, R8

**Dependencies:** U2, U3

**Files:**
- Modify: `src/backend/internal/app/company_indicators/search_companies.go`
- Modify: `src/backend/internal/app/risk_indicators/get_unit_quantity_anomaly_comparison.go`
- Conditional modify: shared request-budget helper under `src/backend/internal/tools/handlers/` only if the audited handlers would otherwise duplicate policy
- Test: matching helper/handler tests under `src/backend/internal/tools/handlers/`, `src/backend/internal/app/company_indicators/` and `src/backend/internal/app/risk_indicators/`

**Approach:**
- Audit existing PostgreSQL, HTTP, Connect and inherited-context deadlines before adding an abstraction. Configure PostgreSQL/service at 2.0s and Go RPC at 2.25s; a shorter caller deadline always wins.
- Enable endpoint budgets only after optimized queries meet the one-second SLO. Map controlled deadline expiry to one stable retryable Connect error before the frontend server-function budget.
- Ensure pgx receives context cancellation, verify PostgreSQL work termination, cancellation completion time and connection reuse, and do not infer success merely from absence of long application logs.
- Introduce a shared helper only if both handlers need identical nontrivial deadline/error policy after the audit.

**Test scenarios:**
- Happy path: both optimized endpoints complete normally inside the SLO and do not consume the safety budget.
- Error path: a 2.0s database/service deadline cancels PostgreSQL work; the RPC returns once by 2.25s with the controlled error and no retry.
- Edge case: an inherited deadline shorter than 2.0s wins and retains safe error mapping.
- Integration: the cancelled connection returns to the pool and serves a subsequent request successfully.

**Verification:**
- No severe RPC continues past 2.25s in controlled backend tests, PostgreSQL work is gone, and the database session is reusable.

---

- [ ] U9. **Make search and comparison failures recoverable in the browser**

**Goal:** Show the correct latest data or an actionable localized failure within three seconds without claiming database cancellation the deployed frontend transport cannot prove.

**Requirements:** R2, R8

**Dependencies:** U4

**Files:**
- Modify: `src/frontend/src/lib/api/company-indicators.ts`
- Modify: `src/frontend/src/lib/api/indicators/risk-indicators.ts`
- Modify: `src/frontend/src/routes/_auth/indicators/-company-search-list.tsx`
- Modify: `src/frontend/src/routes/_auth/indicators/-company-search-list-results.tsx`
- Modify: `src/frontend/src/routes/_auth/indicators/-company-search.config.ts`
- Modify: `src/frontend/src/components/indicators/unit-quantity-comparison-dialog.tsx`
- Modify: `src/frontend/messages/ru.json`
- Modify: `src/frontend/messages/kk.json`
- Modify: `src/frontend/messages/en.json`
- Test: `src/frontend/src/components/indicators/unit-quantity-comparison-dialog.browser.test.tsx`
- Test: `src/frontend/e2e/company-search.spec.ts`
- Test: `src/frontend/e2e/admin-risk-indicators.spec.ts`

**Approach:**
- Use a 2.5s frontend server-function budget and a 3.0s browser terminal-state assertion, leaving margin after the 2.0s/2.25s backend budgets.
- Audit whether React Query `AbortSignal` survives the deployed TanStack server-function request and Connect call. If integration proves the full chain, cancel on modal close, route unmount and superseding parameters; otherwise use request-generation guards for stale-response suppression and rely on U4 backend deadlines for database termination. Do not describe response suppression as cancellation.
- Disable automatic retries. Both surfaces expose one explicit localized retry action that starts exactly one request and is disabled/announced while retrying.
- Define search states: initial loading, refreshing with labelled/`aria-busy` prior rows, invalid query, no enabled indicators, zero results, controlled timeout, other recoverable error and retrying. A failed newer query never presents prior rows as its settled result.
- Define modal states: loading with anomaly summary, populated success, truthful empty success, controlled timeout, other recoverable error and retrying. Closing/reopening the same anomaly may show valid five-minute cached success while revalidating, but failed or superseded rows are never silently reused.
- Keep Russian, Kazakh and English copy complete whether a state uses Paraglide or `COMPANY_SEARCH_COPY`; tests fail on missing locale keys.

**Patterns to follow:**
- TanStack Query key isolation and placeholder handling in the existing hooks.
- Browser component style in `src/frontend/src/components/indicators/seasonal-contracts-dialog.browser.test.tsx`.
- Paraglide source-message synchronization across Russian, Kazakh and English catalogs.

**Test scenarios:**
- Happy path: empty search reaches a named result/empty locator within 3.0s from debounce completion; comparison reaches a named row/empty locator within 3.0s from opening action.
- Error path: controlled timeout reaches an enabled retry locator within 3.0s, is not rendered as empty, and one retry starts exactly one request.
- Edge case: A→B search supersession, B failure, modal close during A, and reopen with same/different anomaly never settle stale rows under the wrong key.
- Accessibility: loading/refreshing regions expose `aria-busy`, errors are announced, retry/close work by keyboard, focus remains stable, and desktop plus narrow viewport tests pass.
- Integration: if abort propagation is claimed, a browser-triggered abort test proves the signal reaches PostgreSQL; otherwise tests assert only stale suppression plus U4 deadline containment.

**Verification:**
- Explicit 3.0s browser assertions pass without relying on the broader 15/20-second test timeout, and authenticated artifacts are removed after failures.

---

- [ ] U5. **Re-sample and remediate confirmed secondary breaches**

**Goal:** Resolve the remaining audited SLO breaches without turning single cold observations into speculative schema work.

**Requirements:** R7, R5, R6

**Dependencies:** U1

**Files:**
- Modify: `src/frontend/e2e/search-performance.spec.ts`
- Potential modify after evidence: `src/backend/queries/anomalous_prices.sql`
- Potential modify after evidence: `src/backend/queries/company_indicators.sql`
- Potential modify after evidence: `src/backend/queries/joint_bidders.sql`
- Potential modify after evidence: `src/backend/queries/contract_fragmentation.sql`
- Potential modify after evidence: `src/backend/queries/risk_indicators.sql`
- Potential modify after evidence: visualization query source under `src/backend/queries/`
- Test: corresponding service/store tests under `src/backend/internal/service/`
- Modify: `docs/api-latency-slo.md`

**Approach:**
- Add explicit 30-sample scenarios for `GetAnomalousPricesYears`, `GetCompanyIndicatorsSummary`, `GetAvailableYears`, `GetContractFragmentationYears`, `ListUnitQuantityAnomalies` and `GetRegionalTrends`.
- Separate public-cache cold miss, warm hit and authenticated/cache-bypass timing where applicable.
- Re-sample `ListUnitQuantityAnomalies` after U3's mandatory compatibility check; if it remains above the SLO, treat its independent list/count root cause here without reopening the already-verified comparison index gate.
- For confirmed distinct-year breaches, prefer narrow partial/index-only scans when the replica plan proves benefit. For regional trends and company summary, fix the underlying aggregation or readiness of existing materialized data before adding another cache.
- Land each distinct root cause as an independently measurable change; endpoints that meet the representative P95 receive documentation only.

**Execution note:** Evidence gate: no query or migration change for a secondary RPC until its 30-sample P95 reproduces above one second.

**Patterns to follow:**
- Public cache hit/miss timing contract in `src/backend/internal/middleware/public_http_cache.go` and its tests.
- Existing year/status partial indexes in `src/backend/migrations/20260715130000_protected_indicator_year_status_indexes.sql`.

**Test scenarios:**
- Happy path: each endpoint returns the same payload across cold miss and warm hit while timing headers reflect fresh work.
- Edge case: empty year sets, current-year filters, region scope and cache invalidation retain existing behavior.
- Integration: any changed query meets P95 <=1,000 ms on its representative fixture and has a before/after plan.
- Operational: a cache hit cannot make an unbounded cold query appear compliant in the evidence report.

**Verification:**
- Every secondary endpoint is classified as fixed, compliant without change, or explicitly deferred with measured evidence and owner.

---

- [ ] U6. **Roll out with database and application guardrails**

**Goal:** Deploy the performance changes without unsafe locks, disk exhaustion, replica lag or semantic drift.

**Requirements:** R1, R3, R5, R6, R8

**Dependencies:** U2, U3, U4, U9

**Files:**
- Modify: `docs/api-latency-slo.md`
- Modify when migrations exist: relevant new files under `src/backend/migrations/`
- Test: `src/backend/internal/db/schema_test.go`
- Test: `src/frontend/e2e/search-performance.spec.ts`

**Approach:**
- Require a signed preflight record for each new index: exact table/write rate, expected index and temporary build size, build duration, minimum disk headroom, maximum WAL growth, replica lag, lock wait, CPU/I/O, temp bytes, pool utilization and API error rate, observation window, monitoring access and named cancellation/rollback owners. Undefined or unobservable thresholds are No-Go.
- Reconcile estimated build duration with the migrator statement timeout. A build that cannot fit the normal bound needs an explicitly approved, still-bounded migration window before execution.
- Put one large concurrent index in each idempotent `NO TRANSACTION` migration. Preserve an already valid matching index; fail closed on a mismatched same-name artifact; never pre-drop healthy capacity. Validate schema/table, access method, ordered keys/expressions, predicate, uniqueness, included columns and `indisready`/`indisvalid`.
- Treat interrupted-build cleanup as a forward repair. Classify the artifact as absent, valid or invalid, record ownership and retry preconditions, and never invoke an automatic down migration merely because the planner does not select the index.
- Run the bounded locked migrator while the old API remains serving. Track concurrent-build progress, disk/WAL/lag/locks and buffer-cache recovery. Stop before workload replacement if any threshold is crossed, the artifact is invalid or the identical-parameter plan does not select it for first and deep pages.
- Deploy the smallest supported canary and send one approved low-rate correctness probe for every mandatory cell, including region-scoped/high-cardinality comparison and exclusion-aware search. Repeated synthetic timing and load remain replica-only. Before widening, every probe must be correct and <=1,000ms, all passively observed canary calls must have zero unexpected errors/timeouts or >1,000ms completions, and resource thresholds must remain green for at least 15 minutes. Compute production P95/P99 only after passive per-workload observations reach the declared sample minimum; until then label production SLO evidence provisional rather than substituting replica numbers. Recheck at +1h, +4h and +24h.
- Define a production-derived concurrency matrix before approval: request mix, client count/arrival pattern, steady-state duration, zero unexpected errors, per-scenario P95/P99, pool checkout latency, active waits, CPU/read throughput/cache-hit ratio/temp bytes and cancellation completion. Never aggregate fast and slow branches into one percentile.
- Pre-authorize an index-specific emergency path before build: numeric harm triggers, owner, dependency checks, bounded concurrent-drop operation and explicit choose-cancel/retain/drop criteria. For application regressions, roll back application first and drain new-binary sessions. For index-caused database harm, the pre-authorized concurrent removal may proceed after dependency checks rather than waiting for a new approval during the incident.

**Patterns to follow:**
- Deployment and migration rules in `AGENTS.md` and `src/backend/AGENTS.md`.
- Readiness/catalog validation pattern in `src/backend/migrations/20260716130002_unload_creation_notification_index.sql`.

**Test scenarios:**
- Migration: clean apply, valid matching-index reuse, mismatched/invalid artifact fail-closed behavior, interrupted-build forward repair and separately approved concurrent removal.
- Correctness: frozen totals and ordered IDs match before/after for every severe fixture.
- Load: each declared workload/concurrency cell meets P95 <=1,000 ms with zero unexpected errors and approved pool/database resource ceilings.
- Failure: an aborted/invalid index build leaves the old API serving and blocks the new workload rollout.
- Rollback: prior application version remains compatible with additive schema/index changes.

**Verification:**
- `just release` and `just build` pass after generated artifacts are refreshed.
- Production health is stable through canary and +1h/+4h/+24h checks, every bounded correctness probe and observed severe call is <=1,000ms with no completion beyond the 2.25s RPC budget, and production P95/P99 is recorded only for cells with enough passive samples; provisional cells stay explicitly labelled. A sanitized deployment record is referenced from `docs/api-latency-slo.md`.

---

- [ ] U7. **Roll out confirmed secondary fixes independently**

**Goal:** Deploy only the U5 remediations that reproduced a stable SLO breach without coupling them to the severe-endpoint release.

**Requirements:** R5, R6, R7

**Dependencies:** U5 and only the specific remediation selected by its evidence gate

**Files:**
- Modify: `docs/api-latency-slo.md`
- Modify when migrations exist: relevant new files under `src/backend/migrations/`
- Test: corresponding backend schema/service tests and `src/frontend/e2e/search-performance.spec.ts`

**Approach:**
- Apply the same preflight, one-index-per-migration, catalog validation, canary, forward-repair and application-first rollback rules as U6.
- Give each independent root cause its own before/after plans, frozen payload checks, scenario percentile and resource budget.
- Do not wait for all secondary endpoints before releasing one proven narrow fix, and do not reopen the severe release when a secondary endpoint is compliant without change.

**Test scenarios:**
- Evidence gate: a compliant secondary endpoint produces documentation only and no migration.
- Migration/load: each selected fix passes its own cold/warm/cache-bypass and concurrency cells without regressing the severe endpoints.
- Rollback: prior binaries remain compatible and any schema cleanup is a separately approved forward operation.

**Verification:**
- Each secondary release has an independent Go/No-Go decision and sanitized evidence record.

---

## System-Wide Impact

- **Interaction graph:** browser hooks -> TanStack server functions -> Connect middleware/time budgets -> Go service/repository -> PostgreSQL plans/indexes -> Server-Timing/E2E guardrail.
- **Error propagation:** PostgreSQL cancellation must remain wrapped with operation context and map to the existing safe Connect error; UI shows a recoverable localized state without leaking SQL or authorization details.
- **State lifecycle risks:** one comparison statement keeps the authorized target, live page total and live positions consistent for that request, while anomaly statistics remain explicitly tied to their calculation snapshot. Company-search analytics and risk materialized data must be at the same readiness level assumed by the query.
- **API surface parity:** protobuf request/response contracts and REST transcoding remain unchanged. Frontend server functions and direct Connect clients must observe the same totals/order/errors.
- **Integration coverage:** query-shape tests cannot prove production-volume latency; replica plans and real-handler timing samples are mandatory.
- **Unchanged invariants:** admin indicator gating, context-derived regions, public-cache rules, exact search totals, deterministic offset pagination, localization and generated-code policy remain intact.

---

## Risks & Dependencies

| Risk | Mitigation |
|---|---|
| Replica snapshot or statistics differ from production | Record snapshot, indexes, stats, settings and parameters; compare production plain plans before approving a rewrite/index. |
| A large concurrent index exhausts disk/WAL or causes lag | Numeric preflight thresholds, one index per migration, named cancellation owner, low-load window, canary, forward repair and separately approved concurrent removal. |
| Query rewrite improves page 1 but regresses deep pages or exclusions | Freeze first/deep/beyond-last pages for every branch and compare exact totals/order. |
| Region-scoped optimization leaks national totals, rows or statistical aggregates | Use one scoped live-candidate statement for rows/page total, require both snapshot and current source regions, and block rollout until national aggregate fields are explicitly authorized or consistently recomputed/suppressed. |
| Hard timeout masks rather than fixes latency | Enable 2.0s/2.25s/2.5s/3.0s safety budgets only after the one-second representative guardrail passes; keep slow-query monitoring. |
| Public cache hides a slow cold query | Report cold misses, warm hits and bypasses separately; do not accept hit-only evidence. |
| Measurement load harms production | Production uses plain plans and bounded observation only; repeated execution runs on immutable dev/replica. |
| Secondary work delays critical fixes | Ship U2/U3/U4/U9 first; U3 owns the mandatory shared-index compatibility check, while U5 changes only reproducible independent breaches and can land separately. |

---

## Success Metrics

- `GetUnitQuantityAnomalyComparison` and every `SearchCompanies` branch: representative `http` server P95 <=1,000 ms, with P50/P99 and sample count recorded.
- Empty company search: local loopback data/error visible within three seconds from debounce completion. Comparison page 1: visible within three seconds from the opening action.
- Every severe production canary correctness probe and passively observed call is <=1,000ms with no request beyond the 2.25s RPC budget and zero unexpected errors/timeouts; production P95 is claimed only after the passive sample minimum is met, otherwise evidence remains provisional.
- Frozen result IDs, totals, sort order and authorization outcomes are unchanged.
- Confirmed secondary breaches either meet the same P95 after a targeted fix or have an explicit evidence-backed follow-up owner.
- No index rollout exceeds numeric approved disk, WAL, lock-wait, build-duration, CPU/I/O, pool or replica-lag thresholds; all canary and +1h/+4h/+24h gates pass.

---

## Phased Delivery

### Phase 1 — Evidence and severe query fixes

- U1, U2 and U3.
- Do not ship migrations before replica plans and frozen-result parity are reviewed.

### Phase 2 — Failure containment and browser behavior

- U4 after severe queries meet the SLO, followed by U9.
- Ship backend containment and browser recoverability with the optimized backend; claim end-to-end abort only if the transport integration test proves it.

### Phase 3 — Severe production verification

- U6 after U2/U3/U4/U9; U5 is not on this release's critical path.

### Phase 4 — Secondary endpoints

- U5 measurement and U7 independent releases by confirmed root cause.

---

## Documentation / Operational Notes

- Update `docs/api-latency-slo.md` with exact fixture classes, characterization versus acceptance modes, before/after plans, per-scenario P50/P95/P99, concurrency, cold/warm/cache-class policy and remaining evidence gaps.
- Retain a sanitized rollout record with commit/migration IDs, owners, snapshot/statistics identity, index definition/size/build impact, frozen-result parity, canary decisions and +1h/+4h/+24h outcomes.
- Never commit production identifiers, cookies, credentials, raw authenticated payloads or sensitive plans containing literals.
- Remove Playwright screenshots/videos/traces after authenticated failures unless they are explicitly retained in an approved secure location.
- Generated sqlc/protobuf files are refreshed through `just`; they are never hand-edited or added when ignored by repository policy.

---

## Sources & References

- `docs/api-latency-slo.md`
- `docs/api-latency-slo-policy.json`
- `src/backend/queries/company_indicators.sql`
- `src/backend/queries/risk_indicators.sql`
- `src/backend/internal/service/company_indicators/store/search_companies.go`
- `src/backend/internal/service/risk_indicators/service.go`
- `src/frontend/e2e/search-performance.spec.ts`
- `src/frontend/src/components/indicators/unit-quantity-comparison-dialog.tsx`
- `src/frontend/src/routes/_auth/indicators/-company-search-list.tsx`
