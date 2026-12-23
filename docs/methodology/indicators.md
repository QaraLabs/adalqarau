# Indicator catalogue

This catalogue summarizes the current screening intent. Exact behavior is
owned by the implementation and its versioned migrations. Monetary thresholds
are in Kazakhstan tenge (KZT). Configurable values may differ between
deployments, so an operator should publish the effective configuration with
any research result.

| Stable key | Screening rule and review evidence | Principal limitation |
| --- | --- | --- |
| `CONTRACT_SUM_INCREASE` | Compares the initial root-contract amount with the latest amendment-chain amount. The current signal uses growth of at least 15% and an initial amount of at least KZT 10 million. Review the root and latest contracts, amendment dates, sums, and scope. | Additional work, inflation, scope or design corrections may lawfully change the amount. |
| `SUPER_DUMPING` | Compares the root contract amount with the sum of its plan items [as signed](#deleted-contracts-and-withdrawn-items). The current signal uses a discount of at least 20% and a contract amount of at least KZT 10 million; deleted contracts and amendment rows are excluded. Review the estimate, delivery, quality, and later amendments. | An inaccurate estimate, a scope change, or a new technology may explain a large discount. Outside competitive methods this is an estimate-comparison cue, not bidding evidence. |
| `MINIMAL_DUMPING` | For known competitive methods, uses the same plan-to-contract discount and selects values strictly above 0% and below 5% for non-deleted root contracts of at least KZT 10 million. Direct awards and unknown methods are excluded. Review participation and estimate quality. | An accurate estimate and ordinary competition can produce a near-zero discount. Unknown methods require classification before this rule is applicable. |
| `ANOMALOUS_PRICES` | Compares an item, as signed, priced at least KZT 100,000 with its group: the prices of the same TRU, unit, and contract financial year, of which there must be at least 30. The current signal requires a price of at least `Q3 × (Q3 / Q1)^1.5` and at least 15% above the group's median. Only high prices are selected. Review the quartiles, the median, the boundary, and the number of prices stored with the signal, then the item descriptions. See [Unusually high prices](#unusually-high-prices). | One TRU code can cover different goods. Quality, configuration, logistics, quantity, and unit errors also make superficially similar items incomparable. |
| `UNIT_QUANTITY_ANOMALIES` | Compares unit price with the mean for the same TRU, unit, and year. The current signal requires at least 30 items and an absolute distance of at least three standard deviations. Review the comparison distribution and item details. | Prices need not be normally distributed; the 3-sigma rule is a heuristic, not an estimated corruption risk. |
| `CONTRACT_FRAGMENTATION` | Groups at least two contracts with a [signed or actual amount](#contracts-without-an-amount) up to KZT 3 million between the same buyer and supplier for one TRU in a calendar three-month block. Review grouped contracts and payments. | Repeat delivery, staged funding, or urgent demand may lawfully create a group. |
| `DUPLICATE_PLAN_COSTS` | Within one contract, finds at least two plan items identical by TRU, unit, description, price, quantity, and amount. Review the original plan lines and funding or delivery structure. | Identical batches may intentionally be separated by stage, location, or funding source. |
| `REPEATED_NEED` | For one buyer within 90 days, finds contracts with the same TRU, unit, normalized description, quantity, and allocated amount. Review the contracts, payments, dates, and source descriptions. | Routine replenishment or staged demand can recur; exact matching can miss lightly edited duplicates. |
| `MULTI_SUPPLIER_FRAGMENTATION` | Groups the same need within a 30-day window by buyer, region, method, TRU, unit, and description. The current signal requires at least three contracts or two suppliers; the default maximum [signed or actual contract amount](#contracts-without-an-amount) is KZT 3 million. | Lots, capacity constraints, timing, or supply diversification may explain the group; it does not prove common supplier control. |
| `PARTNERSHIP_INTENSITY` | Measures a buyer–supplier pair's joint contracts as a share of each participant's annual contracts. The current signal requires at least five contracts and a 70% share for either party. Review both participants' wider activity. | Specialization, geography, a narrow market, or low volume may lawfully cause concentration. |
| `JOINT_BIDDERS` | Measures the tenders that a pair or a group of three suppliers shares in a calendar month, as a share of each supplier's tenders of that month. At least three shared tenders and a share of at least 70% for one of the suppliers are required. The 70% is fixed: the stored setting `frequent_cobidders_threshold` does not change it. Review tender membership, outcomes, and the wider market. | Repeated bidder sets occur naturally in small or specialized markets. Co-bidding alone does not show coordination. |
| `DIRECT_AWARD_CONCENTRATION` | By buyer, year, and four-digit TRU category, examines categories with at least KZT 10 million in direct-award spending and a direct-award share of at least 70%; the current supplier signal requires at least 60% of that amount across at least three contracts. | Exceptional grounds, compatibility, natural monopoly, or a narrow market may justify concentration. |
| `SHARED_SUPPLIER_CONTACTS` | Links groups of two to ten suppliers sharing an email, phone, domain, or address. A shared address counts only with co-bidding or a common buyer. Review the relationship evidence without treating the contact as ownership evidence. | Accountants, corporate groups, business centers, franchises, or shared providers can lawfully reuse contact details. |
| `ACCELERATED_PAYMENTS` | Finds non-deleted contracts of at least KZT 10 million with a positive payment on or after the signing date and strictly before five days have elapsed. The creation date is used only if signing date is absent; the displayed reference date follows the same rule. Review payment records and performance documents. | Advances, ready stock, emergency procurement, or corrected dates may explain the timing. |
| `SEASONAL_YEAR_END_SPIKE` | Selects buyer–supplier–method groups where positive December payments are at least 40% of the annual total, annual payments are at least KZT 10 million, and at least three payments exist. | Work seasonality, budget schedules, and lawful milestone completion can concentrate payments in December. |
| `PAYMENT_WITHOUT_ACT` | In method/year cells with a non-deleted act on at least 80% of at least 30 root-contract chains, finds non-deleted roots of at least KZT 10 million with no ingested act anywhere in their chain. Root payments must have a positive net total and either an earliest positive payment within 0–30 days of signing (creation-date fallback), or a net paid share of at least 80%. | Payment totals remain scoped to the root record: legacy cross-amendment payment identity is not proven. Missing or delayed exports, alternative documents, and lawful advances can create false signals. Act presence does not establish valid acceptance or delivery. |

## Deleted contracts and withdrawn items

One rule holds for every indicator and for the priority score. A contract that
the source marks as deleted is no evidence: it creates no signal, is not
counted in any total, share, or group, and is no part of an amendment chain.
It does not place its tender in a month either. An act counts only while it is
not deleted. The rows above do not repeat this unless the rule needs it to be
understood.

A planned item counts when it says what the contract was **signed** for:

- an item that is active and not deleted counts;
- a deleted or inactive item counts when its contract was changed after it was
  signed: the contract has an amendment that is not deleted, or its status says
  that it was amended (450, 455), is being or has been terminated (345, 340,
  350), or was transferred to another party (456, 460, 462, 463, 464);
- on any other contract a deleted item was withdrawn and does not count. This
  includes contracts that were executed (390, 375), expired (470), or never
  concluded (330, 461).

The second rule is needed because the source marks the items of the original
contract as deleted as soon as an amendment is registered or the contract is
terminated. That does not withdraw the purchase, and evidence that existed on
the day of signing must not vanish with it. The status names are those of the
public contract register.

No item counts twice. Indicators read original contracts only, so the copy that
an amendment holds is not read with them. Versions of one item inside one
contract, which share the source's parent identifier, count once: the current
version, or else the last one. The comparison of a price says when an item is
from the signed version and no longer in force.

Two limits remain. An item withdrawn while the contract was in force counts
again if the contract is amended or terminated later, because the source does
not say why an item is deleted. And where the source replaces an item without
naming its parent, the old and the new item both count.

The average prices of a catalogue code over time read amendments as well, so
they use the items currently in force.

Until December 2026 `CONTRACT_SUM_INCREASE`, `PARTNERSHIP_INTENSITY`,
`JOINT_BIDDERS`, `SHARED_SUPPLIER_CONTACTS`, and the pair shares of the
priority score counted deleted contracts, and `CONTRACT_FRAGMENTATION`,
`MULTI_SUPPLIER_FRAGMENTATION`, and the market of a joint-bidder group counted
every deleted item, while the indicators of prices, quantities, duplicates,
discounts, repeated need, and direct awards counted none, also after an
amendment. Signals that rested on deleted contracts or withdrawn items alone
disappear. Signals of amended, terminated, and transferred contracts appear in
the second group of indicators. Other values change: the prices of these
contracts join the comparison groups and move their medians and boundaries,
category totals and the discount factor of the priority score include them, a
share grows when a deleted contract leaves its denominator, and an amendment
chain ends at its last contract that was not deleted.

The totals of the statistics pages (contracts, suppliers, customers, planned
items) describe the source and still include deleted contracts, amendments,
and withdrawn items.

## Contracts without an amount

The source leaves the actual amount of many contracts empty, and sometimes the
signed one. A missing amount is stored as 0 and means that the amount is
unknown, not that the contract is small. A rule with a lower limit never
selects it, and a rule that divides by an amount needs one greater than 0.

`CONTRACT_FRAGMENTATION` and `MULTI_SUPPLIER_FRAGMENTATION` are the rules with
an upper limit. A contract is within it when its signed or its actual amount
is known, greater than 0, and within the limits. A contract signed for more
than the limit therefore counts only when its actual amount is known and
within it, and a contract with neither amount does not count.

Until backend 4.0.0 a missing amount passed as 0 and so was under the limit.
On the contracts of 2016–2024, 394 contracts of at least KZT 10 million
carried the signal of `CONTRACT_FRAGMENTATION` and 2,140 that of
`MULTI_SUPPLIER_FRAGMENTATION` for this reason. Such signals disappear, groups
lose these contracts from their number and total, and a group left with too few
contracts is no longer reported. Results of these two indicators computed with
earlier revisions are not comparable with current ones; record the
implementation revision with any extract.

## Retired rules

`ANOMALOUS_PREPAYMENT`, a robust outlier rule for high prepayment shares of
plan items, was retired in November 2026 because its observed signal volume
was negligible. Results calculated before that release may include it; record
the implementation revision with any such extract.

## Unusually high prices

`ANOMALOUS_PRICES` examines the items, as signed, of non-deleted root
contracts. When the description of a single piece, set, or lot names a number
of pieces, the price per piece is compared instead of the price. With Q1 and Q3
the quartiles of the group, an item is a signal when its compared price is at
least

- `Q3 × (Q3 / Q1)^1.5`, and
- 15% above the median.

The first condition is Tukey's upper fence, `Q3 + 1.5 × IQR`, on the logarithm
of the price, because prices are strongly skewed. The second decides when the
prices of a group hardly differ: with equal quartiles the fence is the upper
quartile itself. The greater of the two values, rounded up to the tiyn, is the
boundary. It is stored with both quartiles, the median, and the number of
prices, and the comparison uses exactly the stored boundary, so a reviewer can
repeat the decision from the numbers shown.

The quartiles are prices of the group: of `n` prices in ascending order, the
one at the zero-based position `floor(n × 0.25)` or `floor(n × 0.75)`
(ClickHouse `quantilesExact`). The median of an even number of prices is the
mean of the two middle ones.

Low prices are not signals of this indicator. `SUPER_DUMPING` and
`MINIMAL_DUMPING` examine the discount of a contract from its planned amount.
The portal's ENS-TRU reference price is a median without a distribution. It is
shown beside the comparison where it exists and never creates a signal.

The settings `anomalous_price_min_price` (100,000),
`anomalous_price_percentage_threshold` (15), `anomalous_price_min_group_size`
(30), and `anomalous_price_fence_multiplier` (1.5) hold the thresholds; a
setting that is absent has the default given here.

### Why the rule changed

Until December 2026 an item was a signal when its price was at least 15% away,
in either direction, from the median of a group of at least three prices, or
from the reference price. One TRU code mixes kinds of goods. The upper quartile
of a group is typically 2–3 times the lower one for goods and 5–7 times for
services and works, so a distance of 15% is ordinary. The rule selected nearly
everything it could evaluate:

| Contracts of 2016–2024 | Previous rule | Current rule |
| --- | --- | --- |
| Contracts that can be evaluated | 3,431,589 | 3,200,735 |
| Contracts with a signal | 2,922,711 (85.2%) | 155,346 (4.9%) |
| Goods | 75.7% | 13.7% |
| Works | 87.8% | 1.8% |
| Services | 87.7% | 3.6% |
| Original contracts with at least one direct signal of any indicator | 29.8% | 7.5% |

Source: contracts of 2016–2024 in the registry copy of 21 December 2026. The
current rule was evaluated there without the price per piece and without the
items that amended and terminated contracts were signed for, which it did not
count at the time. The previous rule
accounted for 87% of the original contracts with a direct signal. This share
is not the size of the review queue, which holds only contracts in a preventive
status and is ordered by the [priority score](priority-score.md); that score
does not use this indicator.

These figures show that the current rule separates fewer and more extreme
prices. They do not show that the contracts it selects are more often problem
contracts. Results computed with earlier revisions are not comparable with
current ones; record the implementation revision with any extract.

## Evidence standard

A useful indicator result should expose the measured unit, source identifiers,
time period, comparison group where applicable, calculated value, effective
threshold, and enough related records to inspect a lawful counterexample. A
count or score without this lineage is not sufficient evidence for an adverse
decision.

## Research basis

The catalogue draws on the published AdalQarau SIST paper, procurement red-flag
guidance from the Open Contracting Partnership, World Bank, and OECD, and
empirical work on procurement prices, year-end spending, concentration, and
bidder networks. These sources motivate what may deserve review; they do not
validate AdalQarau's deployment-specific thresholds.

- [AdalQarau SIST paper](https://doi.org/10.1109/SIST61674.2026.11596143)
- [Open Contracting Partnership red-flags guide](https://www.open-contracting.org/resources/red-flags-in-public-procurement-a-guide-to-using-data-to-detect-and-mitigate-risks/)
- [World Bank warning signs in procurement](https://documents1.worldbank.org/curated/en/223241573576857116/pdf/Warning-Signs-of-Fraud-and-Corruption-in-Procurement.pdf)
- [OECD Guidelines for Fighting Bid Rigging in Public Procurement](https://www.oecd.org/en/publications/2025/09/oecd-guidelines-for-fighting-bid-rigging-in-public-procurement-2025-update_127880ea/full-report/component-5.html)
- [Liebman and Mahoney on year-end spending](https://doi.org/10.1257/aer.20131296)
