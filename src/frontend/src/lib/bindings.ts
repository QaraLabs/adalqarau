import { useIndicatorAccessFlags } from "@/lib/api/indicators/risk-indicators";
import type { RoadmapIndicator } from "@/lib/api/indicators/roadmap-signals";
import { Region, SortIndicator, UserRole } from "@/lib/api/proto";
import { isIndicatorAccessVerified } from "@/lib/api/query-keys";
import { useAuth } from "@/lib/auth-context";
import { m } from "@/paraglide/messages.js";

type MessageFn = () => string;
export type IndicatorAccessKey =
  | "SORT_INDICATOR_CONTRACT_SUM_INCREASE"
  | "SORT_INDICATOR_PARTNERSHIP_INTENSITY"
  | "SORT_INDICATOR_ACCELERATED_PAYMENTS"
  | "SORT_INDICATOR_SUPER_DUMPING"
  | "SORT_INDICATOR_MINIMAL_DUMPING"
  | "SORT_INDICATOR_JOINT_BIDDERS"
  | "SORT_INDICATOR_ANOMALOUS_PRICES"
  | "SORT_INDICATOR_CONTRACT_FRAGMENTATION"
  | "SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE"
  | "SORT_INDICATOR_DUPLICATE_PLAN_COSTS"
  | "SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES"
  | "SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION"
  | "SORT_INDICATOR_REPEATED_NEED"
  | "SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION"
  | "SORT_INDICATOR_PAYMENT_WITHOUT_ACT"
  | "SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS"
  | "SORT_INDICATOR_ANOMALOUS_PREPAYMENT";

export type IndicatorAccessFlagLike = {
  indicator?: number | string;
  accessible?: boolean;
};

const REGION_MESSAGES: Record<number, MessageFn> = {
  [Region.UNSPECIFIED]: m.region_unspecified,
  [Region.ASTANA]: m.region_astana,
  [Region.ALMATY]: m.region_almaty,
  [Region.SHYMKENT]: m.region_shymkent,
  [Region.ABAI]: m.region_abai,
  [Region.AKMOLA]: m.region_akmola,
  [Region.AKTOBE]: m.region_aktobe,
  [Region.ALMATY_REGION]: m.region_almaty_region,
  [Region.ATYRAU]: m.region_atyrau,
  [Region.EAST_KAZAKHSTAN]: m.region_east_kazakhstan,
  [Region.ZHAMBYL]: m.region_zhambyl,
  [Region.JETISU]: m.region_jetisu,
  [Region.WEST_KAZAKHSTAN]: m.region_west_kazakhstan,
  [Region.KARAGANDA]: m.region_karaganda,
  [Region.KOSTANAY]: m.region_kostanay,
  [Region.KYZYLORDA]: m.region_kyzylorda,
  [Region.MANGYSTAU]: m.region_mangystau,
  [Region.PAVLODAR]: m.region_pavlodar,
  [Region.NORTH_KAZAKHSTAN]: m.region_north_kazakhstan,
  [Region.TURKESTAN]: m.region_turkestan,
  [Region.ULYTAU]: m.region_ulytau,
};

const ROLE_MESSAGES: Record<number, MessageFn> = {
  [UserRole.USER]: m.role_user,
  [UserRole.ADMIN]: m.role_admin,
  [UserRole.VIEWER]: m.role_viewer,
};

const INDICATOR_MESSAGES: Record<string, MessageFn> = {
  contract_sum_increase: m.indicator_contract_sum_increase,
  contract_fragmentation: m.indicator_contract_fragmentation,
  super_dumping: m.indicator_super_dumping,
  minimal_dumping: m.indicator_minimal_dumping,
  accelerated_payments: m.indicator_accelerated_payments,
  anomalous_prices: m.indicator_anomalous_prices,
  partnership_intensity: m.indicator_partnership_intensity,
  joint_bidders: m.indicator_joint_bidders,
  seasonal_year_end_spike: m.indicator_seasonal_year_end_spike,
  duplicate_plan_costs: m.indicator_duplicate_plan_costs,
  unit_quantity_anomalies: m.indicator_unit_quantity_anomalies,
  direct_award_concentration:
    m.suspicious_contracts_factor_direct_award_concentration,
  repeated_need: m.suspicious_contracts_factor_repeated_need,
  multi_supplier_fragmentation:
    m.suspicious_contracts_factor_multi_supplier_fragmentation,
  payment_without_act: m.suspicious_contracts_factor_payment_without_act,
  shared_supplier_contacts:
    m.suspicious_contracts_factor_shared_supplier_contacts,
  anomalous_prepayment: m.suspicious_contracts_factor_anomalous_prepayment,
  company_search: m.indicator_company_search,
};

const SORT_INDICATOR_MESSAGES: Record<number, MessageFn> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: m.indicator_contract_sum_increase,
  [SortIndicator.CONTRACT_FRAGMENTATION]: m.indicator_contract_fragmentation,
  [SortIndicator.SUPER_DUMPING]: m.indicator_super_dumping,
  [SortIndicator.MINIMAL_DUMPING]: m.indicator_minimal_dumping,
  [SortIndicator.ACCELERATED_PAYMENTS]: m.indicator_accelerated_payments,
  [SortIndicator.ANOMALOUS_PRICES]: m.indicator_anomalous_prices,
  [SortIndicator.PARTNERSHIP_INTENSITY]: m.indicator_partnership_intensity,
  [SortIndicator.JOINT_BIDDERS]: m.indicator_joint_bidders,
  [SortIndicator.SEASONAL_YEAR_END_SPIKE]: m.indicator_seasonal_year_end_spike,
  [SortIndicator.DUPLICATE_PLAN_COSTS]: m.indicator_duplicate_plan_costs,
  [SortIndicator.UNIT_QUANTITY_ANOMALIES]: m.indicator_unit_quantity_anomalies,
  [SortIndicator.DIRECT_AWARD_CONCENTRATION]:
    m.suspicious_contracts_factor_direct_award_concentration,
  [SortIndicator.REPEATED_NEED]: m.suspicious_contracts_factor_repeated_need,
  [SortIndicator.MULTI_SUPPLIER_FRAGMENTATION]:
    m.suspicious_contracts_factor_multi_supplier_fragmentation,
  [SortIndicator.PAYMENT_WITHOUT_ACT]:
    m.suspicious_contracts_factor_payment_without_act,
  [SortIndicator.SHARED_SUPPLIER_CONTACTS]:
    m.suspicious_contracts_factor_shared_supplier_contacts,
  [SortIndicator.ANOMALOUS_PREPAYMENT]:
    m.suspicious_contracts_factor_anomalous_prepayment,
};

const NEW_INDICATOR_MESSAGES = {
  seasonalYearEndSpike: m.indicator_seasonal_year_end_spike,
  duplicatePlanCosts: m.indicator_duplicate_plan_costs,
  unitQuantityAnomalies: m.indicator_unit_quantity_anomalies,
} as const satisfies Record<string, MessageFn>;

const UNLOAD_INDICATOR_TOKEN_MESSAGES: Record<string, MessageFn> = {
  "1": m.indicator_contract_sum_increase,
  "2": m.indicator_partnership_intensity,
  "3": m.indicator_accelerated_payments,
  "4": m.indicator_all,
  "5": m.indicator_super_dumping,
  "6": m.indicator_minimal_dumping,
  "7": m.indicator_joint_bidders,
  "8": m.indicator_anomalous_prices,
  "9": m.indicator_contract_fragmentation,
  "10": m.common_suspicious_contracts,
  "11": NEW_INDICATOR_MESSAGES.seasonalYearEndSpike,
  "12": NEW_INDICATOR_MESSAGES.duplicatePlanCosts,
  "13": NEW_INDICATOR_MESSAGES.unitQuantityAnomalies,
};

type IndicatorNavConfigItem = {
  key: string;
  message: MessageFn;
  group: MessageFn;
  to: string;
  search?: { indicator: RoadmapIndicator };
  accessKey: IndicatorAccessKey;
  legacyVisibleWithoutMetadata: boolean;
  adminOnly?: boolean;
  new?: boolean;
};

const INDICATOR_NAV_CONFIG: readonly IndicatorNavConfigItem[] = [
  {
    key: "contract-sum-increase",
    message: m.indicator_contract_sum_increase,
    group: m.indicator_group_cost_prices,
    to: "/indicators/contract-sum-increase",
    accessKey: "SORT_INDICATOR_CONTRACT_SUM_INCREASE",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "super-dumping",
    message: m.indicator_super_dumping,
    group: m.indicator_group_cost_prices,
    to: "/indicators/super-dumping",
    accessKey: "SORT_INDICATOR_SUPER_DUMPING",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "minimal-dumping",
    message: m.indicator_minimal_dumping,
    group: m.indicator_group_cost_prices,
    to: "/indicators/minimal-dumping",
    accessKey: "SORT_INDICATOR_MINIMAL_DUMPING",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "anomalous-prices",
    message: m.indicator_anomalous_prices,
    group: m.indicator_group_cost_prices,
    to: "/indicators/anomalous-prices",
    accessKey: "SORT_INDICATOR_ANOMALOUS_PRICES",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "unit-quantity-anomalies",
    message: NEW_INDICATOR_MESSAGES.unitQuantityAnomalies,
    group: m.indicator_group_cost_prices,
    to: "/indicators/unit-quantity-anomalies",
    accessKey: "SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES",
    legacyVisibleWithoutMetadata: true,
    adminOnly: true,
    new: true,
  },
  {
    key: "contract-fragmentation",
    message: m.indicator_contract_fragmentation,
    group: m.indicator_group_planning_fragmentation,
    to: "/indicators/contract-fragmentation",
    accessKey: "SORT_INDICATOR_CONTRACT_FRAGMENTATION",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "duplicate-plan-costs",
    message: NEW_INDICATOR_MESSAGES.duplicatePlanCosts,
    group: m.indicator_group_planning_fragmentation,
    to: "/indicators/duplicate-plan-costs",
    accessKey: "SORT_INDICATOR_DUPLICATE_PLAN_COSTS",
    legacyVisibleWithoutMetadata: true,
    adminOnly: true,
    new: true,
  },
  {
    key: "repeated-need",
    message: m.suspicious_contracts_factor_repeated_need,
    group: m.indicator_group_planning_fragmentation,
    to: "/indicators/roadmap-signals",
    search: { indicator: "repeated_need" },
    accessKey: "SORT_INDICATOR_REPEATED_NEED",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
  {
    key: "multi-supplier-fragmentation",
    message: m.suspicious_contracts_factor_multi_supplier_fragmentation,
    group: m.indicator_group_planning_fragmentation,
    to: "/indicators/roadmap-signals",
    search: { indicator: "multi_supplier_fragmentation" },
    accessKey: "SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
  {
    key: "partnership-intensity",
    message: m.indicator_partnership_intensity,
    group: m.indicator_group_relationships_concentration,
    to: "/indicators/partnership-intensity",
    accessKey: "SORT_INDICATOR_PARTNERSHIP_INTENSITY",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "joint-bidders",
    message: m.indicator_joint_bidders,
    group: m.indicator_group_relationships_concentration,
    to: "/indicators/joint-bidders",
    accessKey: "SORT_INDICATOR_JOINT_BIDDERS",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "direct-award-concentration",
    message: m.suspicious_contracts_factor_direct_award_concentration,
    group: m.indicator_group_relationships_concentration,
    to: "/indicators/roadmap-signals",
    search: { indicator: "direct_award_concentration" },
    accessKey: "SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
  {
    key: "shared-supplier-contacts",
    message: m.suspicious_contracts_factor_shared_supplier_contacts,
    group: m.indicator_group_relationships_concentration,
    to: "/indicators/roadmap-signals",
    search: { indicator: "shared_supplier_contacts" },
    accessKey: "SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
  {
    key: "accelerated-payments",
    message: m.indicator_accelerated_payments,
    group: m.indicator_group_payments_execution,
    to: "/indicators/accelerated-payments",
    accessKey: "SORT_INDICATOR_ACCELERATED_PAYMENTS",
    legacyVisibleWithoutMetadata: true,
  },
  {
    key: "seasonal-year-end-spike",
    message: NEW_INDICATOR_MESSAGES.seasonalYearEndSpike,
    group: m.indicator_group_payments_execution,
    to: "/indicators/seasonal-year-end-spike",
    accessKey: "SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE",
    legacyVisibleWithoutMetadata: true,
    adminOnly: true,
    new: true,
  },
  {
    key: "payment-without-act",
    message: m.suspicious_contracts_factor_payment_without_act,
    group: m.indicator_group_payments_execution,
    to: "/indicators/roadmap-signals",
    search: { indicator: "payment_without_act" },
    accessKey: "SORT_INDICATOR_PAYMENT_WITHOUT_ACT",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
  {
    key: "anomalous-prepayment",
    message: m.suspicious_contracts_factor_anomalous_prepayment,
    group: m.indicator_group_payments_execution,
    to: "/indicators/roadmap-signals",
    search: { indicator: "anomalous_prepayment" },
    accessKey: "SORT_INDICATOR_ANOMALOUS_PREPAYMENT",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    new: true,
  },
];

const SORT_INDICATOR_ACCESS_VALUES = {
  SORT_INDICATOR_CONTRACT_SUM_INCREASE: 1,
  SORT_INDICATOR_PARTNERSHIP_INTENSITY: 2,
  SORT_INDICATOR_ACCELERATED_PAYMENTS: 3,
  SORT_INDICATOR_SUPER_DUMPING: 4,
  SORT_INDICATOR_MINIMAL_DUMPING: 5,
  SORT_INDICATOR_JOINT_BIDDERS: 6,
  SORT_INDICATOR_ANOMALOUS_PRICES: 7,
  SORT_INDICATOR_CONTRACT_FRAGMENTATION: 8,
  SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE: 9,
  SORT_INDICATOR_DUPLICATE_PLAN_COSTS: 10,
  SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES: 11,
  SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION: 15,
  SORT_INDICATOR_REPEATED_NEED: 16,
  SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION: 17,
  SORT_INDICATOR_PAYMENT_WITHOUT_ACT: 18,
  SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS: 19,
  SORT_INDICATOR_ANOMALOUS_PREPAYMENT: 20,
} as const satisfies Record<IndicatorAccessKey, number>;

const ROADMAP_VISUALIZATION_ACCESS = new Set<IndicatorAccessKey>([
  "SORT_INDICATOR_DIRECT_AWARD_CONCENTRATION",
  "SORT_INDICATOR_REPEATED_NEED",
  "SORT_INDICATOR_MULTI_SUPPLIER_FRAGMENTATION",
  "SORT_INDICATOR_PAYMENT_WITHOUT_ACT",
  "SORT_INDICATOR_SHARED_SUPPLIER_CONTACTS",
  "SORT_INDICATOR_ANOMALOUS_PREPAYMENT",
]);

function flagMatchesIndicator(
  flag: IndicatorAccessFlagLike,
  accessKey: IndicatorAccessKey,
) {
  return (
    flag.indicator === accessKey ||
    flag.indicator === SORT_INDICATOR_ACCESS_VALUES[accessKey]
  );
}

export function hasAccessibleIndicatorFlag(
  flags: readonly IndicatorAccessFlagLike[] | undefined,
  accessKey: IndicatorAccessKey,
) {
  return (
    flags?.some(
      (flag) =>
        flagMatchesIndicator(flag, accessKey) && flag.accessible === true,
    ) === true
  );
}

export function getVisualizationIndicatorAccessPolicy(indicator: string) {
  const accessKey = `SORT_INDICATOR_${indicator}` as IndicatorAccessKey;
  const item = INDICATOR_NAV_CONFIG.find(
    (candidate) => candidate.accessKey === accessKey,
  );
  if (!item) {
    return ROADMAP_VISUALIZATION_ACCESS.has(accessKey)
      ? { accessKey, adminOnly: true }
      : undefined;
  }

  return {
    accessKey: item.accessKey,
    adminOnly: "adminOnly" in item && item.adminOnly === true,
  };
}

function isIndicatorAccessible(
  item: (typeof INDICATOR_NAV_CONFIG)[number],
  flags?: readonly IndicatorAccessFlagLike[],
) {
  const flag = flags?.find((candidate) =>
    flagMatchesIndicator(candidate, item.accessKey),
  );

  if (!flag) {
    return item.legacyVisibleWithoutMetadata;
  }

  return flag.accessible === true;
}

function translateRecord<T extends string | number>(
  source: Record<T, MessageFn>,
): Record<T, string> {
  return Object.fromEntries(
    Object.entries(source).map(([key, message]) => [
      key,
      (message as MessageFn)(),
    ]),
  ) as Record<T, string>;
}

export function getRegionLabels() {
  return translateRecord(REGION_MESSAGES);
}

export function getRoleLabels() {
  return translateRecord(ROLE_MESSAGES);
}

export function getIndicatorLabels() {
  return translateRecord(INDICATOR_MESSAGES);
}

export function getSortIndicatorLabels() {
  return translateRecord(SORT_INDICATOR_MESSAGES);
}

export function getUnloadIndicatorTokenLabels() {
  return translateRecord(UNLOAD_INDICATOR_TOKEN_MESSAGES);
}

export function getIndicatorNav(
  flags?: readonly IndicatorAccessFlagLike[],
  isAdmin = false,
) {
  return INDICATOR_NAV_CONFIG.filter(
    (item) =>
      (!("adminOnly" in item) || !item.adminOnly || isAdmin) &&
      isIndicatorAccessible(item, flags),
  ).map((item) => ({
    key: item.key,
    accessKey: item.accessKey,
    label: item.message(),
    group: item.group(),
    new: "new" in item && item.new === true,
    search: "search" in item ? item.search : undefined,
    to: item.to,
  }));
}

export function getActiveIndicatorNavItem(
  navigation: ReturnType<typeof getIndicatorNav>,
  pathname: string,
  indicator?: string,
) {
  return getIndicatorNavItem(navigation, pathname, indicator);
}

function getIndicatorNavItem(
  navigation: ReturnType<typeof getIndicatorNav>,
  pathname: string,
  indicator?: string,
) {
  const candidates = navigation.filter((item) => item.to === pathname);
  if (indicator) {
    return (
      candidates.find((item) => item.search?.indicator === indicator) ??
      candidates[0]
    );
  }
  return candidates[0];
}

function getIndicatorNavConfigItem(pathname: string, indicator?: string) {
  const candidates = INDICATOR_NAV_CONFIG.filter(
    (item) => item.to === pathname,
  );
  if (indicator && candidates.some((item) => item.search)) {
    return candidates.find((item) => item.search?.indicator === indicator);
  }
  return candidates[0];
}

export function getIndicatorRouteAccess(
  pathname: string,
  flags?: readonly IndicatorAccessFlagLike[],
  indicator?: string,
) {
  const config = getIndicatorNavConfigItem(pathname, indicator);
  if (!config) {
    const isIndicatorRoute = INDICATOR_NAV_CONFIG.some(
      (item) => item.to === pathname,
    );
    return {
      isIndicatorRoute,
      accessible: !isIndicatorRoute,
      adminOnly: isIndicatorRoute,
    };
  }

  return {
    isIndicatorRoute: true,
    accessible: isIndicatorAccessible(config, flags),
    adminOnly: "adminOnly" in config && config.adminOnly === true,
    label: config.message(),
    new: "new" in config && config.new === true,
  };
}

export function useRegionLabels() {
  return getRegionLabels();
}

export function useRoleLabels() {
  return getRoleLabels();
}

export function useIndicatorLabels() {
  return getIndicatorLabels();
}

export function useSortIndicatorLabels() {
  return getSortIndicatorLabels();
}

export function useUnloadIndicatorTokenLabels() {
  return getUnloadIndicatorTokenLabels();
}

export function useIndicatorNav() {
  const { isAdmin } = useAuth();
  const accessQuery = useIndicatorAccessFlags();
  const verifiedFlags = isIndicatorAccessVerified(accessQuery)
    ? accessQuery.data?.flags
    : undefined;
  return getIndicatorNav(verifiedFlags, isAdmin);
}

export const REGION_LABELS = getRegionLabels();
export const ROLE_LABELS = getRoleLabels();
export const INDICATOR_LABELS = getIndicatorLabels();
export const SORT_INDICATOR_LABELS = getSortIndicatorLabels();
export const UNLOAD_INDICATOR_TOKEN_LABELS = getUnloadIndicatorTokenLabels();
export const INDICATOR_NAV = getIndicatorNav();

export const ALL_REGIONS = [
  Region.UNSPECIFIED,
  Region.ASTANA,
  Region.ALMATY,
  Region.SHYMKENT,
  Region.ABAI,
  Region.AKMOLA,
  Region.AKTOBE,
  Region.ALMATY_REGION,
  Region.ATYRAU,
  Region.EAST_KAZAKHSTAN,
  Region.ZHAMBYL,
  Region.JETISU,
  Region.WEST_KAZAKHSTAN,
  Region.KARAGANDA,
  Region.KOSTANAY,
  Region.KYZYLORDA,
  Region.MANGYSTAU,
  Region.PAVLODAR,
  Region.NORTH_KAZAKHSTAN,
  Region.TURKESTAN,
  Region.ULYTAU,
] as number[];
export const CONCRETE_REGIONS = ALL_REGIONS.filter(
  (region) => region !== Region.UNSPECIFIED,
);

export function getEffectiveUserRegions(
  regions: readonly number[] | null | undefined,
) {
  if (
    !regions ||
    regions.length === 0 ||
    regions.includes(Region.UNSPECIFIED)
  ) {
    return CONCRETE_REGIONS;
  }

  return CONCRETE_REGIONS.filter((region) => regions.includes(region));
}

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
