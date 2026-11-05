# Research and product development

AdalQarau is a procurement analytics product and the shared empirical base
for two master's theses and publications based on those theses. The research
uses the product's data, analytical methods, and analyst workflows. Research
findings can lead to improvements in AdalQarau.

## The two research directions

| Researcher | Thesis | Primary focus | Research repository |
| --- | --- | --- | --- |
| Roman Vassilchenko | Intelligent Methods for Analyzing and Detecting Anomalies in Tender Procurement Data | Anomaly analysis and detection methods, their evidence and evaluation | [`research/roma/master-thesis`](../research/roma/master-thesis/README.md) |
| Alexandr Tyulkov | Development of Visual Analytics Methods for Interpreting Anomalies in Tender Procurement Data | Data analysis and visual representation methods for interpreting anomalies, with academic justification and evaluation | [`research/alex/master-thesis`](../research/alex/master-thesis/README.md) |

Alexandr's research studies how analytical transformations and visual methods
change what an analyst can infer from procurement data. This includes choices
of aggregation and normalization, regional and temporal comparisons,
relationships between indicators, and interactive exploration of supporting
evidence. Evaluation should address the accuracy and usefulness of those
interpretations for defined analyst tasks.

The two directions can share data and implementation work. Each thesis must
state its own research questions, methods, contribution, and limitations, and
attribute reused work. A useful product feature is a practical outcome;
academic claims also require evidence and evaluation.

## Repository responsibilities

- `src/`, `docs/`, and `infra/` own the product implementation, shared API
  contracts, product methodology, and operational documentation.
- Each thesis directory under `research/` owns its manuscript, related
  publication drafts, literature notes, and research-specific analysis and
  evaluation artifacts. See [`research/README.md`](../research/README.md).
  The former `adalqarau-master-roma` and `adalqarau-master-alex` repositories
  are superseded by these directories.
- Research prototypes belong with the study until they are adopted into the
  product through its normal engineering and verification process.

Use [the methodology documentation](methodology/README.md) for product
indicator definitions and responsible interpretation. Do not treat a thesis's
historical description of the product as the current implementation contract.

## Evidence and reproducibility

A research result should identify the data snapshot, population, unit of
analysis, denominator, indicator definitions, and relevant implementation
revision. The same product can support studies with different time periods or
indicator sets; their counts and findings are specific to those study inputs.

Keep proposed methods, implemented features, and measured results distinct.
Describe evaluation protocols and retain the evidence needed to support
reported results in the research repository, subject to data access and privacy
rules. Cite shared methods and prior publications where they are used.

Risk indicators support human review. Neither a detection result nor a visual
pattern establishes corruption or another legal violation.
