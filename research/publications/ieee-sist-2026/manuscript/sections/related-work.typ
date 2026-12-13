// ============================================
// II. RELATED WORK
// ============================================

= Related Work

Researchers apply three main methods for detecting procurement fraud: statistical screening, machine learning, and network analysis.

== Statistical Screening Methods

Abrantes-Metz et al. @abrantes2006variance developed variance screens showing that colluding companies exhibit less price variation than normal competitors. Imhof and Wallimann @imhof2021detecting validated these methods across different countries and auction types.

== Machine Learning Approaches

Huber and Imhof @huber2019machine combined statistical screens with machine learning achieving over 80% accuracy on Swiss data. Their later work @huber2022transnational showed that models trained on cartel data from one country can detect cartels elsewhere. Garcia et al. @garcia2021collusion applied ensemble methods to Spanish data. Wallimann and Sticher @wallimann2023suspicious analyzed railway procurement with gradient boosting.

== Network and Graph-Based Methods

Zhu et al. @zhu2022collusion used network analysis for Chinese construction projects. Potin et al. @potin2023pattern created pattern mining tools for procurement graphs. Dahbi et al. @dahbi2023knowledge applied knowledge graphs to government data.

== Red Flag Indicators

The Open Contracting Partnership @ocp2016redflags listed 73 corruption risk indicators grouped by procurement phase. Fazekas et al. @fazekas2013anatomy @fazekas2015uncovering developed corruption risk scores from contract data linking single-bidder rates and contract modifications to corruption. Decarolis and Giorgiantonio @decarolis2022corruption validated these flags against Italian investigation cases.

== Positioning of This Work

Unlike methods requiring labeled fraud data @huber2019machine @garcia2021collusion, AdalQarau uses rules. This fits Kazakhstan where confirmed fraud cases are rarely documented. The platform produces transparent results for regulators @oecd2016preventing - essential for legal proceedings.
