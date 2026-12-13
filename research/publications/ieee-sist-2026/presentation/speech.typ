#set document(title: "SIST 2026 Presentation Speech")
#set page(
  paper: "a4",
  margin: (x: 2.2cm, y: 2cm),
)
#set text(font: "New Computer Modern", size: 11pt, lang: "en")
#set par(justify: true, leading: 0.65em)

#align(center)[
  #text(size: 18pt, weight: "bold")[Presentation Speech]
  #linebreak()
  #text(size: 13pt)[Intelligent Tender Procurement Analysis: Comparative Study of International Systems and Kazakhstan's AdalQarau Platform]
  #linebreak()
  #text(size: 10pt)[Paper ID: 176 | SIST 2026]
]

#v(1em)

= Slide 1 — Title

Good afternoon, respected committee members and conference participants.

My name is Roman Vassilchenko, and together with Vladislav Goncharov and Alibek Orynbek, I am presenting our paper titled "Intelligent Tender Procurement Analysis: Comparative Study of International Systems and Kazakhstan's AdalQarau Platform."

Our work focuses on public procurement risk analysis in Kazakhstan. More specifically, we study how transparent mathematical indicators can help detect suspicious patterns in national procurement data without relying on labeled corruption cases.

= Slide 2 — Problem and Research Goal

Public procurement is one of the largest areas of public spending. According to the literature, OECD countries spend around 13 percent of GDP through public procurement, and corruption can increase procurement costs by 10 to 20 percent.

Electronic procurement systems record every contract, buyer, supplier, price, and payment event. This creates a strong basis for data analysis. However, in Kazakhstan, public labels for fraud or corruption cases are not available at the scale needed for supervised machine learning.

Because of this, our goal was to develop AdalQarau, a transparent rule-based system for national-scale procurement screening. Instead of predicting guilt, the system identifies mathematical risk indicators that can support auditors in prioritizing contracts for review.

= Slide 3 — Related Work and Research Gap

In the literature, we found four main directions for procurement risk detection.

The first direction is red-flag systems. They are easy for auditors to understand, but they are often qualitative and manually maintained.

The second direction is statistical screening, including methods such as Benford's law, variance checks, and price anomaly tests. These methods are useful because they do not require labeled fraud examples.

The third direction is machine learning. It can be effective in some contexts, but it usually requires historical labels and may be difficult to explain in legal or audit workflows.

The fourth direction is network analysis, which studies patterns such as repeated co-bidding and strong buyer-supplier relationships.

The research gap we address is national-scale risk monitoring for Kazakhstan using open procurement data, mathematical thresholds, and explanations that are understandable for auditors.

= Slide 4 — Methodological Framework

Our methodological framework follows a rule-based architecture designed for auditability.

The data layer uses information from the GosZakup API. The preprocessing stage cleans, validates, and prepares the procurement records. Then the indicator layer applies eight algorithms to detect risk patterns.

The processed data is stored in an 84 gigabyte database containing 14.47 million contract records. The computation layer runs all indicators, and the presentation layer provides risk evidence for analysts.

The main design decision is interpretability. We deliberately use clear rules rather than black-box scoring, because audit teams need evidence that can be explained, repeated, and defended.

= Slide 5 — Eight Risk Indicators

The system contains eight yes-or-no risk indicators. They cover three broad groups: price behavior, relationship behavior, and process behavior.

For price risks, we check contract value increase, excessive dumping, minimal dumping, and anomalous prices. For example, a contract value increase is flagged when the final contract value is more than 15 percent higher than the planned value.

For relationship risks, we check partnership intensity and joint tender participation. These indicators help detect situations where the same buyer and supplier work together unusually often, or where suppliers repeatedly participate in the same tenders.

For process risks, we check accelerated payment and contract fragmentation. Accelerated payment is flagged when payment happens within five days, while fragmentation detects possible splitting of contracts below the legal threshold of 3 million tenge.

These thresholds were selected using procurement law constraints and expert review by government auditors. The purpose is to keep the number of flagged cases realistic for manual review.

= Slide 6 — Dataset and Processing Scale

The dataset covers Kazakhstan's GosZakup procurement data from 2016 to 2025.

In total, we analyzed 14.47 million contracts. These contracts involved 197,342 buyers and 800,877 suppliers. We also identified 738,633 high-value contracts above 10 million tenge, which represent 5.4 percent of the full dataset.

All eight indicators can be calculated in about 20 minutes over the 84 gigabyte database. This shows that the approach is not only interpretable, but also practical for national-scale monitoring.

= Slide 7 — Key Results

Across the full dataset, AdalQarau produced 448,103 risk flags. This corresponds to a flag rate of 3.1 percent.

This rate is important because it is selective enough to support manual review. The system does not overwhelm analysts with every contract. Instead, it narrows the search space to contracts with measurable risk patterns.

The largest category was contract fragmentation, which represented 36.5 percent of all flags. Minimal dumping accounted for 22.3 percent, joint tender participation for 15.6 percent, and the remaining indicators together accounted for 25.6 percent.

We also observed that high-value contracts grew by 6.6 times between 2016 and 2024. This makes systematic monitoring especially important, because procurement volume and complexity are increasing over time.

= Slide 8 — Regional Risk Pattern

The regional analysis shows that Astana had the highest total number of risk flags and the highest flag rate among the shown regions.

Astana had 63,381 flags, with a rate of 4.77 percent. Almaty followed with 37,259 flags and a 4.16 percent rate. Other regions, such as East Kazakhstan, Akmola, and Aktobe, had lower rates.

One important finding is that joint tender participation was a major regional component. This means that relationship-oriented screening is necessary. Price checks alone are not enough to capture repeated supplier behavior and possible coordination patterns.

= Slide 9 — Use Case and Interpretation

The paper also includes a company-level example to show how AdalQarau supports interpretation.

For the selected company, the system detected 1,452 risk flags. The dominant pattern was minimal dumping, which accounted for 48.6 percent of the company's flags.

However, it is important to emphasize the interpretation limit. A risk flag is not proof of corruption or unlawful behavior. It is statistical evidence that helps auditors decide where to look first.

Therefore, AdalQarau should be understood as a decision-support tool. It reduces the analyst's search space, but final judgments must remain with human experts.

= Slide 10 — Questions and Answers

To conclude, this research presents AdalQarau as a transparent procurement risk monitoring framework for Kazakhstan.

The system uses eight mathematically defined indicators, works without labeled fraud data, and has been tested on 14.47 million national procurement contracts from 2016 to 2025.

The main contribution is not automatic accusation, but explainable prioritization. AdalQarau helps auditors focus on contracts with measurable risk patterns while preserving human review and legal defensibility.

Thank you for your attention. I will be happy to answer your questions.
