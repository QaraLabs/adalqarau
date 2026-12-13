// ============================================
// AdalQarau - SIST 2026 Conference Paper
// ============================================
// Intelligent Tender Procurement Analysis:
// Comparative Study of International Systems
// and Kazakhstan's AdalQarau Platform
// ============================================

#import "charged-ieee-local.typ": ieee
#import "sections/common.typ": changed

// Highlight function for AdalQarau data that needs to be updated
// This must be defined before #show: to be available in included files
#let aq(content) = text(fill: rgb("#dc2626"))[#content]

#show: ieee.with(
  title: [Intelligent Tender Procurement Analysis: Comparative Study of International Systems and Kazakhstan's AdalQarau Platform],
  paper-size: "a4",
  conference-header: changed[
    2026 IEEE 6th International Conference on Smart Information Systems and Technologies (SIST)\
    13-15 May, 2026, Astana, Kazakhstan
  ],

  abstract: [
    Public procurement accounts for 13% of GDP in OECD countries, with corruption raising costs by 10% to 20%. Existing fraud detection methods require labeled training data rarely available in developing countries, while complex machine learning models lack transparency needed for legal proceedings. This paper proposes AdalQarau, a rule-based analytical framework for procurement risk monitoring that operates without labeled fraud cases. The framework integrates comparative analysis of international e-procurement systems with eight mathematical detection algorithms based on price anomalies, relationship patterns, and process violations. Analysis of 14.47 million contracts from Kazakhstan's GosZakup platform spanning from 2016 to 2025 identified 448,103 risk flags across 20 regions. The findings demonstrate that transparent rule-based monitoring achieves national-scale coverage without training examples, providing legally defensible evidence for procurement oversight in resource-constrained environments.
  ],

  authors: (
    (
      name: "Roman Vassilchenko",
      department: [Master Degree Student, School of Software Engineering],
      organization: [Astana IT University (AITU)],
      location: [Astana, Kazakhstan \ roman.vassilchenko.work\@gmail.com \ #link("https://orcid.org/0009-0002-2823-7010")[0009-0002-2823-7010]],
    ),
    (
      name: "Vladislav Goncharov",
      department: [Bachelor Degree Student, School of Software Engineering],
      organization: [Astana IT University (AITU)],
      location: [Astana, Kazakhstan \ AlchemistGomunculus\@gmail.com \ #link("https://orcid.org/0009-0006-2511-4794")[0009-0006-2511-4794]],
    ),
    (
      name: "Alibek Orynbek",
      department: [Deputy Director, School of Software Engineering],
      organization: [Astana IT University (AITU)],
      location: [Astana, Kazakhstan \ Alibek.Orynbek\@astanait.edu.kz \ #link("https://orcid.org/0009-0007-2102-1977")[0009-0007-2102-1977]],
    ),
  ),

  index-terms: (
    "Public procurement",
    "Fraud detection",
    "E-procurement",
    "Risk indicators",
    "Rule-based systems",
    "Bid-rigging",
  ),

  figure-supplement: [Fig.],
)

// ============================================
// MAIN CONTENT - IMRAD STRUCTURE
// ============================================

#include "sections/introduction.typ"
#include "sections/literature-review.typ"
#include "sections/methods.typ"
#include "sections/results.typ"
#include "sections/conclusion.typ"
#include "sections/acknowledgment.typ"

// ============================================
// REFERENCES
// ============================================

#bibliography("references/references.bib")
