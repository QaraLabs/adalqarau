import type {
  IndicatorAnalyticsKey,
  IndicatorRoute,
  RoadmapIndicator,
} from "@/lib/product-catalog";
import { PRODUCT_INDICATOR_BY_ANALYTICS_KEY } from "@/lib/product-catalog";

/** Filters a dashboard view applies to an indicator aggregate. */
export type DrilldownFilters = {
  year?: number;
  region?: number;
};

export type DrilldownFilter = keyof DrilldownFilters;

/**
 * Filters whose list-page semantics differ from the dashboard aggregate.
 * Every other indicator list filters `year` and `region` by the same fields
 * the aggregate groups by.
 *
 * - DIRECT_AWARD_CONCENTRATION: the regional aggregate counts one finding in
 *   every region of its contracts.
 * - SHARED_SUPPLIER_CONTACTS: the aggregate counts a signal in every year and
 *   region of its supplier's contracts, while the list uses the contracts of
 *   every supplier in the group.
 */
const INEXACT_LIST_FILTERS: Partial<
  Record<IndicatorAnalyticsKey, readonly DrilldownFilter[]>
> = {
  DIRECT_AWARD_CONCENTRATION: ["region"],
  SHARED_SUPPLIER_CONTACTS: ["year", "region"],
};

type ListSearch = { year: number | "all"; region?: number };

export type IndicatorDrilldown = (
  | {
      to: "/indicators/roadmap-signals";
      search: ListSearch & { indicator: RoadmapIndicator };
    }
  | {
      to: Exclude<IndicatorRoute, "/indicators/roadmap-signals">;
      search: ListSearch;
    }
) & {
  /** Filters the list applies with the same meaning as the dashboard. */
  applied: DrilldownFilters;
  /** Requested filters the list cannot apply exactly, so it shows more. */
  dropped: readonly DrilldownFilter[];
};

/**
 * Builds the list link for an indicator under the dashboard's filters. A
 * filter is passed on only when the list applies it with the same meaning;
 * otherwise it is dropped and reported, so the link can state the broader
 * scope instead of implying the list matches the chart.
 */
export function getIndicatorDrilldown(
  indicator: IndicatorAnalyticsKey,
  requested: DrilldownFilters,
): IndicatorDrilldown {
  const inexact = INEXACT_LIST_FILTERS[indicator] ?? [];
  const dropped = (["year", "region"] as const).filter(
    (filter) => requested[filter] != null && inexact.includes(filter),
  );
  const applied: DrilldownFilters = {
    year: dropped.includes("year") ? undefined : requested.year,
    region: dropped.includes("region") ? undefined : requested.region,
  };
  // Lists default to their latest year when `year` is absent, so an
  // unfiltered year must be requested explicitly.
  const search: ListSearch = {
    year: applied.year ?? "all",
    ...(applied.region != null ? { region: applied.region } : {}),
  };
  const catalog = PRODUCT_INDICATOR_BY_ANALYTICS_KEY[indicator];

  if ("search" in catalog) {
    return {
      to: "/indicators/roadmap-signals",
      search: { ...search, indicator: catalog.search.indicator },
      applied,
      dropped,
    };
  }
  return { to: catalog.route, search, applied, dropped };
}
