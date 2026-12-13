// ============================================
// V. EMPIRICAL ANALYSIS
// ============================================

#import "common.typ": aq

= Empirical Analysis

This section presents AdalQarau findings organized by year and region.

== Dataset Overview

Dataset contains 13,658,434 contracts (2016-2025) involving 183,899 buyers and 770,471 suppliers across 20 regions. Analysis targets contracts exceeding 10 million tenge (\$20,000) - higher risk category yielding 738,633 contracts (5.4%). @fig:cumulative-growth shows growth from 753,649 (2016) to 13.66 million (2025).

#figure(
  include("../figures/cumulative-growth.typ"),
  caption: [Growth of cumulative contracts from 2016 to 2025],
  placement: bottom
) <fig:cumulative-growth>

== Market Dynamics

High-value contracts grew 6.6-fold from 19,861 (2016) to 131,751 (2024) due to inflation and market expansion.

== Indicator Distribution

Total flags: 902,958. Joint Tender Participation: 519,427 (57.5%). Contract Fragmentation: 162,592 (18.0%). Minimal Dumping: 98,233 (10.9%). Partnership Intensity: 36,446 (4.0%). Others: less than 4% each.

Joint Tender Participation and Partnership Intensity combined account for 61.5%, indicating procurement risk stems predominantly from network relationships rather than individual anomalous contracts.

== Temporal Trends

@fig:indicators-year shows evolution across three phases: 2016-2019 (data quality issues, Joint Tender growth 2,808→30,625), 2019-2022 (Contract Fragmentation peak 52,601 in 2021, stable co-bidding patterns), 2022-2025 (Joint Tender peak 117,208 in 2024, decline to 60,126 in 2025 due to regulatory changes).

#figure(
  include("../figures/indicators-by-year.typ"),
  caption: [Risk indicator trends 2016--2025 (logarithmic scale)],
  placement: bottom
) <fig:indicators-year>

== Regional Distribution

@fig:indicators-region and @tab:regional show flag distribution. Astana leads with 63,381 flags (4.77% rate). Joint Tender Participation dominates all regions (43-55%), indicating systemic rather than localized phenomenon.

#figure(
  table(
    columns: 5,
    align: (left, right, right, right, right),
    table.header(
      [*Region*], [*Contracts*], [*Flags*], [*Rate*], [*Joint Bid*]
    ),
    [Astana], [1,328K], [63,381], [4.77%], [54.5%],
    [Almaty], [895K], [37,259], [4.16%], [48.9%],
    [East Kazakhstan], [1,259K], [26,841], [2.13%], [46.0%],
    [Akmola], [867K], [24,246], [2.80%], [46.3%],
    [Aktobe], [756K], [21,637], [2.86%], [45.6%],
    [Karaganda], [823K], [19,876], [2.41%], [46.5%],
    [Turkestan], [654K], [18,765], [2.87%], [43.3%],
    [Kostanay], [712K], [17,654], [2.48%], [43.4%],
    [Pavlodar], [689K], [16,543], [2.40%], [43.7%],
    [North Kazakhstan], [567K], [15,432], [2.72%], [44.0%],
  ),
  caption: [Top 10 regions by indicator count. Rate = flags per contracts. Joint Bid = share of Joint Tender Participation in total flags.],
) <tab:regional>

#figure(
  include("../figures/indicators-by-region.typ"),
  caption: [Total indicator counts across 20 regions],
  placement: bottom
) <fig:indicators-region>

@fig:astana-trends shows Astana patterns: 2016 Anomalous Prices spike (data quality issues), Joint Tender growth from 234 (2016) to 8,765 (2022) reflecting network formation.

#figure(
  include("../figures/regional-trends-astana.typ"),
  caption: [Indicator trends in Astana region 2016--2025 (logarithmic scale)],
  placement: bottom
) <fig:astana-trends>
