# Plan 017: Make company investigation context reopenable

> **Executor instructions:** This is a design/spike proposal, not an implemented
> feature or permission to add account storage. Follow the ordered gates below.
> The coordinating reviewer owns the plan index; do not edit it.
>
> **Drift check:** Run `git diff --stat 8384a68b..HEAD -- src/frontend/src/routes/_auth/indicators src/frontend/src/lib/api src/frontend/src/lib/company-search-context.ts src/frontend/src/lib/company-search-context.test.ts src/frontend/messages src/backend/internal/service/company_indicators`.
> Compare changed code with the excerpts below before editing. This proposal was
> written independently from three OPEN PRs; none is assumed merged. Reconcile
> their final behavior, update this plan's baseline, and obtain review before
> executing against drifted code.

## Status

- **Priority:** P3, product direction; separate from correctness fixes.
- **Effort:** M for the recommended URL slice including authorization regression
  verification; L if account-owned persistence is selected instead.
- **Risk:** MED, because context restoration crosses authorization and cache state.
- **Category:** direction.
- **Planned at:** `8384a68b`, 2026-09-06.
- **Status:** DESIGN PROPOSED; product decisions below remain open.
- **Depends on:** [PR 449](https://github.com/QaraLabs/adalqarau/pull/449)
  (filter preservation), [PR 446](https://github.com/QaraLabs/adalqarau/pull/446)
  (authorization cache invalidation), and
  [PR 447](https://github.com/QaraLabs/adalqarau/pull/447)
  (regional company analytics/report authorization). Verify final code and tests,
  not just PR titles or merged status. The URL slice must not absorb these fixes.

## Why this matters

An analyst can choose a company, year, and indicator, but the current URL cannot
reopen that complete view. A browser bookmark already supplies naming, folders,
and deletion; completing the route state can solve the revisit problem without a
new database feature. The [roadmap](../docs/community/ROADMAP.md) lines 18–19 names
saved investigation context and reusable filters as direction, without requiring
an account library, sharing, notes, or a delivery date.

The recommendation is **bookmarkable context plus a localized hint to bookmark
the page**. It meets repeatable navigation on a browser profile. It does **not**
meet a stricter requirement that the context itself be private to an application
account. Explicitly accept that distinction before implementation; if account
privacy is mandatory, stop and refine option C instead.

## Current state and constraints

Read [README](../README.md), [CONTEXT](../CONTEXT.md), and
[frontend instructions](../src/frontend/AGENTS.md) before implementing.
CONTEXT requires: “Region and role access come from authenticated context, never
from trusted request fields.” Risk indicators remain signals for human review.
The existing product direction is authenticated read-only analytics and exports;
this proposal does not reinstate investigation workflow writes.

All excerpts below were read directly at the stated baseline. File paths are
relative to the repository root.

1. `src/frontend/src/routes/_auth/indicators/company-search.tsx:15` validates:

   ```ts
   validateSearch: z.object({
     bin: z.coerce.string().optional(),
     tab: z.coerce.string().optional(),
     query: z.coerce.string().optional(),
     page: z.coerce.number().int().positive().optional().catch(undefined),
     sort: z.coerce.number().int().optional().catch(undefined),
     indicators: z.coerce.string().optional(),
     minimumSignals: z.coerce.number().int().min(0).optional().catch(undefined),
   }),
   ```

   `handleTabChange` and `openCompanyIndicators` reconstruct the search object
   without `minimumSignals`; PR 449 owns that correction. `updateSearch` already
   preserves previous search state. `page` belongs to the company list.

2. `src/frontend/src/routes/_auth/indicators/-company-indicators.tsx:25`:

   ```ts
   export function CompanyIndicatorsTab({ initialBin }: { initialBin: string }) {
     const locale = getLocale();
     const [bin, setBin] = useState(initialBin);
     const [page, setPage] = useState(1);
     const [year, setYear] = useState(DEFAULT_COMPANY_YEAR);
     const [selectedCardKey, setSelectedCardKey] = useState<string | null>(null);
   ```

   `handleBinChange` debounces local BIN state for 500 ms. Neither typed BIN nor
   year, detail page, or selected card is written back to the route. Therefore
   blindly bookmarking the current URL loses meaningful state.
   `-company-search.config.ts:304` owns `CARD_KEY_TO_SORT_INDICATOR` and `:475`
   defines the current-year default and `YEARS`; reuse those semantics.

3. `src/frontend/src/lib/api/company-indicators.ts` owns the existing requests:

   ```ts
   queryKey: privateKey("company-indicators", req),
   queryFn: () => getCompanyIndicators({ data: req! }),
   enabled: !!req && /^\d{12}$/.test(req.bin),
   placeholderData: (prev) => prev,
   staleTime: 2 * 60 * 1000,
   ```

   Detail requests carry BIN, year, indicator type, and pagination; summary
   requests carry BIN/year. Search carries query, indicator subset, minimum
   signals, and sort. Do not save API responses, counts, reports, presigned URLs,
   or cached regional entitlements in a bookmark. The suspicious-contract panel
   currently queries BIN across years: preserving the indicator year must not
   imply that panel suddenly becomes year-filtered.

4. `src/frontend/src/lib/api/validation.ts` supplies `binSchema` (12 digits),
   `yearSchema` (1991 through current year + 1), and bounded input primitives.
   `src/frontend/src/lib/indicator-route-state.test.ts` supplies the test style:

   ```ts
   import { describe, expect, it } from "vitest";
   ```

   Keep nonvisual parsing/transition logic in `src/lib`; infer types from Zod.
   Do not reuse `updateIndicatorSearch` blindly: that helper handles string
   `sort` and one pagination namespace, whereas company search uses numeric sort
   and needs separate list/detail pages. No new dependency is required.

5. `src/frontend/src/routes/_auth/route.tsx` redirects an unauthenticated user to
   login with `redirect: location.href`; participant-only users cannot enter
   company analytics. `src/frontend/src/lib/api/query-keys.ts` already has
   `privateViewerScope` for identity/roles/regions/session revision. PR 446 is
   the dependency for stale private cache handling; do not invent another cache.

6. `src/backend/internal/service/company_indicators/list_my_reports.go:20`:

   ```go
   info, err := contextinfo.GetContextInfo(ctx)
   if err != nil || strings.TrimSpace(info.Username) == "" {
       return nil, apperror.Unauthorized(err, apperror.ReasonUserNotAuthenticated)
   }
   rows, err := s.reportCacheRepo.ListUserReports(ctx, info.Username)
   ```

   Report history is owner-filtered report metadata, not a saved search store.
   Its repository adapter is
   `src/backend/internal/repository/company_indicators/company_report_cache.go`;
   it uses generated `db.ListUserCompanyReports` and contextual Go errors.
   `src/backend/sqlc.yaml` maps queries to generated `internal/db` output.
   Do not repurpose report rows or report retention for preferences.
   The baseline detail service request in
   `src/backend/internal/service/company_indicators/get_company_indicators.go`
   has BIN/year/type/page/limit but no explicit regional field; that is evidence
   to verify PR 447, not evidence that baseline reopening is already safe.

## Options and decision

| Option | What it delivers | Ownership/retention | Cost and limits |
|---|---|---|---|
| A: Complete URL + browser bookmark (recommended) | Reopen chosen BIN/year/card and list filters; browser naming/folders | Browser-profile owner; persists until user deletes it or browser policy removes it | M; no application record, no guaranteed cross-device sync or account privacy |
| B: Browser localStorage saved list | In-app list on one browser | Shared browser origin; partitioning by username is not access control; explicit logout cleanup loses saves | M; adds schema migrations, SSR handling and account-switch leakage risk without reliable account privacy; reject |
| C: Account-owned server records | Private saved list across devices with delete and retention | Authenticated owner in service and every SQL predicate; account deletion policy required | L; new product writes/API/migration and lifecycle support; only if requirement exceeds A |

No schema or RPC is needed for A. Do not create empty backend scaffolding.
If C is chosen, produce a separate reviewed plan before coding: derive owner from
authenticated context, never an `owner` request field; store only validated
BIN/year/indicator/filter fields; add new v1 messages/RPCs additively and a new
forward migration; use service ports, repository sqlc queries, generated types,
and frontend TanStack Query keys. That plan must settle stable user identity,
bounded record counts, owner-only list/read/delete, account deletion and backup
retention, and concurrent saves. Notes, collaboration, sharing, alerts, watchlists,
and saved report payloads are excluded even from C's initial scope.

## Proposed URL contract for A

- Preserve existing `bin`, `tab`, `query`, list `page`, numeric `sort`,
  `indicators` and `minimumSignals` names and existing meanings.
- Add optional `year`, `companyIndicator` (the existing card key), and
  `companyPage` (positive integer capped at 100,000). Do not overload list page
  or indicator subset with detail state.
- Persist the concrete selected year when entering company detail, including its
  default. A bookmark created in December must not silently become next year's
  investigation in January. Historical year within `yearSchema` remains valid
  even if it has left the rolling `YEARS` options; render it as a selected option.
- Allow only known card keys and authorized/available choices from current
  configuration. An unknown/removed card or invalid explicit year/BIN displays a
  localized invalid-context state and suppresses detail requests until corrected;
  do not silently show broader results as if the saved filter still applied.
- Missing fields keep existing defaults for old URLs. Preserve the existing
  distinction between absent list `indicators` (all) and `none` (empty). Preserve
  minimum signals zero. Validate query length (500) and numeric bounds at the
  route boundary as well as the existing server-function boundary.
- URL state contains selectors only, never username, role, access regions,
  tokens, notes, result snapshots, or arbitrary serialized protobuf/JSON blobs.
  Browser history/bookmark sync may reveal company and filter choices. There is
  no claim that those choices are secret. If that is unacceptable, stop A.
- Native browser bookmarks save the committed address. Keep BIN/query draft
  editing local, but after the existing debounce commit valid inputs to the
  route using replace navigation. Explicit year/card/tab actions use ordinary
  navigation; back/forward restores controls and requests without writeback loops.
  Show a localized hint that the address updates after editing, then the user
  can bookmark it with their browser. No fake “Save” button that cannot actually
  create a browser bookmark, and no clipboard permission flow.

## Authorization, stale context and retention

Reopening always uses the current session and the existing authenticated API
path. A URL is neither proof of ownership nor an authorization grant. Do not
restore evidence from storage; new loads refetch current authorized data. In-app
reopening must also revalidate relevant company queries on entry even within
their two-minute stale interval, and must not render previous identity/scope
placeholder data while that check runs. Reuse PR 446's final invalidation model;
if it does not cover this behavior, stop and coordinate a scoped follow-up.

After a region/role change, PR 447 must enforce current scope on summary,
appearances, search, suspicious contracts and report generation independently of
the saved selectors. Display the established denied, unavailable, or empty state
from the current request; never retry without the saved filter to find broader
results. Deleted companies or removed indicators do not resurrect old evidence.
The saved year scopes indicator appearances/summary, not a historical data
snapshot; display existing freshness information without claiming reproducibility
of old counts. Report creation remains a separate explicit operation.

There is no application retention job or DB cleanup for A. Browser deletion and
sync policy determine selector retention; logout clears protected caches per
PR 446 but cannot delete browser bookmarks. Account deletion does not remove
bookmarks from a device. This is a product privacy decision, not an implementation
detail to conceal in the UI. No event logging of BIN/query/bookmark contents.

## Scope

This design PR changes only `plans/017-saved-company-context.md`. It runs no builds
or formatters over source. The index is owned by the coordinator.

After option A approval, the executor may modify only:

- `src/frontend/src/routes/_auth/indicators/company-search.tsx`
- `src/frontend/src/routes/_auth/indicators/-company-indicators.tsx`
- `src/frontend/src/routes/_auth/indicators/-company-indicator-appearances.tsx`
  (only to keep a valid historical selected year visible)
- `src/frontend/src/lib/company-search-context.ts` (new, route schema and small
  state transition functions used by actual callers)
- `src/frontend/src/lib/company-search-context.test.ts` (new)
- `src/frontend/messages/ru.json`, `src/frontend/messages/kk.json`,
  `src/frontend/messages/en.json`

Backend, protobuf, migrations, report-history UI, shared auth cache and sidebar
changes are out of scope. Do not edit generated Paraglide files. Do not put
new strings in the legacy `COMPANY_SEARCH_COPY` map. There is no new form to
justify an abstraction; retain existing accessible controls and shadcn primitives.

## Commands you will need

Run implementation checks from the repository root inside `nix develop`.
Commands come from `justfile`, frontend `package.json`, and CI; they have not been
run for this documentation-only proposal.

| Purpose | Command | Expected |
|---|---|---|
| Environment | `nix develop --command just --list` | exit 0, frontend recipes present |
| Dependencies | `pnpm --dir src/frontend install --frozen-lockfile` | exit 0; lockfile unchanged |
| Narrow unit check | `pnpm --dir src/frontend exec vitest run src/lib/company-search-context.test.ts` | new cases all pass |
| Full unit check | `just frontend-test` | exit 0 |
| Types | `just frontend-type-check` | exit 0 |
| Lint | `just frontend-lint` | exit 0 |
| Required source formatting | `just format` | exit 0; inspect diff for unrelated changes |
| Build | `just frontend-build` | exit 0 |
| Diff hygiene | `git diff --check` | exit 0 |

## Git workflow and steps

Use an isolated `codex/` implementation branch after this proposal is accepted.
Do not merge/deploy. A documentation commit does not mean the feature is done.
Use conventional commits, for example `feat(frontend): preserve company context in URLs`.

### Step 1: Resolve the product and dependency gates

Record the decision on A's browser privacy/retention boundary and confirm the
three dependency PRs. Run `gh pr view 449 --json state,mergeCommit`, and the same
for 446 and 447: require `MERGED` or explicitly reviewed equivalent commits.
Run the drift command above; nonempty results require a reviewed plan refresh.
Do not cherry-pick independent fixes opportunistically.

### Step 2: Make validated route state the committed source of truth

Create the new `src/lib/company-search-context.ts` schema/transition helpers and
their tests. Import the schema into `company-search.tsx`. Route callbacks own
navigation; pass typed state and callbacks to `CompanyIndicatorsTab`. Keep only
uncommitted text and debounce timing local; derive detail requests from committed
validated state. On BIN change reset card and detail page, on year/card change
reset only detail page, and preserve all list filters. Ensure back/forward updates
draft fields without scheduling another navigation; cancel timers on unmount.
Keep valid historical years visible through the existing appearances selector.

Verify: narrow unit command above exits 0; `just frontend-type-check` exits 0.

### Step 3: Explain native saving and verify reopening

Add the localized bookmark hint and invalid-context messaging in all three
message files. Use existing controls, focus states and wrapping layout. No saved
list, backend calls for saving, fake bookmark action, or copy-link feature.
Reopening must fetch through the existing hooks and approved cache/auth model.

Verify: `just frontend-test`, `just frontend-lint`, and
`just frontend-type-check` all exit 0. Run the browser acceptance matrix below
against authorized development fixtures; record PASS/FAIL for every row in the
implementation PR. Missing authorized test accounts is a release blocker, not
permission to create a production bypass.

### Step 4: Finish and bound the rollout

Run `just format`, inspect only task changes, then `just frontend-build` and
`git diff --check`: all must exit 0. If formatting touches unrelated source,
preserve others' work and isolate this task's diff before proceeding. Release via
the normal frontend workflow only after separate authorization. No migration,
feature-flag service, or staged backend deployment is needed for A.

## Test plan and done criteria

Use Vitest's `describe/it/expect` style from
`src/frontend/src/lib/indicator-route-state.test.ts`. Test exported schema and
transition helpers that the route actually calls, not duplicated test logic.
At minimum include named cases:

1. `round trips complete company context`: all URL fields including both pages,
   explicit year/card, query, sort and minimum signals survive a serializer/parser
   round trip using the actual TanStack route encoding.
2. `preserves empty indicators and zero minimum signals`.
3. `resets only detail state when BIN changes`.
4. `preserves list filters through tab and year changes`.
5. `rejects malformed explicit context`: malformed BIN, out-of-range year,
   removed card, oversized query, invalid page and sort.
6. `keeps a valid historical year instead of replacing it with current year`.
7. `keeps old URL defaults when new fields are absent`.

Browser acceptance matrix (the baseline has unit tests, not an established
component/browser test harness; do not add a framework just for this proposal):

| Scenario | Required observable result |
|---|---|
| Type BIN, wait for address update, choose year/card, bookmark, reload | Same controls and request BIN/year/type; current data fetched |
| Back/forward across companies and tabs | Correct controls; no loop; list filters retained |
| Clear all list indicators; reopen | Empty selection remains empty, no all-indicator search |
| Reopen while signed out, then sign in | Login return URL retained; authorized data fetched |
| Reopen under another user or after region reduction | No prior user's/scope's data rendered, including loading placeholders |
| Revoke role/region with warm cache, reenter within two minutes | Fresh authorized request; denied/empty/current scoped response only |
| Removed company/indicator or malformed URL | Clear unavailable/invalid state; no automatic broader query |
| Valid old year no longer in rolling list | Explicit old year visible; no silent replacement |
| Keyboard and narrow viewport | Bookmark hint and correction controls reachable; no page overflow |

Machine-checkable completion requires all of the following:

- [ ] Narrow Vitest command exits 0 and all seven named cases exist and pass.
- [ ] Full test/type/lint/build commands above exit 0.
- [ ] `git diff --check` exits 0.
- [ ] `git diff --name-only <implementation-start-SHA>..HEAD` contains only the
  allowed paths above and this plan if updating status.
- [ ] `git diff <implementation-start-SHA>..HEAD -- src/backend src/protobuf`
  produces no output.
- [ ] Implementation PR contains a completed browser matrix; every result is
  PASS, with no skipped authorization rows. Automated checks alone do not prove
  the account-switch/region-reduction behavior.

## Open decisions and STOP conditions

1. Accept browser-managed selectors and retention, or require account-private
   storage? **Recommend A** for revisit UX. If account privacy is required, STOP;
   option C needs a reviewed schema/API/lifecycle plan and an explicit exception
   to the current read-only product direction.
2. Accept reopening current evidence rather than a saved historical snapshot?
   **Recommend current evidence with existing freshness metadata.** If immutable
   snapshots are required, STOP; report generation is the separate candidate.
3. Accept browser bookmark UI rather than an application saved-items list?
   **Recommend browser UI first.** Cross-device and mobile library requirements
   need evidence before increasing scope.

Also stop if dependencies do not cover current regional authorization, cache
revalidation would need a new auth mechanism, excerpts drift without review,
an allowed-file boundary must be expanded, or a check fails twice after a focused
fix. Report the concrete blocker; do not weaken validation or broaden access.

## Maintenance and rollout notes

Preserve URL field meanings across releases; introducing more indicator cards
must update validation and removed-card behavior together. Browser bookmarks
outlive UI defaults, so never silently reinterpret a saved year or card. Rollback
to the old frontend drops new URL context fields and must be called out in the
release note; there is no persisted application data to migrate or roll back.
Review qualitative analyst feedback on repeat visits before considering C;
do not add analytics that captures BIN/filter choices. This proposal's product
decisions remain unaccepted and must not be written into durable shared memory
as established policy.
