// ============================================
// II. INTERNATIONAL PROCUREMENT MONITORING SYSTEMS
// ============================================

= International Procurement Monitoring Systems

This section examines three e-procurement systems from different countries.

== United States: USASpending.gov and FPDS

USA operates FPDS (Federal Procurement Data System) since 2007, expanded by DATA Act 2014 @usaspending2024. USASpending.gov provides public access to \$755 billion in contracts (2024). The system links with SAM.gov for contractor verification @far4606. GAO and agency inspectors analyze this data.

== European Union: TED and ARACHNE

TED (Tenders Electronic Daily) operates since 1998, publishing 800,000 procurement notices annually worth €815 billion @ted2024. ARACHNE provides risk-scoring by linking procurement data with Orbis registry, computing over 100 indicators. OLAF uses ARACHNE for investigation selection @arachne2022.

== South Korea: KONEPS

KONEPS launched in 2002, handling all procurement stages with annual volume of ₩102.8 trillion (\$88 billion). UN awarded KONEPS Public Service Award in 2003 @pps2003award.

== Comparative Summary

#figure(
  table(
    columns: 5,
    align: (left, center, center, center, center),
    table.header(
      [*System*], [*Launch*], [*Volume*], [*API*], [*Analytics*]
    ),
    [USASpending (USA)], [2007], [\$755B], [Yes], [GAO/OIG],
    [TED/ARACHNE (EU)], [1998], [€815B (\$946B)], [Yes], [ARACHNE],
    [KONEPS (S. Korea)], [2002], [₩102.8T (\$88B)], [Yes], [KONEPS],
    [GosZakup (Kazakhstan)], [2015], [₸12.4T (\$24B)], [Yes], [AdalQarau#super[\*]],
  ),
  caption: [Comparison of international e-procurement systems. Volume represents approximate annual procurement value; USD conversions use OANDA exchange rates @oanda2025rates. #super[\*] denotes pilot-stage implementation.],
) <tab:international-comparison>

@tab:international-comparison shows common patterns: open APIs for external analysis, business registry integration, multiple indicators, and focus on high-value contracts. System effectiveness requires government support beyond technical capabilities.
