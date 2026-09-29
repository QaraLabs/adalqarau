# Contract review priority, algorithm 2

The score orders contracts for human review. It is neither a probability of
misconduct nor a measurement of financial damage. A low score can coexist with
incomplete source data; inspect the availability of each factor.

## Inputs and formula

Only non-deleted root contracts in the configured preventive statuses enter
the current ranking. Amendments provide evidence for their root and do not
become additional independent contracts in the score.

| Factor | Default weight | Interpretation |
| --- | ---: | --- |
| Low competition | 25 | Distinct non-empty bidder BINs from a completed participant fetch, for explicitly recognized competitive methods. Zero captured bidders is unavailable evidence. |
| Repeated buyer–supplier contracts | 20 | Other non-deleted root contracts between the same parties in the financial year. This is recurrence, not a finding of unlawful fragmentation. |
| Relationship concentration | 20 | Materialized buyer–supplier concentration evidence; specialization and narrow markets can explain a high value. |
| Discount followed by early amount growth | 15 | The existing compound rule combines the initial discount with an early amendment increase. Review both amounts, dates, and scope. |

With the default configuration, the score is the rounded, bounded sum
`(25 × competition + 20 × recurrence + 20 × concentration + 15 × amendment) / 80`,
where available factor values range from 0 to 100. An unavailable factor
contributes zero and retains its unavailable marker. The denominator includes
all four configured weights: missing evidence cannot inflate the remaining
factor to a score of 100. For example, a sole maximum competition signal
contributes 31 points, not 100. Effective stored weights must accompany a
research extract; the defaults are policy choices, not trained probabilities.

The legacy `price_deviation` factor is disabled. It compared contract amount
with executed amount, which does not establish a market-price deviation. Its
key remains in the additive API contract with zero contribution. Item-level
price comparison remains available through its separate, inspectable detector.
The other detector matches are contextual evidence; a raw count of overlapping
matches does not constitute independent corroboration.

The default review bands are low below 60, medium from 60 through 79, and high
from 80. Clients use the server's stored band for filtering and display. These
cutoffs express a review policy and have no established predictive accuracy.
If every scored factor is unavailable, the level is unknown; the numeric zero
is a transport placeholder and is excluded from company score aggregates.

## Versioning and coverage

Score rows and score-history events carry `algorithm_version`. Current lists,
exports, and company score projections use version 2. Historical version 1
events remain identifiable under the configured history-retention policy;
they must not be presented as a comparable time series across the change.
An absent company score is displayed as unknown, not as a measured zero.
Monthly observations are retained even when the score is unchanged. The
default 90-day retention does not provide a complete six-month history.

Recalculation processes ordered batches of root contracts and checkpoints each
committed batch. The initial version transition requires a complete pass;
partial output must be identified as incomplete until the generation finishes.
The calculation timestamp records score computation, not the date when all
source records were verified. A stale marker and factor availability answer
different questions and must both remain visible.

Changes to a root or child contract and newly completed participant collection
make the root eligible again. Every retained score is also revisited in a new
calendar month. A change confined to a derived signal or concentration table,
without one of those source timestamps changing, can wait for that monthly
pass. This limits freshness of contextual signals and derived factors; the
latest calculation timestamp must not be described as complete source coverage.

For research, freeze the cohort, source state, algorithm version, effective
weights, status filters, code revision, and extraction time. An archived
version 1 sensitivity result does not validate version 2. See
[validation and reproducibility](validation-and-reproducibility.md).
