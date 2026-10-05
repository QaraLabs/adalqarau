import type { IndicatorCounts } from "@proto/company_indicators/v1/company_indicators_pb";
import type {
  IndicatorAnalyticsKey,
  IndicatorFamily,
  ProductIndicator,
} from "@/lib/product-catalog";
import { PRODUCT_INDICATORS } from "@/lib/product-catalog";

/**
 * Default year for yearly indicator summaries. Early in the year the current
 * year has too few findings to be useful, so the previous year is shown until
 * April, the same cut-off the statistics page uses.
 */
export function defaultSummaryYear(now: Date) {
  return now.getMonth() >= 3 ? now.getFullYear() : now.getFullYear() - 1;
}

type TimestampLike = { seconds: bigint } | undefined;

/** The most recent of several optional timestamps. */
export function latestTimestamp<T extends TimestampLike>(
  times: readonly T[] | undefined,
) {
  let latest: T | undefined;
  for (const time of times ?? []) {
    if (time && (!latest || time.seconds > latest.seconds)) latest = time;
  }
  return latest;
}

type SummaryRow = { indicator: string; total: bigint };

export type IndicatorYearCount = {
  indicator: ProductIndicator;
  /** Findings in the selected year, or undefined when the API has no row. */
  count: number | undefined;
  /** Findings in the year before, or undefined when unknown. */
  previous: number | undefined;
};

function countsByIndicator(rows: readonly SummaryRow[] | undefined) {
  const counts = new Map<string, number>();
  for (const row of rows ?? []) counts.set(row.indicator, Number(row.total));
  return counts;
}

/**
 * Joins two yearly summaries onto the product catalog, in catalog order and
 * grouped by family. An indicator absent from a summary keeps `undefined`
 * instead of zero: the summary omits indicators it does not aggregate, and a
 * missing row must not read as "no findings".
 */
export function groupIndicatorYearCounts(
  current: readonly SummaryRow[] | undefined,
  previous: readonly SummaryRow[] | undefined,
) {
  const currentCounts = countsByIndicator(current);
  const previousCounts = countsByIndicator(previous);
  const groups = new Map<IndicatorFamily, IndicatorYearCount[]>();
  for (const indicator of PRODUCT_INDICATORS) {
    const rows = groups.get(indicator.family) ?? [];
    rows.push({
      indicator,
      count: currentCounts.get(indicator.analyticsKey),
      previous: previousCounts.get(indicator.analyticsKey),
    });
    groups.set(indicator.family, rows);
  }
  return [...groups.entries()].map(([family, rows]) => ({ family, rows }));
}

/** Indicators with the most findings for one company, largest first. */
export function topCompanyIndicators(
  counts: IndicatorCounts | undefined,
  limit: number,
): {
  key: IndicatorAnalyticsKey;
  indicator: ProductIndicator;
  count: number;
}[] {
  if (!counts) return [];
  return PRODUCT_INDICATORS.map((indicator) => ({
    key: indicator.analyticsKey,
    indicator,
    count: counts[indicator.companyCountKey],
  }))
    .filter((item) => item.count > 0)
    .sort((a, b) => b.count - a.count)
    .slice(0, limit);
}
