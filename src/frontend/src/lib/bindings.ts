import { useIndicatorAccessFlags } from "@/lib/api/indicators/risk-indicators";
import {
  IndicatorStatus,
  Region,
  SortIndicator,
  UserRole,
} from "@/lib/api/proto";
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
  | "SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES";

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

const INDICATOR_STATUS_MESSAGES: Record<number, MessageFn> = {
  [IndicatorStatus.IN_REVIEW]: m.status_in_review,
  [IndicatorStatus.IN_PROGRESS]: m.status_in_progress,
  [IndicatorStatus.DONE]: m.status_done,
  [IndicatorStatus.CANCELLED]: m.status_cancelled,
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

const INDICATOR_NAV_CONFIG = [
  {
    message: m.indicator_contract_sum_increase,
    to: "/indicators/contract-sum-increase",
    accessKey: "SORT_INDICATOR_CONTRACT_SUM_INCREASE",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_contract_fragmentation,
    to: "/indicators/contract-fragmentation",
    accessKey: "SORT_INDICATOR_CONTRACT_FRAGMENTATION",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_super_dumping,
    to: "/indicators/super-dumping",
    accessKey: "SORT_INDICATOR_SUPER_DUMPING",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_minimal_dumping,
    to: "/indicators/minimal-dumping",
    accessKey: "SORT_INDICATOR_MINIMAL_DUMPING",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_accelerated_payments,
    to: "/indicators/accelerated-payments",
    accessKey: "SORT_INDICATOR_ACCELERATED_PAYMENTS",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_anomalous_prices,
    to: "/indicators/anomalous-prices",
    accessKey: "SORT_INDICATOR_ANOMALOUS_PRICES",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_partnership_intensity,
    to: "/indicators/partnership-intensity",
    accessKey: "SORT_INDICATOR_PARTNERSHIP_INTENSITY",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: m.indicator_joint_bidders,
    to: "/indicators/joint-bidders",
    accessKey: "SORT_INDICATOR_JOINT_BIDDERS",
    legacyVisibleWithoutMetadata: true,
  },
  {
    message: NEW_INDICATOR_MESSAGES.seasonalYearEndSpike,
    to: "/indicators/seasonal-year-end-spike",
    accessKey: "SORT_INDICATOR_SEASONAL_YEAR_END_SPIKE",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    testing: true,
  },
  {
    message: NEW_INDICATOR_MESSAGES.duplicatePlanCosts,
    to: "/indicators/duplicate-plan-costs",
    accessKey: "SORT_INDICATOR_DUPLICATE_PLAN_COSTS",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    testing: true,
  },
  {
    message: NEW_INDICATOR_MESSAGES.unitQuantityAnomalies,
    to: "/indicators/unit-quantity-anomalies",
    accessKey: "SORT_INDICATOR_UNIT_QUANTITY_ANOMALIES",
    legacyVisibleWithoutMetadata: false,
    adminOnly: true,
    testing: true,
  },
] as const satisfies ReadonlyArray<{
  message: MessageFn;
  to: string;
  accessKey: IndicatorAccessKey;
  legacyVisibleWithoutMetadata: boolean;
  adminOnly?: boolean;
  testing?: boolean;
}>;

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
} as const satisfies Record<IndicatorAccessKey, number>;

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
  if (!item) return undefined;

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

export function getIndicatorStatusLabels() {
  return translateRecord(INDICATOR_STATUS_MESSAGES);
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

export function isTestingSortIndicator(indicator: number) {
  return (
    indicator === SortIndicator.SEASONAL_YEAR_END_SPIKE ||
    indicator === SortIndicator.DUPLICATE_PLAN_COSTS ||
    indicator === SortIndicator.UNIT_QUANTITY_ANOMALIES
  );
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
    accessKey: item.accessKey,
    label: item.message(),
    testing: "testing" in item && item.testing === true,
    to: item.to,
  }));
}

export function getIndicatorRouteAccess(
  pathname: string,
  flags?: readonly IndicatorAccessFlagLike[],
) {
  const item = INDICATOR_NAV_CONFIG.find(
    (candidate) => candidate.to === pathname,
  );

  if (!item) {
    return {
      isIndicatorRoute: false,
      accessible: true,
      adminOnly: false,
      testing: false,
    };
  }

  return {
    isIndicatorRoute: true,
    accessible: isIndicatorAccessible(item, flags),
    adminOnly: "adminOnly" in item && item.adminOnly === true,
    label: item.message(),
    testing: "testing" in item && item.testing === true,
  };
}

export function useRegionLabels() {
  return getRegionLabels();
}

export function useRoleLabels() {
  return getRoleLabels();
}

export function useIndicatorStatusLabels() {
  return getIndicatorStatusLabels();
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
export const INDICATOR_STATUS_LABELS = getIndicatorStatusLabels();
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
  if (!regions || regions.includes(Region.UNSPECIFIED)) {
    return CONCRETE_REGIONS;
  }

  return CONCRETE_REGIONS.filter((region) => regions.includes(region));
}

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
