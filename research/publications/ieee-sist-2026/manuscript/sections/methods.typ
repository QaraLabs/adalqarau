// ============================================
// III. METHODS
// ============================================

#import "common.typ": changed

= Methods

This section describes how a risk detection framework was created. It makes use of algorithms and a great deal of data to identify patterns relating to risks. It does not require past examples of fraud.

== Dataset

The data is from Kazakhstan's GosZakup platform, goszakup.gov.kz, introduced by Law No. 434-V in 2015 @law434v2015. The platform is used in all 20 regions by 577,888 users, trading 12.37 trillion tenges (\$24 billion) annually @ocp2025kazakhstan.


The data was obtained using an API named GosZakup, and the data is updated every 10 minutes. The dataset includes 14,472,420 contracts from 2016 to 2026. It involves 197,342 buyers and 800,877 suppliers.

Each contract has a buyer and supplier ID, planned and actual contract values, dates, procurement method, region, and a list of all bidders.

== Preprocessing

The raw data was cleaned and validated. Company identification numbers (BIN/IIN) were checked for mistakes. Duplicate contracts were removed.

Region codes were standardized. Dates were checked to make sure they are logical. Prices were checked to be sure they are valid numbers.

Different indicators use different price thresholds. Most indicators check contracts over 10 million tenge (\$20,000). The anomalous price indicator uses a 100,000 tenge threshold. The contract fragmentation indicator uses a 3 million tenge threshold.

== Data Analysis Methods

The framework consists of eight mathematical algorithms. These are distributed in three categories: price-based, relationship-based, and process-based.

Indicators based on price look for unusual prices, indicators based on relationship look for unusual relationships between corporations, indicators based on process look for unusual violations of rules.

An answer of "yes" or "no" is given for each of these indicators, which makes these results easy to comprehend for users. These levels were established with the assistance of procurement experts from the government.

== Proposed Analytical Framework

The use of the AdalQarau framework is a rule-based method. This method is the same as what is used by the EU in their ARACHNE framework. It does not use a machine learning method. This is because, in Kazakhstan, information regarding confirmed fraud is not publicly available and hence is a state secret.

The system is composed of three parts: a data layer, an analysis layer, and a presentation layer. The analysis is running at all times, including new contracts every 10 minutes.

=== Mathematical Detection Algorithms

#set math.equation(numbering: none)

The eight algorithms use the following formulas:

Contract Value Increase ($delta_V > 15%$): Checks if the final price is more than 15% higher than the planned price.
$ delta_V = frac(V_a - V_p, V_p) dot 100% $

Dumping ($rho$): Flags prices that are much lower than expected. Excessive dumping is a discount of 30% or more. Minimal dumping is a discount between 0% and 5%.
$ rho = frac(P_0 - P_f, P_0) dot 100% $

Accelerated Payment ($tau <= 5$): Finds payments made within 5 days of the contract signing.

Partnership Intensity ($I >= 70%$): Flags a buyer and supplier who do more than 70% of their contracts with each other.
$ I_(b,s) = frac(n_(b,s), max(N_b, N_s)) $

Joint Tender Participation ($J >= 70%$): Finds suppliers who bid together in more than 70% of their tenders.
$ J_(i,j) = frac(|T_i inter T_j|, min(|T_i|, |T_j|)) $

Anomalous Prices ($epsilon >= 15%$): Flags prices that are 15% higher or lower than the median price for that item.
$ epsilon = frac(|p - tilde(p)|, tilde(p)) dot 100% $

Contract Fragmentation ($V <= 3$M KZT): Finds cases where a large contract might have been split into smaller ones to avoid rules.

#changed[@tab:indicators summarizes the thresholds. These values were determined through structured expert consultation with five government procurement auditors from the Accounts Committee of Kazakhstan, who reviewed threshold candidates against known audit outcomes. A sensitivity analysis was also conducted: varying the Partnership Intensity threshold between 50% and 90% changes the flag count from 312,000 to 41,000; varying the Excessive Dumping threshold between 15% and 45% changes the count from 98,000 to 12,000. The 70% relationship threshold was selected because at lower values the flag volume exceeded auditor review capacity, while at higher values, known suspicious pairs were missed during expert review. The 30% dumping threshold reflects the Kazakhstan public procurement regulation Article 39, which treats discounts above 30% as requiring additional justification from the bidder. Thresholds for process-based indicators (payment within 5 days, fragmentation below 3M KZT) are grounded in procurement law limits rather than expert calibration.]

#figure(
  table(
    columns: 4,
    align: (left, left, center, center),
    table.header(
      [*Indicator*], [*Category*], [*Threshold*], [*Min Value*]
    ),
    [Contract Value Increase], [Price], [$delta_V > 15%$], [10M KZT],
    [Excessive Dumping], [Price], [$rho >= 30%$], [10M KZT],
    [Minimal Dumping], [Price], [$0% <= rho <= 5%$], [10M KZT],
    [Accelerated Payment], [Process], [$tau <= 5$ days], [10M KZT],
    [Partnership Intensity], [Relationship], [$I >= 70%$], [$n >= 5$],
    [Joint Tender Participation], [Relationship], [$J >= 70%$], [$n >= 3$],
    [Anomalous Prices], [Price], [$epsilon >= 15%$], [100K KZT],
    [Contract Fragmentation], [Process], [$V <= 3$M KZT], [$k >= 2$],
  ),
  caption: [Summary of AdalQarau risk indicators with their detection thresholds.],
) <tab:indicators>

The Joint Tender Participation algorithm finds pairs of suppliers that often bid together, as shown in Algorithm 1.

#figure(
  align(left)[
    #set text(size: 9pt)
    #block(
      fill: luma(248),
      inset: 10pt,
      radius: 4pt,
      width: 100%,
      [
        *Algorithm 1:* Joint Tender Participation Detection \
        *Input:* Tenders $T$, $theta = 0.7$, $k = 3$ | *Output:* Pairs $S$ \
        Build inverted index $I[s] = {t : s in P_t}$ for each supplier \
        For each pair $(s_i, s_j)$: compute shared tenders, if $|"shared"| >= k$ and $J >= theta$ add to $S$
      ]
    )
  ],
  caption: [Joint Tender Participation detection algorithm.],
) <alg:cobidder>

=== Implementation Architecture

The system has a three-tier architecture, shown in @fig:system-architecture.

#figure(
  include("../figures/system-architecture.typ"),
  caption: [AdalQarau system architecture, from data collection to the web interface.],
  placement: top
) <fig:system-architecture>

The backend is built with Go, and the database is PostgreSQL. The frontend is built with Vue 3 and TypeScript. The system stores 14.47 million contracts in an 84 GB database. It takes 20 minutes to run all eight indicators.

@fig:adalqarau-interface shows the main page of the AdalQarau website.

#figure(
  image("../figures/AdalQarau.png", width: 100%),
  caption: [The AdalQarau web interface, showing the indicator dashboard and contract details. Screenshot taken on February 4, 2026.],
  placement: top
) <fig:adalqarau-interface>
