# AdalQarau methodology

AdalQarau turns Kazakhstan public-procurement records into explainable signals
for human review. An indicator means that a record matches a declared
screening rule. It is not a finding of corruption, fraud, collusion, or another
legal violation.

The methodology has four design goals:

1. **Traceability.** Each result can be linked to source records and calculated
   evidence.
2. **Explainability.** Rules, eligibility conditions, thresholds, and known
   counterexamples are inspectable.
3. **Reproducibility.** Code, schema migrations, configuration, source
   watermark, and output checksums can identify a calculation run.
4. **Human control.** Indicators prioritize review; people assess context and
   decide whether any follow-up is justified.

The seventeen rules are grouped into four families for navigation only:

- cost and price;
- planning and fragmentation;
- relationship and concentration;
- payment and execution.

Every rule remains a separate detector with its own eligibility conditions,
evidence, threshold, and stable implementation key. The composite suspicious
contract score is a prioritization surface, not an additional detector or a
probability of misconduct.

## Documentation

- [Indicator catalogue](indicators.md) — current rules, rationale, evidence,
  and principal limitations.
- [Contract review priority](priority-score.md) — score inputs, missing-data
  policy, versioning, and recalculation coverage.
- [Data provenance](data-provenance.md) — source boundaries and the provenance
  an operator should preserve.
- [Validation and reproducibility](validation-and-reproducibility.md) — what
  has and has not been validated, and how to record a reproducible run.
- [Responsible use](responsible-use.md) — interpretation, privacy, and review
  safeguards.
- [September 2026 review](2026-09-review.md) — research, corrections, and the
  limits of the available evidence.
- [30 September verification](2026-09-30-verification.md) — measured v2
  coverage, company projections, deployment, and thesis evidence status.

## Scientific lineage

The initial AdalQarau design is described in:

> Roman Vassilchenko, Vladislav Goncharov, and Alibek Orynbek, “Intelligent
> Tender Procurement Analysis: Comparative Study of International Systems and
> Kazakhstan's Adalqarau Platform,” *2026 IEEE 6th International Conference on
> Smart Information Systems and Technologies (SIST)*, pp. 1–5, 2026.
> <https://doi.org/10.1109/SIST61674.2026.11596143>

The repository-level citation is available in [`CITATION.cff`](../../CITATION.cff).
Implementation details can evolve after a publication. For current behavior,
the checked-out source code and migrations take precedence over historical
descriptions; cite a release or commit when reporting results.

## Scope of the evidence

The current evidence supports inspectable rule definitions, implementation
traceability, and operational materialization. It does **not** establish known
precision, recall, fraud prevalence, causal effects, or improved investigative
outcomes. Those claims require a representative, independently adjudicated
sample and appropriate uncertainty estimates.
