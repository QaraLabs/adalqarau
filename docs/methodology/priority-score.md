# Contract review priority, algorithm 4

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
| Repeated buyer–supplier contracts | 20 | Other non-deleted root contracts between the same parties in the financial year. This is recurrence, not a finding of unlawful fragmentation. Unavailable when the BIN of a party is unknown. |
| Relationship concentration | 20 | The greater of the pair's two shares in the financial year: its joint ordinary one-year contracts as a share of all such contracts of the customer, and of the supplier. A share of at least 40%, 60%, or 80% gives 40, 70, or 100. A party with few contracts has a high share by construction; specialization and narrow markets can also explain a high value. Unavailable when the BIN of a party is unknown. |
| Discount followed by early amount growth | 15 | The existing compound rule combines the initial discount with an early amendment increase: a super-dumping discount of at least 20%, a reported sum increase of at least 15%, and a first amendment above the original sum no later than 120 days after the contract. The limit is the same time of day 120 days later in Asia/Almaty, not the end of that day. Review both amounts, dates, and scope. |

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

## Reading the score with the contract sum

The weights are policy choices. The score has not been shown to rank problem
contracts above other contracts of similar size, and no factor measures how
large a contract is. A review should therefore read the sum next to the score.
The list shows both and can be sorted by either. Contracts with equal scores
are ordered by sum, the largest first, and then by identifier, in the list and
in its export.

## Versioning and coverage

Score rows and score-history events carry `algorithm_version`. Current lists,
exports, and company score projections use version 4. History rows written
under an earlier version stay identifiable by that column and must not be
presented as a comparable time series across a version change. An absent
company score is displayed as unknown, not as a measured zero.

Version 4 differs from version 3 in two factors. In the relationship factor,
contracts whose buyer or supplier has no BIN are no longer counted as
contracts of one pair, and the factor is unavailable for them. Neither the
shares of that factor nor the amendment chain of the discount-and-growth
factor include deleted contracts any longer. The discount is measured from the
items the contract was signed for, also after an amendment; before, it was
missing for many amended contracts, the only ones this factor can apply to. See
[Deleted contracts and withdrawn items](indicators.md#deleted-contracts-and-withdrawn-items).

Every nightly analytics build recalculates the score of all eligible root
contracts from the build's frozen facts; there is no incremental or batched
pass. The score history appends a row per contract when a build is published
and the score, the review level, or the algorithm version differs from the
contract's latest row, or when that row is from an earlier calendar month in
Kazakhstan. Every contract therefore has at least one row per month even when
its score is unchanged. History rows are never updated or deleted; only the
analytics builds themselves are pruned (three published builds are kept).
The first build after a version change appends a row for every scored
contract, so the company risk trend restarts under the new version.

The calculation timestamp is the publication time of the build, not the date
when all source records were verified. A stale marker and factor availability
answer different questions and must both remain visible. A build is skipped
when its inputs are unchanged, so the latest build can be older than the
latest source change. Contextual signals and derived factors reflect the
build's snapshot of the source tables; the timestamp must not be described as
complete source coverage.

For research, freeze the cohort, source state, algorithm version, effective
weights, status filters, code revision, and extraction time. An archived
sensitivity result for an earlier algorithm version does not validate version 4. See
[validation and reproducibility](validation-and-reproducibility.md).
