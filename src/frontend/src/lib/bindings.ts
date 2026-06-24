import {
  IndicatorStatus,
  Region,
  SortIndicator,
  UserRole,
} from "@/lib/api/proto";
import { m } from "@/paraglide/messages.js";

type MessageFn = () => string;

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
};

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
};

const INDICATOR_NAV_CONFIG = [
  {
    message: m.indicator_contract_sum_increase,
    to: "/indicators/contract-sum-increase",
  },
  {
    message: m.indicator_contract_fragmentation,
    to: "/indicators/contract-fragmentation",
  },
  {
    message: m.indicator_super_dumping,
    to: "/indicators/super-dumping",
  },
  {
    message: m.indicator_minimal_dumping,
    to: "/indicators/minimal-dumping",
  },
  {
    message: m.indicator_accelerated_payments,
    to: "/indicators/accelerated-payments",
  },
  {
    message: m.indicator_anomalous_prices,
    to: "/indicators/anomalous-prices",
  },
  {
    message: m.indicator_partnership_intensity,
    to: "/indicators/partnership-intensity",
  },
  {
    message: m.indicator_joint_bidders,
    to: "/indicators/joint-bidders",
  },
] as const satisfies ReadonlyArray<{
  message: MessageFn;
  to: string;
}>;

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

export function getIndicatorNav() {
  return INDICATOR_NAV_CONFIG.map((item) => ({
    label: item.message(),
    to: item.to,
  }));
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
  return getIndicatorNav();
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
