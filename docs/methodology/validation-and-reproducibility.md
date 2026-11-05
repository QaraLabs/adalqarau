# Validation and reproducibility

## Current validation status

AdalQarau is an explainable design-science artifact and operational screening
system. Its rules can be inspected, recalculated, and challenged individually.
This establishes a basis for implementation verification; it does not by
itself establish detection accuracy.

The published SIST paper reports that five public-procurement auditors reviewed
the earlier threshold candidates and that the system was piloted for six months
in two regional offices. The publication does not provide the case-level
outcomes, participant-selection protocol, elicitation instrument, individual
ratings, disagreement procedure, or a representative labelled evaluation set.
Those facts should therefore be treated as historical design input rather than
as a precision/recall study.

Eight rules added after that publication are development hypotheses motivated
by traceable source fields, literature, implementation work, and a
judicial-case corpus:

- `SEASONAL_YEAR_END_SPIKE`;
- `DUPLICATE_PLAN_COSTS`;
- `UNIT_QUANTITY_ANOMALIES`;
- `DIRECT_AWARD_CONCENTRATION`;
- `REPEATED_NEED`;
- `MULTI_SUPPLIER_FRAGMENTATION`;
- `PAYMENT_WITHOUT_ACT`;
- `SHARED_SUPPLIER_CONTACTS`.

A ninth, `ANOMALOUS_PREPAYMENT`, was retired in November 2026 because its
observed signal volume was negligible; it was never validated.

Because the same corpus helped formulate these rules, matches in that corpus
are not independent validation. No claim of known precision, recall, fraud
prevalence, causal effect, or superior examination yield should be made until a
representative external or post-freeze sample is independently adjudicated.

## Reproducing a calculation

1. Check out an immutable release or commit and record it.
2. Create an isolated database and apply the repository's migrations in order.
3. Load a lawfully obtained fixed snapshot or a documented synthetic fixture.
4. Record source coverage, extraction watermark, database version, and
   non-secret effective configuration.
5. Run the relevant materialization through the documented application job,
   not an altered one-off query.
6. Export results in deterministic key order and record row counts and
   checksums.
7. Inspect record-level evidence and compare the implementation with the rule
   documented for that commit.
8. Report missing fields, exclusions, incomplete jobs, and any deviation from
   the released procedure.

A rerun against a changing live source is not an exact reproduction. Exact
comparison requires a fixed input snapshot or a versioned extract. Historical
intermediate eligibility and deduplication counts also cannot be inferred from
final materialized rows unless the run recorded them explicitly.

## Recommended effectiveness study

Before claiming predictive performance:

1. preregister the rules, thresholds, sampling frame, outcomes, and analysis;
2. freeze development data and use a later or external holdout;
3. sample flagged and matched unflagged units across indicator families,
   regions, years, methods, and sectors;
4. blind reviewers to the indicator and score where practicable;
5. use at least two qualified reviewers and record adjudication and conflicts;
6. distinguish data error, lawful counterexample, policy concern, audit-worthy
   anomaly, and legally established misconduct;
7. report uncertainty, missingness, selection bias, and per-stratum results;
8. document false-positive costs and the operational capacity of the review
   queue.

Threshold-sensitivity and ranking-stability studies remain valuable, but they
measure workload and robustness rather than truth. A threshold that produces a
smaller queue is not necessarily more accurate.
