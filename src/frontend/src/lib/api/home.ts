import { HomeService } from "@proto/home/v1/home_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { useMemo } from "react";
import { z } from "zod";
import { groupIndicatorYearCounts, latestTimestamp } from "@/lib/overview";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { yearSchema } from "./validation";

export const getIndicatorsSummaryFn = createServerFn({ method: "POST" })
  .validator(z.object({ year: yearSchema }))
  .handler(async ({ data }) =>
    createGoClient(HomeService).getIndicatorsSummary(data),
  );

/**
 * Finding counts per dashboard indicator for one financial year. The server
 * scopes the counts to the viewer's regions, so they match the indicator
 * lists the viewer can open. Partnership intensity and joint bidders are not
 * dashboard indicators and are absent from the response.
 */
export function useIndicatorsSummary(year: number | undefined) {
  const getIndicatorsSummary = useServerFn(getIndicatorsSummaryFn);
  return useQuery({
    queryKey: privateKey("home", "indicators-summary", year),
    queryFn: () => getIndicatorsSummary({ data: { year: year! } }),
    enabled: year != null,
    staleTime: 2 * 60 * 1000,
  });
}

/**
 * The selected year's findings joined with the year before, for the overview
 * and the indicator catalog. `years` always contains the selected year so a
 * year from the URL stays selectable before the summary loads.
 */
export function useIndicatorYearCounts(year: number) {
  const summary = useIndicatorsSummary(year);
  const previous = useIndicatorsSummary(year - 1);
  const derived = useMemo(() => {
    const available = new Set(summary.data?.availableYears ?? []);
    available.add(year);
    return {
      groups: groupIndicatorYearCounts(
        summary.data?.indicators,
        previous.data?.indicators,
      ),
      years: [...available].sort((a, b) => b - a),
      lastUpdated: latestTimestamp(
        summary.data?.indicators.map((row) => row.lastUpdated),
      ),
    };
  }, [summary.data, previous.data, year]);
  return { summary, ...derived };
}
