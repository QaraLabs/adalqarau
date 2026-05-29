import {
  IndicatorStatus,
  Region,
  SortIndicator,
  UserRole,
} from "@/shared/api/proto";
import { t, useLocale } from "./i18n";

const REGION_KEYS: Record<number, Parameters<typeof t>[0]> = {
  [Region.UNSPECIFIED]: "region.unspecified",
  [Region.ASTANA]: "region.astana",
  [Region.ALMATY]: "region.almaty",
  [Region.SHYMKENT]: "region.shymkent",
  [Region.ABAI]: "region.abai",
  [Region.AKMOLA]: "region.akmola",
  [Region.AKTOBE]: "region.aktobe",
  [Region.ALMATY_REGION]: "region.almatyRegion",
  [Region.ATYRAU]: "region.atyrau",
  [Region.EAST_KAZAKHSTAN]: "region.eastKazakhstan",
  [Region.ZHAMBYL]: "region.zhambyl",
  [Region.JETISU]: "region.jetisu",
  [Region.WEST_KAZAKHSTAN]: "region.westKazakhstan",
  [Region.KARAGANDA]: "region.karaganda",
  [Region.KOSTANAY]: "region.kostanay",
  [Region.KYZYLORDA]: "region.kyzylorda",
  [Region.MANGYSTAU]: "region.mangystau",
  [Region.PAVLODAR]: "region.pavlodar",
  [Region.NORTH_KAZAKHSTAN]: "region.northKazakhstan",
  [Region.TURKESTAN]: "region.turkestan",
  [Region.ULYTAU]: "region.ulytau",
};

const ROLE_KEYS: Record<number, Parameters<typeof t>[0]> = {
  [UserRole.USER]: "role.user",
  [UserRole.ADMIN]: "role.admin",
  [UserRole.VIEWER]: "role.viewer",
};

const INDICATOR_STATUS_KEYS: Record<number, Parameters<typeof t>[0]> = {
  [IndicatorStatus.IN_REVIEW]: "status.inReview",
  [IndicatorStatus.IN_PROGRESS]: "status.inProgress",
  [IndicatorStatus.DONE]: "status.done",
  [IndicatorStatus.CANCELLED]: "status.cancelled",
};

const INDICATOR_KEYS: Record<string, Parameters<typeof t>[0]> = {
  contract_sum_increase: "indicator.contractSumIncrease",
  contract_fragmentation: "indicator.contractFragmentation",
  super_dumping: "indicator.superDumping",
  minimal_dumping: "indicator.minimalDumping",
  accelerated_payments: "indicator.acceleratedPayments",
  anomalous_prices: "indicator.anomalousPrices",
  partnership_intensity: "indicator.partnershipIntensity",
  joint_bidders: "indicator.jointBidders",
  company_search: "indicator.companySearch",
};

const SORT_INDICATOR_KEYS: Record<number, Parameters<typeof t>[0]> = {
  [SortIndicator.CONTRACT_SUM_INCREASE]: "indicator.contractSumIncrease",
  [SortIndicator.CONTRACT_FRAGMENTATION]: "indicator.contractFragmentation",
  [SortIndicator.SUPER_DUMPING]: "indicator.superDumping",
  [SortIndicator.MINIMAL_DUMPING]: "indicator.minimalDumping",
  [SortIndicator.ACCELERATED_PAYMENTS]: "indicator.acceleratedPayments",
  [SortIndicator.ANOMALOUS_PRICES]: "indicator.anomalousPrices",
  [SortIndicator.PARTNERSHIP_INTENSITY]: "indicator.partnershipIntensity",
  [SortIndicator.JOINT_BIDDERS]: "indicator.jointBidders",
};

const UNLOAD_INDICATOR_TOKEN_KEYS: Record<string, Parameters<typeof t>[0]> = {
  "1": "indicator.contractSumIncrease",
  "2": "indicator.partnershipIntensity",
  "3": "indicator.acceleratedPayments",
  "4": "indicator.all",
  "5": "indicator.superDumping",
  "6": "indicator.minimalDumping",
  "7": "indicator.jointBidders",
  "8": "indicator.anomalousPrices",
  "9": "indicator.contractFragmentation",
  "10": "common.suspiciousContracts",
};

const INDICATOR_NAV_CONFIG = [
  {
    key: "indicator.contractSumIncrease",
    to: "/indicators/contract-sum-increase",
  },
  {
    key: "indicator.contractFragmentation",
    to: "/indicators/contract-fragmentation",
  },
  {
    key: "indicator.superDumping",
    to: "/indicators/super-dumping",
  },
  {
    key: "indicator.minimalDumping",
    to: "/indicators/minimal-dumping",
  },
  {
    key: "indicator.acceleratedPayments",
    to: "/indicators/accelerated-payments",
  },
  {
    key: "indicator.anomalousPrices",
    to: "/indicators/anomalous-prices",
  },
  {
    key: "indicator.partnershipIntensity",
    to: "/indicators/partnership-intensity",
  },
  {
    key: "indicator.jointBidders",
    to: "/indicators/joint-bidders",
  },
] as const satisfies ReadonlyArray<{
  key: Parameters<typeof t>[0];
  to: string;
}>;

function translateRecord<T extends string | number>(
  source: Record<T, Parameters<typeof t>[0]>,
): Record<T, string> {
  return Object.fromEntries(
    Object.entries(source).map(([key, value]) => [
      key,
      t(value as Parameters<typeof t>[0]),
    ]),
  ) as Record<T, string>;
}

export function getRegionLabels() {
  return translateRecord(REGION_KEYS);
}

export function getRoleLabels() {
  return translateRecord(ROLE_KEYS);
}

export function getIndicatorStatusLabels() {
  return translateRecord(INDICATOR_STATUS_KEYS);
}

export function getIndicatorLabels() {
  return translateRecord(INDICATOR_KEYS);
}

export function getSortIndicatorLabels() {
  return translateRecord(SORT_INDICATOR_KEYS);
}

export function getUnloadIndicatorTokenLabels() {
  return translateRecord(UNLOAD_INDICATOR_TOKEN_KEYS);
}

export function getIndicatorNav() {
  return INDICATOR_NAV_CONFIG.map((item) => ({
    label: t(item.key),
    to: item.to,
  }));
}

export function useRegionLabels() {
  useLocale();
  return getRegionLabels();
}

export function useRoleLabels() {
  useLocale();
  return getRoleLabels();
}

export function useIndicatorStatusLabels() {
  useLocale();
  return getIndicatorStatusLabels();
}

export function useIndicatorLabels() {
  useLocale();
  return getIndicatorLabels();
}

export function useSortIndicatorLabels() {
  useLocale();
  return getSortIndicatorLabels();
}

export function useUnloadIndicatorTokenLabels() {
  useLocale();
  return getUnloadIndicatorTokenLabels();
}

export function useIndicatorNav() {
  useLocale();
  return getIndicatorNav();
}

export const REGION_LABELS = getRegionLabels();
export const ROLE_LABELS = getRoleLabels();
export const INDICATOR_STATUS_LABELS = getIndicatorStatusLabels();
export const INDICATOR_LABELS = getIndicatorLabels();
export const SORT_INDICATOR_LABELS = getSortIndicatorLabels();
export const UNLOAD_INDICATOR_TOKEN_LABELS = getUnloadIndicatorTokenLabels();
export const INDICATOR_NAV = getIndicatorNav();

export const ALL_REGIONS = Object.values(Region).filter(
  (v) => typeof v === "number",
) as number[];

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
] as number[];
