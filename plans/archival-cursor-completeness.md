# Archival cursor completeness investigation

## Finding and evidence

New yearly archival tasks must start at zero unless an actual archival task
already holds their checkpoint. A maximum contract ID is an observation, not
proof that all earlier archival source records have been imported.

- Commit `279075b3f6b4f429a5c45e426c78e461e36d9b29` introduced the maximum-ID
  seed as part of the single-worker archival implementation. The commit and
  current project documentation do not establish a complete-prefix precondition.
  Later commit `b7366e45` (PostgreSQL workload bounding, PR #333) added
  missing-year filtering and a static assertion about evaluating the maximum
  only for missing years; that bounds query work, but adds no coverage proof.
- [`FetchAndSaveContractsPage`](../src/backend/internal/service/contract/fetch_contracts.go)
  saves a `lastUpdateDate`-filtered selection using the same `SaveContracts`
  path as `FetchAndSaveArchivalContractsPage`.
- The [adapter](../src/backend/internal/adapter/goszakup/procurement.go) sends
  ordinary requests to `Contract` and archival requests to `ObContract` with
  `finYear` and `after`. Local row IDs alone provide no completeness certificate
  for that separate source traversal.
- [Worker composition](../src/backend/internal/bootstrap/syncworker/syncworker.go)
  starts incremental and archival loops independently. There is no prerequisite
  that ensures a complete archival sweep before a filtered import.
- [`EnsureArchivalContractSyncTasks`](../src/backend/queries/syncpipeline.sql)
  previously used `MAX(contracts.id)` for a missing year. The integration test
  explicitly expected this optimization but did not test coverage below it.

A reachable state is a filtered import containing only ID 21 for a year before
that year's archival task exists. If the archival source has IDs 12 and 21,
starting after 21 omits 12 and an empty page can mark the task completed.
The [isolated integration fixture](../src/backend/internal/service/syncpipeline/syncpipeline_integration_test.go)
models this page with a two-row SQL source, checks recovery of 12, and retains
both an existing running checkpoint (888) and a completed checkpoint (777)
under concurrent ensure calls. This is a deterministic source simulation;
it does not measure production incidence or claim upstream IDs are contiguous.

## Correction and deployment scope

Seed only new tasks at zero. Keep `ON CONFLICT (fin_year) DO NOTHING` and all
lease, checkpoint, retry, and completion behavior. Existing task rows, including
completed rows, retain their durable progress. No migration or automatic reset
is included. Reusing the maximum was rejected because neither a row count nor
a maximum establishes which archival source pages have completed.

New tasks may replay already imported records. Existing snapshot upserts are
reused, but the extra fetching, snapshot reconciliation, tender observations,
and database writes can increase source traffic, WAL, and analytics refresh
load. Existing worker/page limits remain in effect. Production incidence and
replay volume have not been measured; no production database or upstream scan
was used for this investigation.

## Explicit repair of existing tasks

This fix does not certify existing checkpoints seeded by the old query. Before
repair, an operator must select an affected financial year using import history
or a bounded source comparison, save that task's status/cursor and counters,
and agree a replay budget and monitoring window. Do not infer gaps from missing
integers: source IDs need not be contiguous.

For an approved year, stop the archival workers and verify no lease holder is
active, then reset only that year to pending with cursor zero, attempts and
contracts-synced zero, and cleared lease/error/completion fields in a reviewed
transaction. Restart with the existing concurrency/page limits; monitor source
requests, DB/WAL growth, and worker progress, pausing if the agreed budget is
exceeded. Preserve successful new page checkpoints when pausing. Compare the
bounded suspect source sample again after replay. Resetting a live task or
all years automatically is rejected because it invalidates progress and can
cause an unbounded historical replay.

The remaining operational decision is which existing years, if any, warrant
this separately approved replay and what capacity budget is acceptable. It is
not necessary to reset existing production tasks to safely create future tasks.
