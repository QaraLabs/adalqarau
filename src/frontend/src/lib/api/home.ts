import { HomeService } from "@proto/home/v1/home_pb";
import { useQueries, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { useMemo } from "react";
import { z } from "zod";
import {
  groupIndicatorYearCounts,
  latestTimestamp,
  latestYearWithSignals,
  yearRange,
} from "@/lib/overview";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { yearSchema } from "./validation";

export const getIndicatorsSummaryFn = createServerFn({ method: "POST" })
  .validator(z.object({ year: yearSchema }))
  .handler(async ({ data }) =>
    createGoClient(HomeService).getIndicatorsSummary(data),
  );

const summaryKey = privateKey("home", "indicators-summary");

/** Most recent years summarized for the per-indicator trend. */
const TREND_YEARS = 12;

/**
 * Finding counts per dashboard indicator for every available financial year,
 * for the overview and the indicator catalog. The server scopes the counts to
 * the viewer's regions, so they match the indicator lists the viewer can
 * open.
 *
 * Without a requested year the hook settles on the latest year up to
 * `defaultYear` that has findings, so the first screen is not a column of
 * zeros when the current year has not been aggregated yet.
 */
export function useIndicatorYearCounts(
  requestedYear: number | undefined,
  defaultYear: number,
) {
  const getIndicatorsSummary = useServerFn(getIndicatorsSummaryFn);
  const queryClient = useQueryClient();
  const summaryOptions = (year: number) => ({
    queryKey: [...summaryKey, year] as const,
    queryFn: () => getIndicatorsSummary({ data: { year } }),
    // Closed historical financial years change at most once per nightly build.
    staleTime: year < defaultYear ? 15 * 60 * 1000 : 2 * 60 * 1000,
  });

  // Any summary lists the available years, so the first request also tells
  // which other years to load.
  const anchorYear = requestedYear ?? defaultYear;
  const anchor = useQuery(summaryOptions(anchorYear));
  const availableYears = anchor.data?.availableYears;
  const years = useMemo(
    () =>
      yearRange([...(availableYears ?? []), anchorYear]).slice(-TREND_YEARS),
    [availableYears, anchorYear],
  );
  const loaded = useQueries({
    queries: years.map(summaryOptions),
    combine: (results) => ({
      isLoading: results.some((result) => result.isLoading),
      failed: results.map((result) => result.isError),
      data: results.map((result) => result.data),
    }),
  });

  return useMemo(() => {
    const summaries = new Map(
      years.map((key, index) => [key, loaded.data[index]?.indicators]),
    );
    const anchorHasSignals =
      anchor.data != null &&
      latestYearWithSignals(
        new Map([[anchorYear, anchor.data.indicators]]),
        anchorYear,
      ) != null;
    const year =
      requestedYear ??
      (anchorHasSignals
        ? defaultYear
        : loaded.isLoading
          ? defaultYear
          : (latestYearWithSignals(summaries, defaultYear) ?? defaultYear));
    // Unblock rendering once the selected/anchor year has data instead of
    // waiting on all 12 historical sparkline years.
    const isLoading =
      anchor.isLoading ||
      (requestedYear == null && !anchorHasSignals && loaded.isLoading);
    return {
      year,
      /** Selectable years, oldest first; always contains `year`. */
      years: years.includes(year) ? years : [...years, year].sort(),
      groups: groupIndicatorYearCounts(summaries, year),
      lastUpdated: latestTimestamp(
        summaries.get(year)?.map((row) => row.lastUpdated),
      ),
      isLoading,
      isError: anchor.isError || loaded.failed[years.indexOf(year)] === true,
      refetch: () => queryClient.refetchQueries({ queryKey: summaryKey }),
    };
  }, [
    anchor.data,
    anchor.isLoading,
    anchor.isError,
    anchorYear,
    loaded,
    years,
    requestedYear,
    defaultYear,
    queryClient,
  ]);
}
