import type { SortIndicator } from "@/lib/api/proto";
import { Region, UserRole } from "@/lib/api/proto";
import { useAuth } from "@/lib/auth-context";
import type { IndicatorAccessKey } from "@/lib/product-catalog";
import {
  PRODUCT_INDICATORS,
  PRODUCT_INDICATOR_BY_ANALYTICS_KEY,
} from "@/lib/product-catalog";
import { m } from "@/paraglide/messages.js";

type MessageFn = () => string;
export type { IndicatorAccessKey } from "@/lib/product-catalog";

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
  [UserRole.PARTICIPANT]: m.role_participant,
};

const INDICATOR_NAV_CONFIG = PRODUCT_INDICATORS;

function flagMatchesIndicator(
  flag: IndicatorAccessFlagLike,
  accessKey: IndicatorAccessKey,
) {
  const indicator = PRODUCT_INDICATORS.find(
    (candidate) => candidate.accessKey === accessKey,
  );
  return (
    flag.indicator === accessKey || flag.indicator === indicator?.sortIndicator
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
  const item =
    PRODUCT_INDICATOR_BY_ANALYTICS_KEY[
      indicator as keyof typeof PRODUCT_INDICATOR_BY_ANALYTICS_KEY
    ];
  if (!item) return undefined;

  return {
    accessKey: item.accessKey,
    adminOnly: false,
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
    return true;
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
  const labels: Record<string, string> = {
    company_search: m.indicator_company_search(),
  };
  for (const indicator of PRODUCT_INDICATORS) {
    labels[indicator.labelKey] = indicator.message();
  }
  return labels;
}

export function getSortIndicatorLabels() {
  return Object.fromEntries(
    PRODUCT_INDICATORS.map((indicator) => [
      indicator.sortIndicator,
      indicator.message(),
    ]),
  ) as Partial<Record<SortIndicator, string>>;
}

export function getUnloadIndicatorTokenLabels() {
  return {
    ...Object.fromEntries(
      PRODUCT_INDICATORS.map((indicator) => [
        String(indicator.unloadIndicator),
        indicator.message(),
      ]),
    ),
    4: m.indicator_all(),
    10: m.common_suspicious_contracts(),
  } as Record<string, string>;
}

export function getIndicatorNav(
  flags?: readonly IndicatorAccessFlagLike[],
  _isAdmin = false,
) {
  return INDICATOR_NAV_CONFIG.filter((item) =>
    isIndicatorAccessible(item, flags),
  ).map((item) => ({
    key: item.key,
    code: item.code,
    accessKey: item.accessKey,
    label: item.message(),
    group: item.group(),
    search: "search" in item ? item.search : undefined,
    to: item.route,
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
    (item) => item.route === pathname,
  );
  if (indicator && candidates.some((item) => "search" in item)) {
    return candidates.find(
      (item) => "search" in item && item.search?.indicator === indicator,
    );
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
      (item) => item.route === pathname,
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
    adminOnly: false,
    label: config.message(),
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
  return getIndicatorNav(undefined, isAdmin);
}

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

/**
 * The regions of a user as a choice: access to every region is one explicit
 * value, however it is stored. An empty choice means that nothing is chosen.
 */
export function getRegionAccessChoice(regions: readonly number[]) {
  return regions.length === 0 || regions.includes(Region.UNSPECIFIED)
    ? [Region.UNSPECIFIED]
    : [...regions];
}

export const ALL_ROLES = [
  UserRole.USER,
  UserRole.ADMIN,
  UserRole.VIEWER,
  UserRole.PARTICIPANT,
] as number[];
