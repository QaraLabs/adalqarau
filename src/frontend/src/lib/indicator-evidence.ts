import type { Locale } from "@/lib/locale";
import { parseMessageJson } from "@/lib/message-json";
import type { ProductIndicator } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";

/**
 * Indicator evidence shared by the FAQ methodology section and the analyst
 * indicator pages. Slugs are product catalog keys and double as FAQ anchors
 * (`/faq#<slug>`); the order is the FAQ presentation order.
 */
export const indicatorSlugs = [
  "contract-sum-increase",
  "super-dumping",
  "minimal-dumping",
  "accelerated-payments",
  "anomalous-prices",
  "contract-fragmentation",
  "partnership-intensity",
  "joint-bidders",
  "seasonal-year-end-spike",
  "duplicate-plan-costs",
  "unit-quantity-anomalies",
  "direct-award-concentration",
  "repeated-need",
  "multi-supplier-fragmentation",
  "payment-without-act",
  "shared-supplier-contacts",
  "anomalous-prepayment",
] as const satisfies readonly ProductIndicator["key"][];

export type IndicatorSlug = (typeof indicatorSlugs)[number];
type IndicatorCopy = {
  title: string;
  /** What the rule compares, without its threshold. */
  rule: string;
  /** The threshold that turns a comparison into a signal, when the rule has
   * one separate from its description. */
  signal?: string;
  rationale: string;
  limitations: string;
};

const sources = {
  ocp: {
    title: "Red Flags in Public Procurement",
    publisher: "Open Contracting Partnership",
    year: 2024,
    locator: "Catalogue of 73 red flags and implementation guidance",
    url: "https://www.open-contracting.org/resources/red-flags-in-public-procurement-a-guide-to-using-data-to-detect-and-mitigate-risks/",
  },
  worldBankWarningSigns: {
    title: "Warning Signs of Fraud and Corruption in Procurement",
    publisher: "World Bank Integrity Vice Presidency",
    year: 2019,
    locator: "Warning-sign catalogue",
    url: "https://documents1.worldbank.org/curated/en/223241573576857116/pdf/Warning-Signs-of-Fraud-and-Corruption-in-Procurement.pdf",
  },
  worldBankHandbook: {
    title: "Fraud and Corruption Awareness Handbook",
    publisher: "World Bank",
    year: 2010,
    locator: "Procurement planning and contract implementation chapters",
    url: "https://documents1.worldbank.org/curated/en/100851468321288111/pdf/575040WP0Box351Corruption1Awareness.pdf",
  },
  oecdAnalytics: {
    title: "Analytics for Integrity",
    publisher: "OECD",
    year: 2019,
    locator: "DOI 10.1787/b354a27e-en",
    url: "https://doi.org/10.1787/b354a27e-en",
  },
  oecdBidRigging: {
    title: "Guidelines for Fighting Bid Rigging in Public Procurement",
    publisher: "OECD",
    year: 2025,
    locator: "Bid-Rigging Detection List",
    url: "https://www.oecd.org/en/publications/2025/09/oecd-guidelines-for-fighting-bid-rigging-in-public-procurement-2025-update_127880ea/full-report/component-5.html",
  },
  fazekas: {
    title: "The extra-legal governance of corruption",
    publisher: "Governance",
    year: 2022,
    locator: "DOI 10.1111/gove.12648, section 3.3",
    url: "https://doi.org/10.1111/gove.12648",
  },
  collusionNetworks: {
    title: "Collusion risk in corporate networks",
    publisher: "Scientific Reports",
    year: 2024,
    locator: "DOI 10.1038/s41598-024-53625-9",
    url: "https://doi.org/10.1038/s41598-024-53625-9",
  },
  yearEndSpending: {
    title: "Do Expiring Budgets Lead to Wasteful Year-End Spending?",
    publisher: "American Economic Review",
    year: 2017,
    locator: "DOI 10.1257/aer.20131296",
    url: "https://doi.org/10.1257/aer.20131296",
  },
  yearEndPrices: {
    title: "Paying over the odds at the end of the fiscal year",
    publisher: "Journal of Econometrics",
    year: 2024,
    locator: "DOI 10.1016/j.jeconom.2024.105903",
    url: "https://doi.org/10.1016/j.jeconom.2024.105903",
  },
} as const;

type SourceID = keyof typeof sources;

const definitions: Record<
  IndicatorSlug,
  { formula?: string; sourceIds: [SourceID, SourceID, ...SourceID[]] }
> = {
  "contract-sum-increase": {
    formula: "\\Delta V=\\frac{V_2-V_1}{V_1}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "super-dumping": {
    formula: "D=\\frac{P-C}{P}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "minimal-dumping": {
    formula: "D=\\frac{P-C}{P}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "accelerated-payments": {
    formula: "t=d_{pay}-d_{contract}",
    sourceIds: ["ocp", "oecdAnalytics"],
  },
  "anomalous-prices": {
    formula: "\\varepsilon=\\frac{|p-m|}{m}\\times100\\%",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "contract-fragmentation": {
    formula: "S=\\sum_{i=1}^{n} pay_i",
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "partnership-intensity": {
    formula: "I=\\frac{n_{pair}}{N_{participant}}",
    sourceIds: ["ocp", "fazekas"],
  },
  "joint-bidders": {
    formula: "J=\\frac{T_{shared}}{T_{participant}}\\times100\\%",
    sourceIds: ["oecdBidRigging", "collusionNetworks"],
  },
  "seasonal-year-end-spike": {
    formula: "Y=\\frac{P_{Dec}}{P_{year}}",
    sourceIds: ["yearEndSpending", "yearEndPrices"],
  },
  "duplicate-plan-costs": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "unit-quantity-anomalies": {
    formula: "z=\\frac{p-\\bar p}{s}",
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "direct-award-concentration": {
    sourceIds: ["ocp", "fazekas"],
  },
  "repeated-need": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "multi-supplier-fragmentation": {
    sourceIds: ["ocp", "worldBankHandbook"],
  },
  "payment-without-act": {
    sourceIds: ["ocp", "worldBankWarningSigns"],
  },
  "shared-supplier-contacts": {
    sourceIds: ["oecdBidRigging", "collusionNetworks"],
  },
  "anomalous-prepayment": {
    formula: "z_r=\\frac{x-\\tilde{x}}{1.4826\\,MAD}",
    sourceIds: ["ocp", "worldBankHandbook"],
  },
};

type FaqEvidenceCatalog = {
  copies: Record<IndicatorSlug, IndicatorCopy>;
  sourceNotes: Record<SourceID, string>;
  labels: Record<string, string>;
};

const catalogCache = new Map<Locale, FaqEvidenceCatalog>();

function supportedLocale(locale: string): Locale {
  return locale === "kk" || locale === "en" ? locale : "ru";
}

// The catalog is a large encoded message; decode it once per locale.
function getEvidenceCatalog(locale: string) {
  const key = supportedLocale(locale);
  let catalog = catalogCache.get(key);
  if (!catalog) {
    catalog = parseMessageJson<FaqEvidenceCatalog>(
      m.faq_evidence_json({}, { locale: key }),
    );
    catalogCache.set(key, catalog);
  }
  return catalog;
}

/** Returns the localized rule summary and signal threshold for an indicator. */
export function getIndicatorRule(slug: IndicatorSlug, locale: string) {
  const { rule, signal } = getEvidenceCatalog(locale).copies[slug];
  return { rule, signal };
}

function evidenceItem(catalog: FaqEvidenceCatalog, slug: IndicatorSlug) {
  return {
    slug,
    ...catalog.copies[slug],
    formula: definitions[slug].formula,
    sources: definitions[slug].sourceIds.map((id) => ({
      id,
      ...sources[id],
      note: catalog.sourceNotes[id],
      accessed: "2026-08-14",
    })),
  };
}

export type IndicatorEvidenceItem = ReturnType<typeof evidenceItem>;

/** Returns the methodology of one indicator, as the FAQ shows it. */
export function getIndicatorEvidence(slug: IndicatorSlug, locale: string) {
  const catalog = getEvidenceCatalog(locale);
  return { labels: catalog.labels, item: evidenceItem(catalog, slug) };
}

export function getFaqEvidence(locale: string) {
  const catalog = getEvidenceCatalog(locale);

  return {
    labels: catalog.labels,
    items: indicatorSlugs.map((slug) => evidenceItem(catalog, slug)),
  };
}

export function isIndicatorSlug(value: string): value is IndicatorSlug {
  return (indicatorSlugs as readonly string[]).includes(value);
}
