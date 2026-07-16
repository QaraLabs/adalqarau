import { Region } from "@/lib/api/proto";
import type { IndicatorAccessFlagLike } from "@/lib/bindings";
import {
  CONCRETE_REGIONS,
  getVisualizationIndicatorAccessPolicy,
  hasAccessibleIndicatorFlag,
} from "@/lib/bindings";

export type VisualizationAccess = {
  isAdmin: boolean;
  flags?: readonly IndicatorAccessFlagLike[];
  regions?: readonly number[];
};

export type VisualizationScope =
  | { type: "national" }
  | { type: "region"; regionId: number };

type AvailabilityIndicator = {
  years: ReadonlyArray<{ year: number; count: bigint | number | string }>;
};

export function sanitizeVisualizationIndicators<
  T extends { indicator: string },
>(
  indicators: readonly T[],
  access: VisualizationAccess,
  scope: VisualizationScope,
): T[] {
  return indicators.filter((indicator) => {
    const policy = getVisualizationIndicatorAccessPolicy(indicator.indicator);
    if (!policy) return false;
    if (!policy.adminOnly) return true;
    if (
      !access.isAdmin ||
      !hasAccessibleIndicatorFlag(access.flags, policy.accessKey)
    ) {
      return false;
    }
    if (scope.type === "national") {
      return hasAllRegionsAccess(access.regions);
    }
    return canAccessRegion(access.regions, scope.regionId);
  });
}

function hasAllRegionsAccess(regions: readonly number[] | undefined) {
  if (regions == null) return false;
  if (regions.length === 0 || regions.includes(Region.UNSPECIFIED)) return true;
  if (regions.length !== CONCRETE_REGIONS.length) return false;

  const assigned = new Set(regions);
  return (
    assigned.size === CONCRETE_REGIONS.length &&
    CONCRETE_REGIONS.every((region) => assigned.has(region))
  );
}

export function getScopedVisualizationRegion(
  regions: readonly number[] | undefined,
) {
  if (hasAllRegionsAccess(regions)) return undefined;
  return regions?.find((region) => region !== Region.UNSPECIFIED);
}

export function getVisualizationAvailabilityYears(
  national: readonly AvailabilityIndicator[] | undefined,
  regional: readonly AvailabilityIndicator[] | undefined,
  includeRegional: boolean,
) {
  const sources = includeRegional ? [national, regional] : [national];
  return [
    ...new Set(
      sources.flatMap(
        (indicators) =>
          indicators?.flatMap((indicator) =>
            indicator.years
              .filter((item) => Number(item.count) > 0)
              .map((item) => item.year),
          ) ?? [],
      ),
    ),
  ].sort((left, right) => right - left);
}

function canAccessRegion(
  regions: readonly number[] | undefined,
  regionId: number,
) {
  return hasAllRegionsAccess(regions) || regions?.includes(regionId) === true;
}
