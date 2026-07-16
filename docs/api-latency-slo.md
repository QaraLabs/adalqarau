# API latency SLO and verification record

## Policy and measurement boundary

All synchronous interactive RPCs and job-start RPCs have a server-processing
P95 target of 1,000 ms. The inventory contains 95 interactive RPCs, one
job-start RPC, and five explicit long-completion exclusions. `CreateUnload` is
the only job-start RPC: the target covers its durable enqueue response, not the
export worker. `GenerateCompanyReport`, `ClearAllExports`, and the three risk
processors that still complete bulk work synchronously are excluded until they
are converted to durable job-start APIs. `ProcessPrePaymentSumMultipliers`
remains interactive because it does not have evidence justifying an exclusion.

The Connect interceptor reports `Server-Timing: app;dur=<milliseconds>` and the
outer HTTP wrapper reports `Server-Timing: http;dur=<milliseconds>` plus
`X-AdalQarau-SLO-Class`. `app` covers handler execution and Connect middleware;
`http` covers the complete server response path through transcoding and public
cache lookup or persistence. Representative SLO assertions use `http` for cache
hits, misses, and bypasses; `app` remains diagnostic detail. Neither measures
DNS, network, proxy, or browser time. Structured request logs also emit numeric
`duration_ms`.

The descriptor-backed manifest in
[`rpc_latency_slo.go`](../src/backend/internal/bootstrap/api/rpc_latency_slo.go)
and the shared
[`api-latency-slo-policy.json`](./api-latency-slo-policy.json) are checked for
exact parity. Go tests compare the policy with the registered services and the
middleware's optional-auth map; the TypeScript specification compares it with
the generated frontend descriptors. Startup and tests fail on an inventory,
class, target, or auth-policy mismatch. The expected policy is 17 services, 101
unary RPCs, a 1,000 ms target, 27 optional-auth procedures, and 74 protected
procedures.

The coverage sweep sends no session to the 74 protected RPCs and requires the
exact 401 response, timing header, and SLO class. It does not invoke the 27
optional-auth handlers because an empty request could execute real reads or
writes; those procedures receive explicit inventory-only rows. All 101 RPCs and
six infrastructure surfaces therefore have evidence rows, but every sweep row
has `sampleCount: 0` and `latencyEvidence: false`. The four targeted
infrastructure surfaces and two streaming exclusions are likewise inventory
only. None of these rows is a latency distribution or an implicit pass.

Representative E2E scenarios execute real authenticated handlers and database
queries after at least five warm-up calls, collect at least 30 measured calls,
record nearest-rank P50/P95/P99 outer HTTP server durations, and fail when P95
exceeds 1,000 ms. Cache hits, misses, and bypasses all use the fresh `http`
duration rather than replaying stored timing or omitting response-critical cache
persistence. Per-test timeouts are derived from the policy target, requested
samples, warm-ups, and one-off setup assertions. The guardrail refuses to run unless the environment
is explicitly labelled `dev` or `replica`, an immutable snapshot identifier and
explicit loopback API URL are supplied, business and MinIO mutations are
disabled, and no known production target or mutation-capable backend command is
configured. A positive region ID and nonempty trade method tied to that snapshot
are also required. The dedicated E2E principal may write only owner, run, lease,
and session lifecycle rows. Setup claims an owner lease, cleanup fails closed if
the run owns any business or object state, and a read-only lifecycle database
cannot start the suite. Credentials and session cookies are not passed to child
processes or logged. The canonical `just api-latency-slo` target validates this
before Playwright can launch a server. Thirty samples are a regression guardrail,
not a production-quality latency distribution.

The severe-path suite has two explicit modes. `characterization` runs exactly
one measured attempt with no warm-up, records successful timing separately from
a deadline-censored call, and never asserts the one-second target. It exists to
capture a bounded before state without repeating a known multi-minute query.
`acceptance` runs exactly 30 post-warm-up attempts per required workload cell;
any error, deadline, or missing timing header fails the cell and is never
replaced by an extra successful attempt.

The runner requires `E2E_SKIP_BACKEND=1` and an empty backend command; the
operator provisions the attested non-production API on the explicit loopback
URL outside Playwright. Loopback alone cannot prove the upstream destination,
so the environment owner must attest that no production tunnel or proxy backs
that URL before the run.

Snapshot-specific fixtures are mandatory for exact BIN, company name, a
high-cardinality unit-price anomaly and its verified minimum group size. A
single JSON manifest freezes each workload's exact total and SHA-256 of ordered
page identities. Company identities hash newline-separated `BIN:PID` values;
comparison identities hash newline-separated `contract_id:contract_plan_id`
values. The harness compares every measured response with that attested
manifest rather than learning expected output from a warm-up.

The acceptance matrix samples exact BIN, numeric prefix, name, empty count/risk
ranking with and without representative exclusions, and unrestricted
comparison page 1 independently. Region-scoped comparison SQL remains mandatory
replica plan/correctness evidence until a dedicated scoped principal exists.
Request/cache classes are reported separately rather than mixed into one
percentile.

## Unary RPC inventory

Unless listed in the class exceptions below, every method in this table is
`interactive` with the 1,000 ms P95 target.

| Service | Count | Methods |
| --- | ---: | --- |
| `AcceleratedPaymentsService` | 4 | `GetAcceleratedPayments`, `GetAcceleratedPaymentsYears`, `GetAcceleratedPaymentsFaktTradeMethods`, `UpdateAcceleratedPayment` |
| `AdminService` | 12 | `GetRecentUserActions`, `DeleteCompanyReport`, `DeleteUnload`, `ClearAllExports`, `GetCompanyReports`, `GetUnloads`, `ListSyncRuns`, `ListSyncTasks`, `RetryDeadLetterSyncTasks`, `SetSyncPipelinePaused`, `ListIndicatorAccessFlags`, `UpdateIndicatorAccessFlag` |
| `AnomalousPricesService` | 4 | `GetAnomalousPrices`, `GetAnomalousPriceComparison`, `GetAnomalousPricesYears`, `UpdateAnomalousPrice` |
| `AuthService` | 7 | `GetCurrentUser`, `SetUserRoles`, `UpdateUserRegions`, `GetUsers`, `DeleteUser`, `UpdateUserName`, `SearchUsers` |
| `CompanyIndicatorsService` | 5 | `GetCompanyIndicators`, `GetCompanyIndicatorsSummary`, `SearchCompanies`, `GenerateCompanyReport`, `ListMyCompanyReports` |
| `ContractFragmentationService` | 4 | `GetContractFragmentations`, `GetContractFragmentationYears`, `GetContractFragmentationFaktTradeMethods`, `UpdateContractFragmentation` |
| `ContractSumIncreaseService` | 5 | `GetContractSumIncreases`, `GetContractSumIncreasesByRootContractIds`, `GetContractSumIncreaseYears`, `GetContractSumIncreaseFaktTradeMethods`, `UpdateContractSumIncrease` |
| `HomeService` | 6 | `GetIndicatorsSummary`, `GetMyTasks`, `GetMyActivity`, `GetRecentDecisions`, `GetAllTasks`, `GetTeamActivity` |
| `JointBiddersService` | 4 | `GetJointBidders`, `GetJointBidderContracts`, `UpdateJointBidder`, `GetAvailableYears` |
| `MinimalDumpingService` | 4 | `GetMinimalDumpingContracts`, `GetMinimalDumpingYears`, `GetMinimalDumpingFaktTradeMethods`, `UpdateMinimalDumping` |
| `PartnershipIntensityService` | 3 | `GetPartnershipIntensities`, `GetPartnershipContracts`, `UpdatePartnershipIntensity` |
| `RiskIndicatorsService` | 18 | `ListIndicatorAccessFlags`, `ListSeasonalYearEndSpikes`, `ListSeasonalYearEndSpikeYears`, `ProcessSeasonalYearEndSpikes`, `UpdateSeasonalYearEndSpike`, `ListDuplicatePlanCosts`, `ListDuplicatePlanCostYears`, `ProcessDuplicatePlanCosts`, `UpdateDuplicatePlanCost`, `ListUnitQuantityAnomalies`, `ListUnitQuantityAnomalyYears`, `ProcessUnitQuantityAnomalies`, `GetUnitQuantityAnomalyComparison`, `UpdateUnitQuantityAnomaly`, `ListPrePaymentSumMultipliers`, `ListPrePaymentSumMultiplierYears`, `ProcessPrePaymentSumMultipliers`, `UpdatePrePaymentSumMultiplier` |
| `SuperDumpingService` | 4 | `GetSuperDumpingContracts`, `GetSuperDumpingYears`, `GetSuperDumpingFaktTradeMethods`, `UpdateSuperDumping` |
| `SuspiciousContractsService` | 5 | `GetSuspiciousContracts`, `GetSuspiciousContractScoreHistory`, `SetContractVerdict`, `GetIndicatorWeights`, `ResetIndicatorWeight` |
| `TelegramService` | 1 | `Connect` |
| `UnloadExcelService` | 5 | `GetUnloadList`, `GetAllUnloadList`, `CreateUnload`, `DownloadUnload`, `CancelUnload` |
| `VisualizationService` | 10 | `GetMarketStats`, `GetTenderCompetition`, `GetTenderDistribution`, `GetIndicatorsByRegion`, `GetIndicatorsByYear`, `GetRegionalTrends`, `GetProcurementByTradeMethod`, `GetHighRiskCobidders`, `GetIndicatorStatusDistribution`, `GetCompanyGraph` |
| **Total** | **101** | **17 services** |

Class exceptions:

- `job_start`: `CreateUnload`. This measures its durable enqueue response, not
  worker completion.
- `long_completion_excluded`: `GenerateCompanyReport`, `ClearAllExports`,
  `ProcessSeasonalYearEndSpikes`, `ProcessDuplicatePlanCosts`, and
  `ProcessUnitQuantityAnomalies`. Their completion/rollback behavior is tested
  separately and is not counted toward the interactive P95.

The six non-unary or non-generated infrastructure surfaces are inventoried
separately: Authula-owned HTTP under its base path, Connect health,
reflection v1, reflection v1alpha, `/short_hash`, and `/health`. Authula,
health, `/short_hash`, and `/health` have the 1,000 ms target. The two reflection
surfaces are streaming exclusions because a completion percentile is not
meaningful. None is falsely counted among the 101 unary RPCs.

## Current representative coverage

The representative E2E suite currently exercises 21 of the 96 RPCs that have
a P95 target: the main list method for each of eight indicator services, three
Home reads, five Visualization reads, two Company reads plus company search,
and two Suspicious Contracts reads. The remaining 75 targeted RPCs have
inventory/header coverage but no representative latency distribution yet,
including the `CreateUnload` job-start response. These are explicit SLO evidence
gaps, not implicit passes.

The final query candidates were measured during an explicitly authorized,
bounded production maintenance window after the API workload was stopped.
Those measurements are single PostgreSQL executions, not P50/P95/P99 and not a
substitute for the 30-attempt replica acceptance run. The optimized application
code has not been deployed; production is serving the previous API image and
was returned to a healthy state after maintenance.

## Before/after evidence boundary

| Surface | Before evidence | After evidence in this worktree | Honest conclusion |
| --- | --- | --- | --- |
| Company search, empty count | The original materialize-and-sort statement took about 14.9 seconds in the maintenance baseline. | The final no-exclusion count plan executed in 305.105 ms. Count-with-contract-sum-increase-excluded executed in 291.381 ms. | Single warm database executions are below one second; P95 remains unproven until acceptance. |
| Company search, empty risk | The original statements took 7.99 seconds without exclusions and 5.63 seconds with contract-sum-increase excluded when observed through the bounded SSH probe. | Final database plans executed in 345.544 ms and 359.217 ms respectively. | Page-1 database work is bounded; these are not percentiles. |
| Company search, direct lookup | Prefix and `Береке` name plans initially executed in 1,566.419 ms and 3,153.820 ms. | With the validated lookup indexes, prefix executed in 37.253 ms, name in 354.219 ms, and exact BIN in 2.079 ms. | All required direct-search plan executions are below one second; API P95 remains unproven. |
| Unit-quantity comparison, unrestricted page 1 | The original statement executed in about 51 seconds for the 95,887-row fixture. | The final semantics-preserving ordered-index plan executed in 779.930 ms under cold read pressure and returned the exact frozen page. | The national page-1 candidate is below one second in this single execution; acceptance is still required. |
| Unit-quantity comparison, region-scoped total | The original shape was unbounded. | The exact scoped count exceeded the 30-second safety limit. An experimental 407 MB contract covering index still took 34.394 seconds and was removed. | This path remains a rollout blocker for scoped users and needs a maintained region/year projection or an approved API decision. |
| Suspicious contracts | A pre-existing plain plan comparison reported page 101 at about 77 times the page-1 estimated cost and 13 correlated hydration subplans. Estimated cost is not elapsed time or a percentile. | Filtering/count/page IDs now share one statement and snapshot; detail, participants, history, and feedback hydrate only page IDs. No representative plan or runtime was captured after the rewrite. | The N-per-candidate hydration shape was removed, but before/after runtime and percentiles remain unavailable. |

Production `EXPLAIN (ANALYZE, BUFFERS)` in this investigation was limited to the
explicitly authorized maintenance window, bounded with statement and lock
timeouts, and used only to select and falsify physical designs. The reported
numbers are isolated plan executions with declared cache conditions; they must
not be described as percentiles. Normal policy remains replica/dev-only for
repeated timings and acceptance sampling. A comparable before/after report must
use identical SQL parameters, data snapshot, indexes, statistics, server
settings, cache/warm-up policy, and concurrency.

The maintenance correctness probes compared the complete reference and
optimized rows, not only hashes. Company empty count/risk pages 1 and 2 matched
exactly with and without the representative exclusion; the risk beyond-last
page retained the exact total and empty-row sentinel. Unit comparison pages 1
and 2 matched exactly, including suspicious placement, numeric values, names,
and ordered identities. These checks cover the selected fixture only and do not
replace snapshot-backed integration tests.

For a safe replica/dev run, retain the complete plan, planning time, execution
time, rows and loops at each node, buffers, temporary I/O, and settings. Run a
declared warm-up, then enough independent samples to report P50/P95/P99 and
sample count. Do not convert PostgreSQL plan cost into milliseconds or a
percentile.

## Correctness proof matrix

The E2E assertions below exist in
[`search-performance.spec.ts`](../src/frontend/e2e/search-performance.spec.ts).
They require configured authenticated frontend/backend/database fixtures and
were discovered but not executed in this worktree.

| Company-search case | Assertion | Current status |
| --- | --- | --- |
| `Береке`, page 1 | Total 605, 20 rows, at least 5 warm-ups and 30 real-handler timing samples with P50/P95/P99 and P95 guardrail | Automated, not run here |
| `Береке`, page 10 | Same total 605, 20 rows, repeated page has identical ordered `(BIN, PID)` tuples, and IDs do not overlap page 1 | Automated, not run here |
| `Береке`, page 31 | Same total 605, 5 rows | Automated, not run here |
| `Береке`, page 32 | Same total 605, empty rows | Automated, not run here |
| Determinism | Repeated page 1 has identical ordered `(BIN, PID)` tuples | Automated, not run here |
| Exact/prefix/literal semantics | Exact 12-digit BIN, numeric prefix, and literal `%_` behavior | Unit coverage passed; E2E automated, not run here |

| Suspicious-contract case | Assertion | Current status |
| --- | --- | --- |
| Page 1 | Exactly 20 rows and total greater than 2,020, proving page 101 exists in the declared fixture | Automated, not run here |
| Page 101 | Exactly 20 rows, exact page-1 total, deterministic repeated IDs, and no page-1 overlap | Automated, not run here |
| Empty later page | Page 2,000,000,000 is empty and retains the exact total | Automated, not run here |
| Date range | A seeded Almaty calendar day returns non-empty rows and every returned timestamp formats to that same Almaty day | Automated, not run here; unit conversion coverage passed |
| Minimum score | Non-empty result and every row has `score >= minScore` | Automated, not run here |
| Risk, status | Non-empty results and every row exactly matches the seeded risk/status | Automated, not run here |
| Customer, supplier | Non-empty results and every row exactly matches the seeded BIN | Automated, not run here |
| Sort | Repeated IDs are deterministic and every row follows `(contract_sum ASC, last_update_date DESC, contract_id ASC)` | Automated, not run here |
| Region, trade method | Explicit snapshot inputs each return a nonempty total strictly below the unfiltered total, preserve total and ordered IDs across a repeated call, and do not reproduce the unfiltered first page | Automated, not run here; the response exposes neither predicate, so per-row predicate assertion is unavailable and SQL predicate coverage remains the complementary proof |

## Query and migration rollout

Three non-transactional migrations introduce the selected latency indexes.
`20260716150000` creates the 2.0 GB ordered partial expression index for live
unit-quantity comparison without substituting `pln_point_year` for contract
financial year. `20260716151000` creates a 560 KB positive-risk ordering index
and a 10 MB expression index for the representative contract-sum exclusion.
`20260716152000` creates an 8.6 MB BIN pattern index, a 15 MB Russian FTS index,
and 28/32 MB Kazakh trigram indexes. Each migration creates concurrently,
removes only invalid/unready retry artifacts before creation, validates exact
catalog structure, and drops concurrently on rollback. The indexes were built
and catalog-validated during maintenance; the migrations remain unapplied in
the migration ledger until the new release is deployed.

One additional index is operational rather than a company-search optimization:
`idx_unload_requests_creation_notification_queue` is a concurrently-created
partial index over unsent notification rows. Notification rollout is split into
three ordered migrations: `20260716130000` adds and catalog-validates columns,
including the safe old-binary sent-marker default on the new column so a normal
modern-PostgreSQL rollout gives historical rows a metadata-backed pre-cutover
marker without rewriting the table; `20260716130001` forward-repairs any null
markers left by a partial or pre-existing schema and asserts that none remain;
and the non-transactional `20260716130002` pre-drops and creates the index
concurrently, then validates its exact ready/valid partial-index definition. Its down path
drops concurrently. API startup separately refuses to serve unless the queue
index is ready, so a skipped or failed concurrent phase cannot silently degrade
the worker query.

Suspicious-contract hydration is bounded to the selected page IDs. Per-contract
participants and verdict history are capped, and indicator feedback selects at
most 501 distinct latest indicators per candidate, returns at most 500, and
fails closed on overflow. The 500 limit is a semantic safety boundary, not a
claim that arbitrarily large feedback sets are fully represented.

The other schema changes are additive or data-readiness repairs:

- The unload creation notification has independent sent, attempt, retry, lease
  expiry/token/owner, and error columns. The migration validates their catalog
  types/nullability, marks every pre-cutover row sent, and gives the sent marker
  a `NOW()` default so an old binary that omits the column does not accidentally
  enqueue work. The new binary explicitly inserts `NULL`. Notification failure
  never increments export attempts or blocks/dead-letters the export. Delivery
  is at least once: a crash after Telegram accepts a send but before the durable
  mark can duplicate it.
- `suspicious_recalculation_state` stores requested and processed generations in
  one validated singleton row. Verdict and weight-reset transactions increment
  the requested generation. A worker captures it before the full recalculation
  pipeline and advances processed generation only after weights, scores,
  history cleanup, and both company-risk view refreshes succeed. A concurrent
  increment therefore remains pending.
- A terminal verdict still recalculates learned weights synchronously. Score
  freshness is eventual by default through the durable generation worker, as is
  score freshness after `ResetIndicatorWeight`; this removes global score work
  from interactive requests. Operators who require the previous terminal
  verdict behavior can set
  `SUSPICIOUS_CONTRACTS_SYNC_SCORE_RECALC_AFTER_VERDICT=1`, which restores the
  synchronous score recalculation and knowingly accepts its latency cost.
- Required indicator-weight rows are seeded idempotently with real timestamps.
  Startup refuses missing/invalid rows, and the GET path performs no repair
  writes or epoch-value synthesis.
- The materialized-view repair migration fails on a missing/wrong relation or
  anything other than the exact public btree, unique, valid, ready,
  non-partial, non-expression index with no included columns and ordered keys
  `company_bin` or `company_bin, period`. It refreshes an unpopulated view,
  verifies `relispopulated` afterward, and otherwise leaves a populated view
  untouched. API startup repeats the same exact
  relkind/population/index-definition checks.

Rollout:

1. Keep the old API serving and run the migrator first. Its defaults bound the
   overall run to 10 minutes, each statement to 5 minutes, and DDL lock waits to
   30 seconds.
2. Observe the notification DDL phase, then the forward-repair phase, then the
   separately non-transactional concurrent-index phase. Verify the column
   defaults, zero null pre-cutover markers, and exact ready/valid partial index.
   On a clean schema the marker default avoids a historical-row rewrite. If a
   partially existing column leaves null markers, stop and assess row count,
   WAL capacity, and lock impact before allowing the repair update to proceed.
   Also verify the recalculation singleton, all five timestamped indicator
   weights, and both materialized views with `relispopulated = true` plus their
   exact public btree indexes and ordered keys. If a refresh, backfill, or
   concurrent index operation times out, stop the rollout, retain the old API,
   inspect on a safe replica/dev environment, and retry only in an approved
   low-load window.
3. Roll out the API. Its startup readiness gate prevents serving against empty
   views.
4. Verify inventory startup, timing headers, job-start response behavior,
   notification retry metrics, and representative correctness/SLO tests before
   widening traffic.

Rollback:

1. Roll back the application first.
2. Retain the additive notification columns, recalculation singleton, seeded
   weights, partial queue index, and populated view data. Old binaries ignore
   them, and retaining queued generations avoids losing requested work.
3. If the partial queue index must be removed after every new binary is gone,
   use the migration's concurrent down operation. If a materialized-view refresh
   migration fails, it is not recorded as applied and the new API must remain
   stopped until readiness is restored.
