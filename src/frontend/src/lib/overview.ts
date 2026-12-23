import type { IndicatorCounts } from "@proto/company_indicators/v1/company_indicators_pb";
import { almatyCalendar } from "@/lib/formatters";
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
  const { year, month } = almatyCalendar(now);
  return month >= 4 ? year : year - 1;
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

/** Yearly summaries keyed by financial year; a year not loaded is undefined. */
export type YearSummaries = ReadonlyMap<
  number,
  readonly SummaryRow[] | undefined
>;

export type IndicatorYearPoint = {
  year: number;
  /** Findings in the year, or undefined when the API has no row. */
  count: number | undefined;
};

export type IndicatorYearCount = {
  indicator: ProductIndicator;
  /** Findings in the selected year, or undefined when the API has no row. */
  count: number | undefined;
  /** Findings in the year before, or undefined when unknown. */
  previous: number | undefined;
  /** Findings in every summarized year, oldest first. */
  series: IndicatorYearPoint[];
};

function countsByIndicator(rows: readonly SummaryRow[] | undefined) {
  const counts = new Map<string, number>();
  for (const row of rows ?? []) counts.set(row.indicator, Number(row.total));
  return counts;
}

/**
 * Joins yearly summaries onto the product catalog, in catalog order and
 * grouped by family. An indicator absent from a summary keeps `undefined`
 * instead of zero: the summary omits indicators it does not aggregate, and a
 * missing row must not read as "no findings".
 */
export function groupIndicatorYearCounts(
  summaries: YearSummaries,
  year: number,
) {
  const years = [...summaries.keys()].sort((a, b) => a - b);
  const counts = new Map(
    years.map((key) => [key, countsByIndicator(summaries.get(key))]),
  );
  const groups = new Map<IndicatorFamily, IndicatorYearCount[]>();
  for (const indicator of PRODUCT_INDICATORS) {
    const rows = groups.get(indicator.family) ?? [];
    const countIn = (key: number) =>
      counts.get(key)?.get(indicator.analyticsKey);
    rows.push({
      indicator,
      count: countIn(year),
      previous: countIn(year - 1),
      series: years.map((key) => ({ year: key, count: countIn(key) })),
    });
    groups.set(indicator.family, rows);
  }
  return [...groups.entries()].map(([family, rows]) => ({ family, rows }));
}

/** The latest year up to `upTo` in which any indicator has findings. */
export function latestYearWithSignals(summaries: YearSummaries, upTo: number) {
  let latest: number | undefined;
  for (const [year, rows] of summaries) {
    if (year > upTo || (latest !== undefined && year < latest)) continue;
    if (rows?.some((row) => row.total > 0n)) latest = year;
  }
  return latest;
}

/** Every year from the earliest to the latest given, oldest first. */
export function yearRange(years: readonly number[]) {
  if (years.length === 0) return [];
  const first = Math.min(...years);
  const last = Math.max(...years);
  return Array.from({ length: last - first + 1 }, (_, index) => first + index);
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
