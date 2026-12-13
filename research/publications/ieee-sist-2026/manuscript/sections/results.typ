// ============================================
// IV. RESULTS
// ============================================

#import "common.typ": aq, changed

= Results

This section shows AdalQarau findings by year and region.

== Dataset Overview

The dataset includes 14,472,420 contracts (2016-2025) from 20 regions. It covers 197,342 buyers and 800,877 suppliers. High-value contracts (over 10 million tenge) were 738,633 (5.4%).

@fig:visualization-dashboard shows market growth. High-value contracts grew 6.6 times from 2016 to 2024.

#figure(
  image("../figures/Visualization.png", width: 100%),
  caption: [Market statistics. Left: new contracts, suppliers, buyers. Right: cumulative growth to 14.47 million contracts.],
  placement: bottom
) <fig:visualization-dashboard>

== Indicator Distribution

A total of 448,103 risk flags were found. Contract Fragmentation was the most common (36.5%). Minimal Dumping (22.3%) and Joint Tender Participation (15.6%) followed.

== How Indicators Connect

Analysis showed Contract Value Increase often linked with dumping indicators. This suggests companies raising prices after winning also use aggressive bidding. Partnership Intensity and Joint Tender Participation had low overlap, showing they capture different risks.

== Temporal Trends

@fig:indicators-year shows flag trends. Joint Tender Participation was high (2016-2019). Contract Fragmentation peaked (2019-2022). Joint Tender Participation grew (2022-2024) until new laws in 2025.

#figure(
  include("../figures/indicators-by-year.typ"),
  caption: [Risk indicator trends (2016-2025, logarithmic scale)],
  placement: bottom
) <fig:indicators-year>

== Regional Distribution

Flags varied by region. @fig:indicators-region and @tab:regional show Astana had the most flags (63,381) and highest risk rate (4.77%). Joint Tender Participation was highest across all regions.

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

@fig:astana-trends shows Astana trends. Anomalous Prices peaked in 2016 due to data quality. Joint Tender Participation grew significantly (2016-2022).

#figure(
  include("../figures/regional-trends-astana.typ"),
  caption: [Indicator trends in Astana region (2016-2025, logarithmic scale)],
  placement: bottom
) <fig:astana-trends>

== Use Case: Company Risk Profile

The platform supports risk-oriented analytical assessment of company behavior in public procurement. As shown in @fig:company-search, the analyzed company has 1,452 detected risk flags, the majority of which are classified as Minimal Dumping (48.6%).

This pattern indicates repeated bidding behavior close to analytical or regulatory thresholds. Such findings do not constitute evidence of corruption or unlawful activity; instead, they represent a statistical anomaly that may warrant further examination by competent oversight authorities.

#figure(
  image("../figures/Search.png", width: 100%),
  caption: [Company search interface with risk profile and distribution of detected risk indicators.],
  placement: top
) <fig:company-search>

== Discussion

#changed[A rule-based anomaly screening system can operate at national scale without labeled fraud examples. AdalQarau's eight indicators provide analysts with a structured, auditable shortlist of statistically unusual contracts, which is easier to explain and act upon than a black-box score. Real-time updates every 10 minutes mean analysts work with current data.

The main limitation is the absence of ground truth: since the system surfaces anomalies rather than making fraud determinations, the ultimate judgement of relevance lies with the analyst. Indicator overlap and threshold sensitivity are addressed in the Discussion.

The 3.1% flag rate keeps the review workload tractable. A six-month pilot confirmed that the system's outputs can support real audit workflows.]

Future work includes NLP, graph algorithms, and transfer learning. However, success also needs government agency support and legal frameworks.