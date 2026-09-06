# Plan 019: Design an independent reviewed-sample pilot for contract amount growth

> **Executor instructions:** This is a DESIGN/SPIKE proposal, awaiting maintainer
> acceptance. Deliver a review protocol and a synthetic rehearsal before any
> real-data study. Follow the gates below; do not implement a detector or run a
> study by treating this document's existence as approval. The coordinating
> maintainer owns the plans index; do not modify it in this task.
>
> **Drift check (run first):**
> `git diff --stat 8384a68b..HEAD -- plans/019-indicator-validation-pilot.md docs/methodology docs/community/DATA_POLICY.md docs/community/ROADMAP.md src/backend/queries/contract_sum_increase.sql src/backend/internal/model/serviceconfig/service_config.go src/backend/internal/service/contract_sum_increase src/backend/internal/repository/unload_excel/all_indicators_snapshot.go`
> Compare every changed rule, eligibility, export or policy assumption with the
> excerpts below. Stop for maintainer review on a mismatch; do not silently adopt
> new thresholds or combine extracts from different versions.

## Status

- **Priority:** P2, a direction option separate from correctness fixes.
- **Effort:** L, coarse: protocol and synthetic package are small; lawful evidence
  access, two independent reviews and adjudication dominate elapsed effort.
- **Risk:** HIGH for invalid interpretation or disclosure; LOW for this document.
- **Category:** direction / study design.
- **Planned at:** `8384a68b`, 2026-09-06.
- **Status:** PROPOSED; no indicator choice, human study, threshold change or
  effectiveness claim has been accepted by this proposal.
- **Dependencies:** lawful frozen evidence and reviewer capacity; regional access
  PR [#447](https://github.com/QaraLabs/adalqarau/pull/447), stale source protection
  PR [#445](https://github.com/QaraLabs/adalqarau/pull/445), and individual-export snapshot task 009, PR
  [#456](https://github.com/QaraLabs/adalqarau/pull/456), where applicable. Both PRs were OPEN when inspected, respectively at
  `1d2599040bb0f316b9055bd280d9dcdc8c005f74` and
  `3ad007930c6aca0c1357db2a34d5f00c9d98300f`; neither is part of this baseline.
  Task 009 was OPEN at `e5283aaf9a6fee6931625daf73cb420bac7e796a`,
  branch `codex/improve-09-export-snapshot`, stacked on integration-CI PR
  [#444](https://github.com/QaraLabs/adalqarau/pull/444), OPEN at
  `b6f79ad0c3711f80225f0d5a5270631fd7617f87`; it is also outside this baseline.
  Synthetic design does not wait for these changes. Before using their affected
  regional/export/source paths, resolve their current commits and snapshot task
  findings, rerun drift review, and freeze a single accepted revision. A merged PR
  alone does not establish source completeness or a common calculation time.

## Why this matters

The roadmap asks for reviewed positive and matched-negative validation. Existing
court-derived material helped develop rules and cannot independently validate
those same rules. This pilot asks whether qualified reviewers can consistently
assess one indicator's evidence, lawful explanations and missingness within a
bounded review budget. Its output is a usable protocol and a feasibility decision,
not a predetermined accuracy result.

## Current state and recommended indicator

Recommend **`CONTRACT_SUM_INCREASE`**, subject to explicit maintainer acceptance.
It has inspectable initial/latest amounts and a chain retrieval path, and it
avoids needing a new dataset such as ownership or kinship to explain the numeric
signal. Readiness is limited: source fields and export tests exist; authorized
holdout access, amendment documents, complete chains and independent labels have
not been demonstrated. No production database was inspected for this proposal.

Sources read at the baseline, relative to the repository root:

- [ROADMAP.md](../docs/community/ROADMAP.md), lines 23–24: "validate detector
  thresholds using reviewed positive and matched-negative samples rather than
  treating court cases as proof labels."
- [validation-and-reproducibility.md](../docs/methodology/validation-and-reproducibility.md),
  lines 62–72: freeze development data; use a later or external holdout; blind
  reviewers where practicable; use at least two qualified reviewers; distinguish
  data error, lawful counterexample, policy concern, audit-worthy anomaly and
  legally established misconduct. It explicitly says threshold sensitivity
  measures workload and robustness rather than truth.
- [indicators.md](../docs/methodology/indicators.md), line 11: growth of at least
  15%, initial amount at least KZT 10 million; "Additional work, inflation, scope
  or design corrections may lawfully change the amount." This is a short
  catalogue description; use the actual SQL eligibility below for the frame.
- [CONTEXT.md](../CONTEXT.md): "Risk indicators are decision-support signals,
  not legal findings." Region/role access comes from authenticated context.
- [DATA_POLICY.md](../docs/community/DATA_POLICY.md): no production databases,
  private exports, access-controlled documents or raw sensitive payloads in Git.
  Operators confirm lawful collection, retention and publication; code licensing
  does not grant rights to source data.
- [service_config.go](../src/backend/internal/model/serviceconfig/service_config.go),
  lines 54 and 77: `DefaultContractDiffPercentageThreshold = 15.0` and
  `DefaultIndicatorSumThreshold = 10_000_000.0`. These are defaults, not proof of
  the effective configuration or optimal thresholds.
- [process_contract_diffs.go](../src/backend/internal/service/contract_sum_increase/process_contract_diffs.go),
  `ProcessContractDiffs`: reads `GetBusinessConfig`, falls back to
  `DefaultBusinessConfig` on an error, then passes
  `cfg.ContractDiffPercentageThreshold, cfg.IndicatorSumThreshold` to processing.
  Capture effective values and whether fallback occurred in the private manifest.
- [contract_sum_increase.sql](../src/backend/queries/contract_sum_increase.sql),
  `ProcessContractDiffs`, lines 205 onward, contains:

  ```sql
  FROM contracts root
  JOIN contracts leaf ON leaf.root_id = root.id
      AND leaf.parent_id IS NOT NULL
      AND leaf.ref_contract_year_type_id = 1
      AND NOT EXISTS (SELECT 1 FROM contracts ic WHERE ic.parent_id = leaf.id)
  WHERE root.parent_id = 0
      AND root.ref_contract_year_type_id = 1
      AND (
          root.contract_sum >= sqlc.arg('sum_threshold')::numeric
          OR root.fakt_sum >= sqlc.arg('sum_threshold')::numeric
      )
      AND CASE WHEN root.contract_sum != 0
          THEN ((leaf.contract_sum - root.contract_sum) / root.contract_sum) * 100
          ELSE 0
      END >= sqlc.arg('percentage_threshold')::numeric
  ```

  The amount screen uses initial `contract_sum` **or** `fakt_sum`; actual growth
  uses `contract_sum`. Rows are keyed by `(last_id, first_id)` and visibility is
  `hidden = false`. A branched chain can have several terminal leaves. Never
  pretend a materialized row count is a count of independent root contracts.
  `GetContractsByRootID` reads `indicators.contract_sum_increase_contracts` ordered
  by `contract_id`, but that table is populated from flagged roots. It is not a
  complete unflagged sampling frame. `GetContractDiffByRootID` uses `LIMIT 1`;
  it must not select an arbitrary representative of a branched root for review.
- [main.go](../src/backend/internal/bootstrap/cronjobs/process_contract_sum_increase/main.go),
  `RunContractDiffCron`, invokes the service; the registry name is
  `process_contract_sum_increase`. Reuse that application path for a separately
  authorized isolated reproduction, not a rewritten detector query.
- [all_indicators_snapshot.go](../src/backend/internal/repository/unload_excel/all_indicators_snapshot.go),
  `Open`, uses `pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}`.
  Reuse existing exports for authorized evidence where sufficient. They do not
  supply adjudicated labels or guarantee synchronized prior materializations.
- [process_contract_diffs_test.go](../src/backend/internal/service/contract_sum_increase/process_contract_diffs_test.go),
  `TestService_ProcessContractDiffs`, checks forwarding of amount and percentage
  configuration. This is implementation plumbing evidence, not validation of truth.
- [all_indicators_snapshot_integration_test.go](../src/backend/internal/service/unload_excel/all_indicators_snapshot_integration_test.go),
  `TestAllIndicatorsSnapshotSurvivesConcurrentMutationWithoutMissingOrDuplicateRows`,
  uses synthetic rows and checks exported IDs despite a concurrent mutation.
  It skips unless `ALL_INDICATORS_TEST_DATABASE_URL` is set. It cannot prove
  evidence sufficiency, holdout independence or current regional authorization.

Relevant shared-memory boundary, restated without private inputs: the earlier
judicial corpus is development-aware, its retrospective coverage is conditional
on linkage, and the small matched analysis did not establish discrimination.
Unflagged controls lack known lawful outcomes. Do not import thesis records,
identifiers, private links, documents or existing performance numbers into this
pilot, and do not use a failed UI search as evidence that a contract is unflagged.

## Scope and deliverables

This PR modifies only `plans/019-indicator-validation-pilot.md`. A later approved
spike may add only `plans/019-pilot/{protocol.md,manifest.synthetic.json,
frame.synthetic.csv,reviews.synthetic.csv,adjudications.synthetic.csv,
packets.synthetic.json,validate.py,report.synthetic.json}`.
The validator uses Python standard library (`csv`, `json`, `hashlib`, `unittest`
or assertions), no service, schema migration, registry, annotation platform,
new dependency, dashboard or API. Reuse ordinary CSV review files or a locally
controlled spreadsheet for reviewers. Existing synthetic repository tests are
examples to reuse, not instructions to run a source build for this document.

Actual evidence, consent/access records, credentials, linkage, raw review notes
and real row-level results live outside Git in an operator-controlled restricted
workspace. Public deliverables contain synthetic data and a disclosure-reviewed
aggregate feasibility report only. No actual case/customer upload, production
query, recruitment, external message or legal research is authorized here.

## Acceptance gate and study choices

Before real data, a maintainer and data steward must accept a dated protocol
with the following fields; unresolved choices remain `pending`, never fabricated:

1. Indicator and frozen effective thresholds; recommend the defaults above for
   the first pilot, with no tuning on reviewed outcomes.
2. Independent holdout origin and development-freeze date. Prefer prospective
   roots first created after the rule/protocol freeze, with at least 90 days of
   observation after first amendment. The 90-day window is a feasibility choice,
   not a scientific sufficiency claim. Alternatively use a demonstrably external
   collection with documented absence from development/tuning. Later download of
   an old development record is not a holdout. The steward excludes known
   development/court episodes through a private linkage check before selection.
3. Exact calendar start/end, extraction UTC time, allowed region(s), root financial
   year(s), trade methods, document coverage and lawful source terms. Start with
   one authorized region and a fixed accrual window; limit conclusions to that
   frame. No region is chosen here because reviewer authority is unverified.
4. Two independent reviewers able to read Russian/Kazakh procurement contracts
   and assess amendment justification; recommend one procurement auditor and one
   procurement specialist independent of detector development. Record relevant
   experience and conflicts privately. Designate an independent adjudicator
   qualified for the disputed subject; a legal conclusion requires a qualified
   legal reviewer and verified final authoritative act, not majority opinion.
5. Access roles, storage location, retention deadline and deletion owner; recommend
   deletion of identity links and raw working copies 90 days after accepted report
   unless an approved obligation requires another date. Backups follow the same
   deadline. This is an operator choice, not a statement of Kazakhstan law.
6. Capacity ceiling, rubric, allowed outcome summaries and report disclosure
   approval. Recommend 12 flagged/unflagged pairs (24 roots), two reviews each,
   and at most 60 minutes per review before recording insufficient evidence.
   This is a workload ceiling of 48 reviewer-hours plus adjudication, **not** a
   power calculation or representative accuracy sample. A smaller delivered
   count is an explicit feasibility limitation, never silently replaced.

The human decision record must say `accepted` or `declined`, approver roles/date
and protocol hash. A machine can check completeness, not authority or lawfulness.
Human acceptance and data access remain mandatory STOP gates.

## Frozen frame and selection recipe

One analytical unit is a **root contract chain**, not a company, materialized row
or judicial document. Construct the candidate frame from authorized fixed source
`contracts`, including unflagged roots. Preserve terminal-leaf IDs privately.
For this first pilot restrict to roots satisfying the SQL year-type and amount
eligibility and having exactly one eligible terminal amendment leaf; exclude
branching/cyclic/unresolved chains with explicit counts. Roots with no amendments
are outside this pilot's target frame, not negatives. Enumerate counts before
and after each exclusion, including duplicates and missing source documents.

Keep data-error candidates if the packet can document the error; do not select
only well-documented lawful-looking records. Document retrieval failure after
sampling becomes `insufficient_evidence`, not replacement. If no lawful source
can enumerate unflagged eligible roots, STOP: an indicator export alone cannot
run this design. If complete amendment history or reasons cannot be acquired,
report evidence-readiness failure rather than selecting another indicator silently.

A separate unblinded custodian freezes source snapshot/checksums, complete frame,
effective configuration, query/job versions, extraction and calculation times,
source coverage and exclusions. Verify flags against the materialization on the
same fixed source; a mismatch stays an implementation/data investigation and
halts sampling. No production rerun or new one-off rule is authorized.

Within the accepted frame, define predeclared strata by root region, root financial
year and trade method. Match unflagged roots additionally on root initial amount
within a factor of two, without replacement. Sector matching is deliberately
omitted because this SQL does not provide a reliable comparable sector; record
that limitation and do not claim sector balance. Spread available flagged roots
across strata with equal quotas, assign any remainder by lexicographic stratum
order. If there are more strata than the accepted number of pairs, stop for a
pre-review scope decision; do not drop strata silently. Do not redistribute
unfilled quotas after seeing evidence. Order candidates by SHA-256 of a preregistered seed plus private root
key. Select the first available matching unflagged root in that order for each
flagged root. Record frame counts, quota, ranks, match ratio and exclusions.
If a stratum lacks matches, report underfill; never relax matching after review.
Do not calculate population prevalence, precision or recall from equal quotas
and purposive matched sampling.

Custodian assigns random opaque `sample_id` and separate packet order (not a hash
of a public contract identifier), retaining root/leaf identity, pair, stratum and
flag mapping separately. Review packets include the same source evidence types
for both groups: original amount, amendment dates/amounts, stated reasons and
supporting approvals/scope documents, with source hashes and dates. Remove
indicator labels, threshold, score, selection group and previous judicial labels.
Values themselves may reveal growth; record this unavoidable partial blinding
and ask reviewers to record whether they inferred selection. Never claim full
blinding. Reviewers do not see each other's judgments before submission lock.

## Minimal portable review schema

UTF-8 CSV with one header, UTC ISO timestamps, empty string for unknown optional
values, and `schema_version=1` in JSON manifest. File hashes use SHA-256.
The table names describe restricted artifacts; synthetic variants insert
`.synthetic` before the extension. `packets.synthetic.json` maps each synthetic
packet reference to invented document content; hash its UTF-8 content bytes.
Real packets remain in separate restricted storage identified by evidence references.

| File / grain | Required fields | Access |
| --- | --- | --- |
| `manifest.json`, one study | protocol hash, accepted decision/date, indicator, effective thresholds, code/schema/config hashes, freeze/window/cutoff UTC, source/extract hashes, calculation times, permitted scope, development exclusion method, seed, frame/exclusion/stratum counts, target and actual counts, reviewer role IDs, retention date, deviation list | Restricted; sanitized synthetic equivalent in Git |
| `frame.csv`, one sampled root | `sample_id,pair_id,stratum,flagged,packet_sha256` plus private amount-match/rank/selection provenance | Custodian/analyst after review lock; not reviewers or Git |
| `reviews.csv`, one reviewer per sample | `sample_id,reviewer_id,review_status,primary_outcome,evidence_ref,rationale,minutes,conflict,blinding_breach,submitted_at` | Restricted; reviewers receive only their own copy |
| `adjudications.csv`, one sample | `sample_id,final_status,primary_outcome,adjudicator_id,evidence_ref,rationale,legal_status,legal_evidence_ref,decided_at` | Restricted; locked after review |
| `linkage.csv`, one sample | `sample_id,source_root_id,source_leaf_ids,source_locations,episode_link` | Custodian only, separate encrypted storage, never Git |

`review_status`: `reviewed`, `insufficient_evidence`, `recused`.
`primary_outcome`: `data_error`, `lawful_counterexample`, `policy_concern`,
`audit_worthy_anomaly`, `legally_established_misconduct`; blank unless reviewed.
Record secondary observations in rationale so a primary category does not erase
coexisting data errors. Define primary classification in the frozen rubric:

- Data error: a demonstrated defect prevents interpreting the amount change.
- Lawful counterexample: available documents positively support the stated
  change under the applicable rules, with no remaining concern on this review
  question. Absence of a flag or court case is never sufficient.
- Policy concern: supported governance/value-for-money concern without evidence
  sufficient for an audit-worthy escalation or a legal finding.
- Audit-worthy anomaly: unexplained or contradictory material evidence warrants
  further examination, without asserting misconduct.
- Legally established misconduct: a verified authoritative final act establishes
  relevant conduct with explicit linkage to this chain; record its scope and
  appeal/cassation status. Otherwise use an unresolved legal status.

`legal_status` is independently `not_assessed`, `unresolved`, or `established`;
only `established` allows the last primary category and requires a private
`legal_evidence_ref`. The rubric is not legal advice; its legal criteria need
qualified human acceptance before review. Reviewers may conclude "insufficient"
on every unit and still produce an honest pilot. There is no forced binary
positive/negative ground-truth column.

## Ordered spike steps and verification gates

### 1. Freeze the proposal and resolve feasibility gates

Read all current-state sources; fill acceptance choices in `protocol.md`, using
synthetic values only until approval. Record dependency revisions and open gaps.
Do not change the algorithm to make this study easier.

**Verify:** `git diff --check` exits 0; the drift command above has been reviewed.
`test -s plans/019-pilot/protocol.md` exits 0. The protocol must contain a
`Decision: pending`, `Decision: accepted`, or `Decision: declined` line and
explicit choices for all six acceptance fields. Pending human choices keep the
real study BLOCKED; the next step checks the machine-readable equivalent.

### 2. Rehearse artifacts with a standard-library validator

Create the eight in-scope synthetic deliverables only after accepting the spike.
`validate.py` must expose `--self-test`, `--mode synthetic|restricted`, `--root`
and `--report`; restricted mode is for an operator-authorized external directory,
never automatically invoked by CI or this proposal. Use explicit field allowlists,
reject unknown columns and synthetic records lacking a `syn-` ID prefix.
Synthetic data must cover all five outcomes, lawful flagged counterexample,
unflagged audit-worthy concern, disagreement, insufficiency and recusal.

Validate unique IDs/pairs, exactly one flagged and one unflagged root per complete
pair, two distinct non-conflicted final reviewers per reviewed sample, reference
closure, packet hashes, dates, finite nonnegative review time and allowed enums.
Require explicit exclusion/deviation accounting for incomplete pairs or review
replacement. For disagreements, require a distinct adjudicator and a reason;
retain both original reviews. Unresolved disagreement remains unresolved, never
an automatic majority vote. `report.synthetic.json` contains schema/check status,
counts and limitations, never a detection-accuracy field.

**Verify:** `python3 plans/019-pilot/validate.py --self-test` exits 0 and covers
rejecting duplicate sample/reviewer, leaked identity column, missing evidence,
missing adjudication, false legal establishment, absent approval, stale hash and
unflagged-as-lawful default. Then execute synthetic mode twice with separate
`--report` paths in a temporary directory; `cmp` must exit 0. No current script
is claimed to exist; these are the accepted spike's required interface/tests.

### 3. Complete a human-gated pilot only if independently authorized

Data steward supplies an approved fixed lawful extract and evidence outside Git;
record missing eligibility fields rather than guessing them. No executor connects
to production, recruits reviewers, sends packets or queries outside authorized
region scope. Operator performs access checks, freeze and sampling, runs the
validator against the restricted package, and independently verifies blinding
and safe storage. Two reviewers lock judgments before the custodian reveals
flags; the adjudicator records disagreements with evidence. If these actions are
not authorized or feasible, deliver a BLOCKED feasibility report and stop here.

**Verify:** operator runs
`python3 plans/019-pilot/validate.py --mode restricted --root "$PILOT_PRIVATE_DIR" --report "$PILOT_PRIVATE_DIR/quality.json"`.
Expected: exit 0 only with completed human acceptance, reference closure and
explicit accounting of every sampled root; report output must not print cases,
paths or identifiers. This command checks artifact quality, not truth. A human
steward signs off authority, source sufficiency and restricted access separately.

### 4. Report feasibility and decide whether a larger study is justified

Report denominator flow, document availability, review time, conflict/recusal,
blinding breaches and unresolved counts. Provide the five-category cross-tab by
flag group and raw reviewer-agreement fraction (identical outcomes / pairs of
completed independent reviews), plus disagreements by category before
adjudication. Keep insufficient/recused counts outside that fraction and visible.
Report stratum counts and matching limitations; suppress real small cells or
identity-bearing detail before any public disclosure. Do not label lawful
unflagged records "true negatives" for a corruption classifier.

Recommend proceed/refine/stop based on evidence retrieval and review feasibility,
not an accuracy target. Any future precision/recall/effectiveness study requires a
separately preregistered estimand, representative adjudicated sampling design,
justified sample size and primary statistical sources. This pilot supplies no
power calculation, population uncertainty interval or performance claim. Threshold
retuning ends holdout status; acquire a new holdout after changing the rule.

**Verify:** synthetic report schema requires all feasibility counts, limitations,
and a decision with rationale; rejects fields named `precision`, `recall`,
`accuracy`, `effectiveness` or `fraud_prevalence`. Operator verifies restricted
package hashes again before approving only the sanitized aggregate report.

## Runnable synthetic design check available now

This document-only check demonstrates pair/rating accounting and verifies that
unflagged is not a lawful label. It does not implement the future validator,
execute SQL or evaluate an indicator. Run from the repository root:

```bash
python3 - <<'PY'
import copy
import json
from hashlib import sha256

frame = [dict(sample_id='syn-a', pair_id='syn-p', flagged=True),
         dict(sample_id='syn-b', pair_id='syn-p', flagged=False)]
ratings = [dict(sample_id=s, reviewer_id=r, outcome=o)
           for s, o in [('syn-a', 'lawful_counterexample'),
                        ('syn-b', 'audit_worthy_anomaly')]
           for r in ['syn-r1', 'syn-r2']]

def check(rows, reviews):
    ids = [r['sample_id'] for r in rows]
    assert len(ids) == len(set(ids))
    assert all(set(r) == {'sample_id', 'pair_id', 'flagged'} for r in rows)
    assert all(r['sample_id'].startswith('syn-') for r in rows)
    for pair in {r['pair_id'] for r in rows}:
        assert sorted(r['flagged'] for r in rows if r['pair_id'] == pair) == [False, True]
    assert {r['sample_id'] for r in reviews} == set(ids)
    for sid in ids:
        rs = [r for r in reviews if r['sample_id'] == sid]
        assert len(rs) == 2 and len({r['reviewer_id'] for r in rs}) == 2
    return json.dumps({'sampled': len(ids), 'reviews': len(reviews),
                       'claim': 'synthetic artifact rehearsal only'}, sort_keys=True)

first = check(frame, ratings)
assert first == check(frame, list(reversed(ratings)))
for bad_frame, bad_reviews in [(frame + [frame[0]], ratings),
                              (frame, ratings[:-1]),
                              ([dict(frame[0], source_root_id='forbidden'), frame[1]], ratings)]:
    try:
        check(bad_frame, bad_reviews)
    except AssertionError:
        pass
    else:
        raise AssertionError('invalid fixture accepted')
assert next(r['outcome'] for r in ratings if r['sample_id'] == 'syn-b') == 'audit_worthy_anomaly'
assert sha256(first.encode()).hexdigest() == sha256(check(copy.deepcopy(frame), ratings).encode()).hexdigest()
print('PASS: synthetic accounting, rejection cases and deterministic output')
PY
```

## Commands and done criteria

This proposal needs no installs, source generation, formatting, build or database.
[README.md](../README.md) documents `just format`, `just test`, `just lint` and
`just build`; these become relevant only in a separately authorized source change.
For a later isolated backend reproduction the repository package command is
`cd src/backend && go test ./internal/service/contract_sum_increase/...` after
normal repository generation. Export integration tests additionally require a
verified disposable database; a skip is not a pass. Neither is run for this plan.

Proposal acceptance requires:

- [ ] `git diff --check` exits 0.
- [ ] The runnable Python block above prints its single `PASS` line.
- [ ] Every relative Markdown link resolves to a tracked file at this baseline.
- [ ] `git diff --name-only 8384a68b..HEAD` lists only this plan after commit.
- [ ] Maintainer can choose the proposed indicator, frame, evidence-access route,
  reviewers and budget without an implied production change.

A later spike is complete when its self-tests pass, repeated synthetic reports
are byte-identical, the eight-file scope is respected, and it delivers either an
accepted protocol or an explicit blocked feasibility decision. A real pilot is
complete only when each selected root has locked review/adjudication or a
recorded unresolved reason, the steward validates provenance and retention,
and disclosure review accepts the report. No minimum accuracy is a done criterion.

## STOP conditions and maintenance

Stop for unapproved data access, unresolved identity or chain linkage, unavailable
unflagged frame, development contamination, scope/auth uncertainty, conflicting
snapshot versions, missing source coverage, leaked score/flag labels, reviewer
conflicts without a qualified replacement, or legal claims without authoritative
evidence. Preserve original ratings and report missingness; never manufacture
negative labels or weaken matching to get a desired result. Stop if any gate
fails twice or the work needs files outside the accepted scope.

Future source corrections, rule thresholds, chain interpretation, regional
permissions and snapshot fixes can change eligibility and evidence. Version a new
protocol/extract on such changes; do not overwrite frozen results. Store no
unapproved study choice as durable project memory. Merging this proposal does
not authorize recruitment, execution, publication, threshold tuning or deployment.
