# Indicator catalogue

This catalogue summarizes the current screening intent. Exact behavior is
owned by the implementation and its versioned migrations. Monetary thresholds
are in Kazakhstan tenge (KZT). Configurable values may differ between
deployments, so an operator should publish the effective configuration with
any research result.

| Stable key | Screening rule and review evidence | Principal limitation |
| --- | --- | --- |
| `CONTRACT_SUM_INCREASE` | Compares the initial root-contract amount with the latest amendment-chain amount. The current signal uses growth of at least 15% and an initial amount of at least KZT 10 million. Review the root and latest contracts, amendment dates, sums, and scope. | Additional work, inflation, scope or design corrections may lawfully change the amount. |
| `SUPER_DUMPING` | Compares the root contract amount with the sum of its active, non-deleted plan items. The current signal uses a discount of at least 20% and a contract amount of at least KZT 10 million; deleted contracts and amendment rows are excluded. Review the estimate, delivery, quality, and later amendments. | An inaccurate estimate, a scope change, or a new technology may explain a large discount. Outside competitive methods this is an estimate-comparison cue, not bidding evidence. |
| `MINIMAL_DUMPING` | For known competitive methods, uses the same active-plan-to-contract discount and selects values strictly above 0% and below 5% for non-deleted root contracts of at least KZT 10 million. Direct awards and unknown methods are excluded. Review participation and estimate quality. | An accurate estimate and ordinary competition can produce a near-zero discount. Unknown methods require classification before this rule is applicable. |
| `ANOMALOUS_PRICES` | Compares an active, non-deleted item priced at least KZT 100,000 with a positive median for the same TRU, unit, and contract financial year; at least three values are required and the current deviation threshold is 15%. Both targets and internal medians exclude deleted contracts and inactive or deleted items. The named comparator must actually cross the threshold; Goszakup takes precedence when both do. | Quality, configuration, logistics, quantity, and unit errors can make superficially similar items incomparable. |
| `UNIT_QUANTITY_ANOMALIES` | Compares unit price with the mean for the same TRU, unit, and year. The current signal requires at least 30 items and an absolute distance of at least three standard deviations. Review the comparison distribution and item details. | Prices need not be normally distributed; the 3-sigma rule is a heuristic, not an estimated corruption risk. |
| `CONTRACT_FRAGMENTATION` | Groups at least two contracts up to KZT 3 million between the same buyer and supplier for one TRU in a calendar three-month block. Review grouped contracts and payments. | Repeat delivery, staged funding, or urgent demand may lawfully create a group. |
| `DUPLICATE_PLAN_COSTS` | Within one contract, finds at least two active plan items identical by TRU, unit, description, price, quantity, and amount. Review the original plan lines and funding or delivery structure. | Identical batches may intentionally be separated by stage, location, or funding source. |
| `REPEATED_NEED` | For one buyer within 90 days, finds contracts with the same TRU, unit, normalized description, quantity, and allocated amount. Review the contracts, payments, dates, and source descriptions. | Routine replenishment or staged demand can recur; exact matching can miss lightly edited duplicates. |
| `MULTI_SUPPLIER_FRAGMENTATION` | Groups the same need within a 30-day window by buyer, region, method, TRU, unit, and description. The current signal requires at least three contracts or two suppliers; the default maximum contract amount is KZT 3 million. | Lots, capacity constraints, timing, or supply diversification may explain the group; it does not prove common supplier control. |
| `PARTNERSHIP_INTENSITY` | Measures a buyer–supplier pair's joint contracts as a share of each participant's annual contracts. The current signal requires at least five contracts and a 70% share for either party. Review both participants' wider activity. | Specialization, geography, a narrow market, or low volume may lawfully cause concentration. |
| `JOINT_BIDDERS` | Measures tenders shared by a supplier pair within a month and year. At least three shared tenders are required; the configured overlap threshold is used, with a 70% code fallback. Review tender membership, outcomes, and the wider market. | Repeated bidder sets occur naturally in small or specialized markets. Co-bidding alone does not show coordination. |
| `DIRECT_AWARD_CONCENTRATION` | By buyer, year, and four-digit TRU category, examines categories with at least KZT 10 million in direct-award spending and a direct-award share of at least 70%; the current supplier signal requires at least 60% of that amount across at least three contracts. | Exceptional grounds, compatibility, natural monopoly, or a narrow market may justify concentration. |
| `SHARED_SUPPLIER_CONTACTS` | Links groups of two to ten suppliers sharing an email, phone, domain, or address. A shared address counts only with co-bidding or a common buyer. Review the relationship evidence without treating the contact as ownership evidence. | Accountants, corporate groups, business centers, franchises, or shared providers can lawfully reuse contact details. |
| `ACCELERATED_PAYMENTS` | Finds non-deleted contracts of at least KZT 10 million with a positive payment on or after the signing date and strictly before five days have elapsed. The creation date is used only if signing date is absent; the displayed reference date follows the same rule. Review payment records and performance documents. | Advances, ready stock, emergency procurement, or corrected dates may explain the timing. |
| `SEASONAL_YEAR_END_SPIKE` | Selects buyer–supplier–method groups where positive December payments are at least 40% of the annual total, annual payments are at least KZT 10 million, and at least three payments exist. | Work seasonality, budget schedules, and lawful milestone completion can concentrate payments in December. |
| `PAYMENT_WITHOUT_ACT` | In method/year cells with a non-deleted act on at least 80% of at least 30 root-contract chains, finds non-deleted roots of at least KZT 10 million with no ingested act anywhere in their chain. Root payments must have a positive net total and either an earliest positive payment within 0–30 days of signing (creation-date fallback), or a net paid share of at least 80%. | Payment totals remain scoped to the root record: legacy cross-amendment payment identity is not proven. Missing or delayed exports, alternative documents, and lawful advances can create false signals. Act presence does not establish valid acceptance or delivery. |
| `ANOMALOUS_PREPAYMENT` | Compares prepayment within year, method, and TRU groups of at least 30 items. The current signal requires prepayment of at least 50% and a robust deviation of at least three, using the 1.4826 MAD scale. A zero MAD leaves the score unavailable and does not trigger this rule; payment within 15 days is context. | Industry practice, imports, made-to-order goods, or material funding may justify a high advance. A constant reference group cannot provide this standardized deviation. |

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
