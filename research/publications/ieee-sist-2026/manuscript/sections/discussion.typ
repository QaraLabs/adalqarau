// ============================================
// IV. DISCUSSION
// ============================================

#import "common.typ": aq, changed

= Discussion

== Interpretation of Findings

The research analyzed three major e-procurement systems, which are from the USA, EU, and South Korea. The systems have similarities, which include open APIs for researchers, business registry integration, and several risk indicators. They also focus on high-value contracts.

#changed[AdalQarau was developed for the Kazakh market using a rule-based approach rather than machine learning. This choice reflects both the absence of labeled fraud data in Kazakhstan and the intended role of the system: AdalQarau is an analytical decision-support tool, not an automated fraud classifier. It surfaces statistically anomalous contracts for government analysts, who then apply domain expertise and legal judgement to decide whether further investigation is warranted. Rules produce transparent, auditable outputs that analysts can explain and act on.]

The system analyzed 14.47 million contracts from 2016 to 2025 and found 448,103 risk flags. Contract Fragmentation dominates with 36.5% of all flags. Minimal Dumping has 22.3%, and Joint Tender Participation has 15.6%. Price-based indicators make up 42%, whereas relationship-based indicators make up 20.8%.

== Comparison with International Systems

ARACHNE has over 100 indicators @arachne2022 whereas AdalQarau has only eight indicators. Having fewer indicators is easier to defend in court and quicker to compute. AdalQarau fetches data every 10 minutes to monitor in real-time, covering all 20 regions. ARACHNE fetches the data in batches, which is a longer process, but it is a much bigger dataset for the EU.

== Limitations

#changed[The platform has several limitations that must be acknowledged.

First, because AdalQarau is an anomaly screening tool rather than a fraud classifier, the conventional concepts of precision and recall do not directly apply. A flagged contract is not a system-level accusation of wrongdoing. It is a signal that a contract deviates statistically from expected patterns and merits analyst attention. The relevance of any given flag is determined by the analyst, not by the system. Accordingly, the 3.1% flag rate (448,103 of 14.47 million contracts) should be interpreted as the share of the contract population exhibiting at least one measurable statistical anomaly, not as an estimate of corruption prevalence.

Second, indicators can overlap: a single contract may trigger multiple flags simultaneously, inflating the total flag count relative to the number of distinct contracts affected. The current implementation counts each indicator trigger independently, which should be borne in mind when comparing indicator volumes across categories.

Third, the 70% and 30% thresholds require periodic recalibration as market conditions, procurement regulations, and data volumes change. The sensitivity analysis in the Methods section provides a starting point for this calibration process.

Standard accuracy metrics cannot be measured because there is no public ground truth. But the pilot gives a partial check. Analysts from two offices used the system for six months. They chose to escalate five cases to formal review. This shows the flags were useful enough to act on in a real work setting.]

== Practical Applications

#changed[The eight indicators can be applied in other countries with similar data structures. The 3.1% flag rate keeps the review workload manageable: analysts can filter by indicator type, region, contract value, or temporal patterns to triage cases according to their own priorities.

During a six-month pilot from August 2025 to January 2026, government analysts from two regional Accounts Committee offices used AdalQarau as an analytical starting point to select contracts for formal audit review. The platform was used to generate ranked shortlists of anomalous contracts; analysts then examined the underlying contract documents, supplier registrations, and bidding histories to make independent judgements. This analyst-driven process led to five cases that were sent to formal review. The data-sharing agreement with the Accounts Committee does not allow case details to be published. But in each case, the analyst started from a system flag before any other audit process. This is partial evidence that the flags contained real signal. The system's role was to make the search smaller, not to decide outcomes.]

== Future Directions

Future improvements include validation against real investigation outcomes, NLP for tender analysis @zhang2016semantic, graph algorithms for network detection @dahbi2023knowledge, and transfer learning from other countries.

But technical improvements are not enough by themselves. Success requires institutional support: integration into agency workflows, auditor training, and legal frameworks allowing these indicators as evidence.
