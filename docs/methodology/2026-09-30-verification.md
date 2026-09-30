# Production and thesis verification, 30 September 2026

This record follows the [29 September handoff](2026-09-continuation.md).
Times below are UTC. The indicator and complete v2 recalculation, production
projection checks, and all current thesis analyses have finished. The final
acceptance corrections and thesis packaging are recorded below. The final
post-fix Repeat/download check remains blocked by unavailable browser input control;
the overall continuation is not yet fully accepted.

## Score materialisation

Scheduled indicator runs 40939–40944 completed successfully. The original score
run 40945 continued through its native retry; no duplicate run was inserted and
its durable cursor was not reset.

| Pass | Updated roots | Complete | Checkpoint | Result |
| --- | ---: | --- | ---: | --- |
| 29 Sep, 17:23–18:58 | 1,800,000 | false | 21,228,503 | Analytics finalisation reached the two-hour deadline at 19:23; native retry retained the cursor. |
| 29 Sep, 21:32–22:20 | 940,854 | true | 0 | Scheduled run completed successfully at 22:48:55 after company projections. |

The requested and processed generations both equal 1. The read-only acceptance
transaction began on 29 September at 23:26:52 and independently counted:

| Check | Count |
| --- | ---: |
| Current eligible canonical roots | 2,740,854 |
| Roots with algorithm-v2 scores | 2,740,854 |
| Missing, v1, or other-version rows | 0 |
| Ineligible or orphan score rows | 0 |
| High / medium / low / unknown | 0 / 45 / 2,740,807 / 2 |
| Dirty roots under each canonical update predicate | 0 |

The dirty checks covered root and child updates, completed participant
collection, the prior-month boundary, and missing or obsolete scores. This is
100% coverage of the measured eligible cohort, not a claim that every source
field is complete or that derived-only changes always trigger immediate scoring.

The 30 September A.17-v2 collection independently reproduced the same cohort.
All 2,740,852 known scores replayed exactly; missing or incomplete factor
breakdowns numbered zero. The two all-unavailable rows remain `unknown`.

## Company projections

The acceptance transaction at 00:06:29 compared all six projections with their
expected aggregates. Every projection had zero mismatches and equal expected
and actual row counts:

| Projection | Rows |
| --- | ---: |
| Company current risk | 213,390 |
| Company trend | 213,390 |
| Regional current risk | 884,126 |
| Regional history | 884,126 |
| Yearly analytics | 610,484 |
| Monthly analytics | 610,484 |

These projections use known v2 scores and deduplicate company roles within a
contract. Company bands use 31/66, while contract bands use 60/80; those
thresholds are separate policies.

## Deployed filter correction

Commit `5a6fdc9589f05d32bbb21b16eb1568102a474ef8` makes the existing contract
date and status filters reach both the list and export services. Date bounds
are inclusive calendar dates in Asia/Almaty. Additive protobuf fields preserve
the released contract. Commit
`cfc2c13940daceef0452563e8296e5fbd7dd3fa3` also clarifies that the recent preset
orders contract updates, rather than score recalculations.

Backend and frontend were deployed at the latter revision. Backend health and
the full public revision were verified after the SSH operator deployment; the
frontend served version `6.17.4.cfc2c139`. The backend remains an operator build
`2.16.5-quality`, not an official release tag. The deployment occurred between
healthy jobs, with no running job interrupted.

Generation, formatting, backend lint/tests/build, frontend type/lint/build,
focused filter tests, and protobuf compatibility checks passed. The later
translation-only correction passed generation and formatting.

The authenticated collaborative browser became available at 03:27 UTC. The
deployed list showed 2,740,854 records without the backfill warning. Actual list
responses reported `scoringVersion=2`, `backfillInProgress=false`, and
`stale=false`. Contract 5201304 displayed 75 (medium), including contributions
31.3, 25.0, and 18.8 and the zero-weight contact context. Its history retained
separate version 1 and version 2 rows despite their equal score of 75. Contract
2969 displayed 10 (low), with recurrence value 40 and contribution 10.0.
Contract 19121336 returned `unknown` and displayed a dash and insufficient-data
text; the transport score of zero was not presented as a low-risk finding.
Inclusive single-day update filters selected the expected low and unknown
records.

The inspected company's all-year summary and September trend both showed 34
with 67 contracts (0 high, 1 medium, 66 low). Selecting 2018 changed the summary
and trend to 42 with 14 contracts (0 high, 1 medium, 13 low). These actual API
and UI results matched indexed reads of the current, historical, yearly, and
monthly projections.

Acceptance found two defects requiring correction before final sign-off:
status IDs were passed as BigInts into a JSON-hashed frontend query key, and
execution dates used PostgreSQL's `+00` offset spelling, which the browser
rendered as `Invalid Date`. Commit `532e796ac75d08e0b2941092448f2c64df43d3f0`
normalizes only query-key status IDs to strings and preserves BigInts in RPC
parameters. Its focused regression and full frontend deployment preflight
passed. The deployed regression selected two contracts for 27 March 2018 with
status 455; changing to active statuses or to 28 March returned zero records.

Two bounded exports completed and were downloaded as actual XLSX files. The
first contained only contract 2969. The second contained exactly contracts
5201304 and 4883455, matching the two-row date/status-filtered list rather than
the company's 67-record unfiltered population. Acceptance also found that the
export-list response and Repeat action omitted those persisted filter fields;
their round-trip correction and deployed repeat test remain pending.

Commit `177b8997952f979d15c9a45b88cdd1fc063441a0` replaces the graph legend's
fixed white text with the theme foreground. Its checks and build passed, and
the actual light-theme graph at `6.17.4.177b8997` showed readable labels. New
English light-theme overview and 2026 partnership-network screenshots were
captured for Master-Paper. The overview showed 15,708,685 contracts, 182,152
customers, and 814,902 suppliers; the network showed 542 nodes and 317 links
after its automatic stable-link threshold. These interface captures are
navigation illustrations, not additional validation labels.

Commits `5768c9d30bd7c6cd4cffe61c6b5814435be9fd66` and
`21fc65f0ab2c7fe6257ae12f2fd33e68d4d8aecd` preserve export filter fields and
serialize execution dates with RFC3339 offsets. Both components reached
`21fc65f0` on 30 September. Backend deployment passed the migration preflight,
local/public revision checks, and stable readiness; all four services were
healthy with zero restarts. The deployed contract-execution view showed
4 July, 8 August, and 10 August 2018 correctly, with no `Invalid Date`.

Final repeat acceptance exposed a remaining boundary error: the stored exclusive
end timestamp was returned as an inclusive calendar date. The original one-day
27 March request therefore appeared to end on 28 March. Commit `208f5737a627d11f4149876b2be08f4db3e7581e` converts that stored
exclusive boundary back to the inclusive API date. Regression tests exercise
parse → JSON persistence → protobuf → parse for the historical +06:00 and
current +05:00 Almaty offsets and open-ended ranges; original instants are
preserved. The targeted package tests and lint, both backend binary builds,
and formatting checks passed. The backend reached that full revision after contract-fragmentation run 41394
finished normally at 05:00:27. The deployed export-list response and visible
chips now preserve the original one-day bounds for both verification exports:
20 December 2016 and 27 March 2018, with status 455.

A subsequent full-page list check while contract-fragmentation processing and
the final image build were active returned HTTP 502 for both the default list
and filter-options requests. The contract-execution request succeeded with
four valid RFC3339 timestamps. After the last backend deployment, a full reload successfully displayed
2,740,854 records. Browser connectivity failed before the separate query-cache
check of list metadata and filter options; the timing of the earlier 502s alone
does not establish their cause.

## Current thesis evidence

Master-Paper stores the new collection under `data/snapshots/2026-09-30/` and
preserves the 22 September archive. All 22 generic current queries succeeded.
A.9-v2 initially reached its statement timeout; an equivalent single-join
company aggregation succeeded on retry. The failed attempt remains recorded.
The eight archived v1 queries and expensive A.15 were deliberately skipped;
A.15 remains dated 22 September.

A.23 completed its duplicate-execution check. The corrected matched sample has
five episodes, seven case contracts, and 35 control assignments (31 unique
controls), spanning four regions and three years. It falls below the planned
episode and regional minima. Neither discrimination hypothesis is supported:
the evidence-breadth difference is −0.04 (95% interval −0.32 to 0.16; exact
p = 1.00), and full-evidence concordance is 0.37. All cases and control
assignments carry a price signal. The auxiliary five-factor replay is historical
v1 and is not a validation of current v2 scores.

A.26 resolved 109 distinct roots from 64 source documents and 291 identifier
rows. Of those roots, 102 have any signal and 75 have a direct contract signal.
The 233 resolved, 46 unresolved, and 12 ambiguous identifiers remain separate
from the narrower A.23 sample. These counts measure conditional retrospective
coverage, not precision, population recall, legal findings, or causal effects.

A.27 uses those same 109 roots and passes all root-normalisation invariants,
with zero unmapped direct-signal identifiers. Its direct queue contains
3,374,810 of 11,310,581 roots in the corresponding financial years and retains
75 known links (68.8073%). Contract-review volume is 70.1624% below exhaustive
review, with 2.3061-fold known-link density enrichment. The modelled random-order
baseline is 7,711,760.45 inspections to encounter 75 links; the queue is 56.2381%
smaller. These quantities do not measure observed reviewer time or accuracy.

A.24 started as a detached server job at 01:35:00 after the A.27 result and
checksums were verified. The bounded analysis guard held all 23 existing job
keys; no heavy scheduled job or other analytical query was active. Free disk
space was 126 GiB, available memory 5.55 GiB, and PostgreSQL used 3.034 GiB of
its 5 GiB limit. The experiment completed at 04:24:09 with exit code zero, empty stderr, and a
final `ROLLBACK`. Its source transaction began at 01:35:04.83954 (snapshot
`18846590:18846590:`). The official collector verified and retained the summary
CSV, compressed aggregate report, execution metadata, and checksums, then
removed its completed server workspace.

A.24 compares 26,453,157 observations in 654,346 TRU/unit/year groups. The
current inclusive method reproduces all 305,982 persisted flags and their
scores exactly: no missing, additional, or unequal scores. The alternatives
produce 245,738 log-price flags, 2,439,556 median/MAD flags, 320,722 leave-one-out
flags, and 540,790 winsorized flags. Their Jaccard overlaps with the current
method are 0.302409, 0.124881, 0.944963, and 0.540672. Eligible denominators differ
by method; these are workload and specification comparisons, not accuracy
estimates.

The completed collection has 26 successful current analyses (22 generic plus
four dedicated), eight archived-v1 skips, and the explicit historical A.15
skip. Verification passed all 56 artifact/SQL checksums and confirmed that all
39 archived files were unchanged.

## Thesis packaging and operational cleanup

Master-Paper commit `dbabcd0` contains the complete 30 September evidence,
updated chapters, tables, quantitative figures, abstract, conclusions, README,
EXPLAIN, and two fresh light-theme production screenshots. It was pushed to
`forgejo/main`. Typstyle formatting and the full Typst PDF build passed without
warnings. The changed pages, including the abstract, light-theme captures,
A.24 table/chart, judicial estimates, appendices, and conclusion, received
visual checks. The PDF remains local and ignored by Git.

The analysis guard used for the evidence collection was closed at 04:36:46,
after the deployment writer fence terminated its database session. The exit
code of 2 records that intentional connection closure, not an A.24 failure.
Subsequent checks found no guard session or locks, equal score generations
(1/1), checkpoint zero, and completed runs 40939–40945. Normal processing
resumed with contract-fragmentation run 41394. That job finished normally at 05:00:27 before the final backend deployment.
A short final acceptance guard acquired all job keys after the deployment's
writer-session fence. It was cleanly released at 05:08:21, with exit code zero
and empty stderr. The subsequent check found zero guard sessions and locks,
generations 1/1, checkpoint zero, and all four services healthy with zero
restarts. Production scheduling is enabled and unblocked.

The final Repeat click did not create a third export. Source inspection found
that the frontend copied protobuf defaults of zero for optional positive
participant/joint-tender counts into its create-request validator. The request
therefore failed before reaching the backend. Commit `5e3fd40d563579c93cf93a95962d0431e8cd0900` centralizes the
Repeat conversion, omits absent positive-only protobuf defaults, preserves
valid filters and exact IDs, and validates the reconstructed request against
the actual create schema. Its frontend preflight passed formatting, type
checking, lint, all 84 tests in 22 files, and the production build. It was
pushed to `trunk` and `frontend-production`. At 05:20:53, the live site's
entry script referenced `build-info-QY3CyrQ3.js`, which reported the full
`5e3fd40d563579c93cf93a95962d0431e8cd0900` revision and version
`6.17.4.5e3fd40d`. This verifies publication, not the pending authenticated
Repeat action. The backend remains at the verified `208f5737` revision.
The browser disconnected during
this acceptance stage; repeated reconnection attempts still returned
`No preview automation host is available`.

The final actual repeat/download regression is therefore not yet verified.
The previous two exports were downloaded and checked, but they do not prove
that the new Repeat action has completed. No third export existed at the last
bounded server check. No duplicate was inserted through a database shortcut.

## Expanded documentary review and initial submission (superseded packaging)

Master-Paper commit `e5d45f19c393e348c194c5d1c7bad572e148ee02`, pushed to
`forgejo/main`, expands the judicial evidence and replaces the long technical
appendices with four compact academic appendices. Methods, provenance,
missing-evidence interpretation, results, and all six saved matching variants
are in the main chapters. Query inventories, schema fields, endpoint lists,
and operator paths were removed from PDF prose and captions.

The additional original-act review covers 18 previously curated development
episodes, with zero overlap with the five primary matched episodes. All 18
originals have procurement-related factual narratives; 15 record conviction-only
dispositions, two mixed outcomes, and one procedural termination. These are
first-instance document outcomes, not final findings for every linked contract.
Token-boundary identifier traces occur in 12 originals (32 source-identifier
rows); six retain original-text trace gaps. Saved metadata contains all 108
selected identifier values but is not independent corroboration. No additional
root-contract count was inferred from a source-only join. The primary five-
episode comparison remains unchanged and does not support H1 or H2. The
one-control sensitivity retains partial case sets from eight episodes, with
concordance 0.50; it is not eight complete matched episodes.

The final PDF has 78 pages. Typstyle, Typst compilation, citation closure,
PDF-text checks for removed implementation markers, and visual inspection of
the changed pages passed. The two existing 30 September light-theme interface
captures remain in the thesis. Original court documents and linkable case
records are excluded from the examiner package.

`Final.zip` contains exactly `dissertation.pdf`, `README.txt`, and four UTF-8
CSV supplements for populations, indicators, sensitivity, and judicial results.
The CSVs contain 29, 113, 222, and 122 rows. The builder and an independent
aggregate check verified cohort arithmetic, primary results, the expanded
audit, exact archive membership, ZIP integrity, and input/archive byte identity.
The PDF and ZIP remain ignored local deliverables; their builder and aggregate
supplements are versioned.

- PDF: 1,419,812 bytes, SHA-256
  `28ad758c1c5a2e19d82f13a324755f3103520b2832f5bf84d24dd9577617106b`.
- ZIP: 988,537 bytes, SHA-256
  `122bec0cbc9c7b0273fa885fcd7c639a6f9e0edcbfb74e6530338cefda6f2e3b`.

This thesis update does not close the remaining authenticated browser
acceptance below. The collaborative automation host was checked again during
packaging and still returned `No preview automation host is available`.

## Workstation synchronisation

Both Master-Paper checkouts are clean at `e5d45f19` after a fast-forward-only
update on xiaoxinpro. The final PDF, ZIP, and restricted regeneration map were
copied over SSH before reconnecting Syncthing. Their sizes and SHA-256 hashes
match between the workstations; a differing pre-sync PDF was backed up in the
ignored continuation cache. The private regeneration map and source PDFs remain outside Git. A later
inventory confirmed that restricted DOC/DOCX originals, source cards, and
linkable research records were already tracked in Master-Paper; they were
excluded from the aggregate examiner archive. The complete repository is
therefore a restricted research tree, not a public aggregate-only release.

Syncthing is connected between ninkear and xiaoxinpro after replacing the
unresolvable peer addresses and unpausing the existing peer. Documents remains
send-only on xiaoxinpro and receive-only on ninkear. Both ignore lists now
exclude Master-Paper's `.git` directory. Scoped Master-Paper scans completed;
both folder endpoints report idle with zero needed files and bytes. No transfer
of the already copied deliverables was necessary.

The 646 receive-only local changes reported on ninkear and its four pre-existing
Git-metadata conflict copies were preserved; no new Master-Paper conflict was
created. No folder-wide override or revert was used. The unrelated dirty
AdalQarau checkout on ninkear also remains untouched; continuation commits were
prepared in the isolated worktree. The xiaoxinpro AdalQarau checkout was updated
by Git fast-forward, outside the synchronised Documents folder.

## Defence repository and figure review

Master-Paper commit `3bc34ba9d85b2a061d86ec37ae497f42400aa37c`, pushed to
`forgejo/main`, replaces the archive with the repository itself as the final
handoff. The root `dissertation.pdf` is now tracked. `attachments/` contains the
four unchanged aggregate CSVs (29, 113, 222, and 122 rows), their dictionary,
and an artifact/source digest manifest. The obsolete root `Final.zip` and
`main.pdf` were removed. Sources, scripts, archived evidence, and the restricted
regeneration map remain available for further research.

The bibliography has 50 cited entries with publisher or institutional locators.
The two added studies address red-flag validation and procurement-threshold
behaviour; their transfer limits are explicit. All 12 figures were inspected at
final PDF size. Process diagrams remain vectors, chart axes and labels were
corrected, and the title uses the university's official vector logo. Scientific
values and the negative primary judicial findings were not changed by the
presentation revision.

The overview and full partnership-network screenshots were captured from the
authenticated production interface through Helium at 06:53:39 and 06:52:12,
respectively. Both unaltered source PNGs are 2561 × 2310 pixels in the light
theme; the PDF's selected content regions have 333 ppi. They retain complete
cards, charts, graph canvas, controls, and legends while excluding the sidebar
and account area from the visible page. Window geometry and temporary capture
settings were restored; no input daemon remains.

The final PDF has 78 pages, 1,614,408 bytes, SHA-256
`373628ff6317a2761292024de408d9edda38756bdedade4ceb2ec8c14da92a8a`.
Typstyle, Typst compilation, Python syntax checks, supplement validation,
PDF-text checks, all-figure visual review, and review of Appendices A–D and the
bibliography passed. An isolated checkout of only the staged tracked files
compiled successfully and regenerated byte-identical attachments and their
manifest without local reference PDFs or the private audit map. No heavy SQL,
production recalculation, or deployment was required for this revision.

## Final workstation verification

Both Master-Paper checkouts are clean at `3bc34ba9` after a fast-forward-only
update on xiaoxinpro. The final PDF has the same size and SHA-256 on both
machines; all 22 entries in the attachment manifest validate at both endpoints.
The restricted audit map also matches. Obsolete root `main.pdf`, `Final.zip`,
and `FINAL.zip` are absent on both machines; the older remote PDF and archive
were backed up outside the synchronised Documents tree before removal.

The connected Syncthing peers retain the existing send-only/receive-only folder
directions. Scoped scans and an event wait observed Master-Paper item completion
and index updates. Both folders then reported idle, zero needed files and bytes,
and zero pending Master-Paper items. Both Git worktrees remained clean afterward,
so the synchronized tree did not replace the committed revisions with older
content. No folder-wide override or revert was used. The 696 remaining local
receive-only differences and four pre-existing Git-metadata conflict copies on
ninkear were preserved; xiaoxinpro has no such conflict copies.

## Remaining acceptance step

Helium provides authenticated route navigation and screenshots. Its `/unloads`
view was inspected after the final capture: exactly two exports were Ready,
including the one-day 27 March 2018 changed-status export. No third export
existed, and no duplicate was created. However, the available desktop input
paths could not activate the Repeat control: KWin offered neither fake-input
nor virtual-keyboard support, and Helium was absent from the accessibility
client registry. This is a control limitation, not a product failure. The
collaborative preview automation host had also remained unavailable.

Once interactive browser control is available, reload `/unloads`, verify that
no repeat has appeared, and repeat export 2 exactly once. Confirm that the new
request still covers 27 March 2018 and status 455, then download the generated
XLSX. It must contain exactly contracts 5201304 and 4883455, matching the
already checked original export. Then reload the default suspicious-contract
list and verify both list and filter-options responses succeed, with v2,
`backfillInProgress=false`, and `stale=false`. Record these actual results
before marking the overall continuation complete. No new SQL snapshot,
backfill, backend restart, or duplicate export is needed.
