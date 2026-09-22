import type { IndicatorSummary } from "@proto/company_indicators/v1/company_indicators_pb";
import type { ArrowDownUp } from "lucide-react";
import type { IndicatorSummaryStat } from "@/lib/api/company-indicators";
import { CompanyRole } from "@/lib/api/company-indicators";
import { SortIndicator } from "@/lib/api/proto";
import type { useIndicatorLabels } from "@/lib/bindings";
import type { Locale } from "@/lib/locale";
import { parseMessageJson } from "@/lib/message-json";
import { PRODUCT_INDICATORS } from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";

export const INDICATOR_CONFIG = PRODUCT_INDICATORS.map((indicator) => ({
  key: indicator.companyCountKey,
  sortIndicator: indicator.sortIndicator,
  labelKey: indicator.labelKey,
  icon: indicator.icon,
}));

export type IndicatorKey = (typeof INDICATOR_CONFIG)[number]["key"];
export type CompanySearchIndicatorConfig = (typeof INDICATOR_CONFIG)[number];

export function getCompanySearchIndicatorConfig(isAdmin: boolean) {
  return INDICATOR_CONFIG.filter(
    (config) => !("adminOnly" in config) || !config.adminOnly || isAdmin,
  );
}

function getCompanySearchCopy(locale: Locale) {
  return parseMessageJson<Record<string, string>>(
    m.company_search_copy_json({}, { locale }),
  );
}

export const COMPANY_SEARCH_COPY = {
  ru: getCompanySearchCopy("ru"),
  en: getCompanySearchCopy("en"),
  kk: getCompanySearchCopy("kk"),
};

export const ROLE_LABEL: Record<Locale, Record<number, string>> = {
  ru: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.ru.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.ru.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
  en: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.en.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.en.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
  kk: {
    [CompanyRole.CUSTOMER]: COMPANY_SEARCH_COPY.kk.roleCustomer,
    [CompanyRole.SUPPLIER]: COMPANY_SEARCH_COPY.kk.roleSupplier,
    [CompanyRole.UNSPECIFIED]: "-",
  },
};

export const CARD_KEY_TO_SORT_INDICATOR: Record<string, SortIndicator> =
  Object.fromEntries(
    PRODUCT_INDICATORS.map((indicator) => [
      indicator.labelKey,
      indicator.sortIndicator,
    ]),
  );

export type SummaryCard = {
  key: string;
  label: string;
  count: number;
  breakdown: IndicatorSummaryStat["breakdown"];
  icon: typeof ArrowDownUp;
};

type CompanySummaryCardConfig = {
  key: string;
  indicator: SortIndicator;
  labelKey: keyof ReturnType<typeof useIndicatorLabels>;
  fallbackKey?: keyof IndicatorSummary;
  icon: SummaryCard["icon"];
};

const SUMMARY_FALLBACK_KEYS: Partial<
  Record<SortIndicator, keyof IndicatorSummary>
> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: "contractDiffCount",
  [SortIndicator.ACCELERATED_PAYMENTS]: "problematicContractsCount",
  [SortIndicator.PARTNERSHIP_INTENSITY]: "customerSupplierPairCount",
  [SortIndicator.SUPER_DUMPING]: "dumpingContractsCount",
  [SortIndicator.MINIMAL_DUMPING]: "minimalDumpingContractsCount",
  [SortIndicator.JOINT_BIDDERS]: "frequentCobiddersCount",
  [SortIndicator.ANOMALOUS_PRICES]: "anomalousPricesCount",
  [SortIndicator.CONTRACT_FRAGMENTATION]: "contractFragmentationCount",
};

export const COMPANY_SUMMARY_CARD_CONFIG: readonly CompanySummaryCardConfig[] =
  PRODUCT_INDICATORS.map((indicator) => ({
    key: indicator.labelKey,
    indicator: indicator.sortIndicator,
    labelKey: indicator.labelKey,
    fallbackKey: SUMMARY_FALLBACK_KEYS[indicator.sortIndicator],
    icon: indicator.icon,
  }));

export const DEFAULT_COMPANY_YEAR = new Date().getFullYear();
