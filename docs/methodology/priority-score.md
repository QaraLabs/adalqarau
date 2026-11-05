# Contract review priority, algorithm 3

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
| Relationship concentration | 20 | The greater of the pair's two shares in the financial year: its joint ordinary one-year contracts as a share of all such contracts of the customer, and of the supplier. A share of at least 40%, 60%, or 80% gives 40, 70, or 100. A party with few contracts has a high share by construction; specialization and narrow markets can also explain a high value. |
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
exports, and company score projections use version 3. Version 2 compared the
concentration share, a value from 0 to 1, with bands of 40, 60, and 80 meant
as percentages, so the factor was available but never contributed and no
score exceeded 75. Version 3 compares the share with 0.4, 0.6, and 0.8 and
changes nothing else. Historical version 1 and 2 events remain identifiable
under the configured history-retention policy; they must not be presented as
a comparable time series across a change.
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
version 1 sensitivity result does not validate version 2 or 3. See
[validation and reproducibility](validation-and-reproducibility.md).
