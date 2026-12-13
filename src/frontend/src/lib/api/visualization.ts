import type {
  IndicatorYearData,
  MarketYearStats,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
} from "@proto/visualization/v1/visualization_pb";
import {
  GraphType,
  VisualizationService,
} from "@proto/visualization/v1/visualization_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import { privateKey } from "./query-keys";
import { createGoClient } from "./transport";
import { binSchema, emptyInputSchema, yearSchema } from "./validation";
import { useRoleVaryingQueryAuthorization } from "./viewer-authorization";

const STALE = 10 * 60 * 1000;
export type {
  IndicatorYearData,
  MarketYearStats,
  RegionIndicatorData,
  TradeMethodData,
  YearCount,
};

export const getMarketStatsFn = createServerFn({ method: "GET" }).handler(
  async () => createGoClient(VisualizationService).getMarketStats({}),
);

export function useMarketStats() {
  const getMarketStats = useServerFn(getMarketStatsFn);
  return useQuery({
    queryKey: privateKey("viz", "market-stats"),
    queryFn: () => getMarketStats(),
    staleTime: STALE,
  });
}

export const getIndicatorsByRegionFn = createServerFn({ method: "POST" })
  .validator(z.object({ year: yearSchema }))
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getIndicatorsByRegion(data),
  );

export function useIndicatorsByRegion(year: number | undefined) {
  const getIndicatorsByRegion = useServerFn(getIndicatorsByRegionFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey(
      "viz",
      "indicators-by-region",
      year,
      authorization.scope,
    ),
    queryFn: () =>
      getIndicatorsByRegion({
        data: { year: year! },
      }),
    enabled: year != null && authorization.ready,
    staleTime: STALE,
  });
}

export const getIndicatorsByYearFn = createServerFn({ method: "POST" })
  .validator(emptyInputSchema)
  .handler(async () =>
    createGoClient(VisualizationService).getIndicatorsByYear({}),
  );

export function useIndicatorsByYear(enabled = true) {
  const getIndicatorsByYear = useServerFn(getIndicatorsByYearFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-year", authorization.scope),
    queryFn: () => getIndicatorsByYear({ data: {} }),
    enabled: enabled && authorization.ready,
    staleTime: STALE,
  });
}

export const getProcurementByTradeMethodFn = createServerFn({ method: "POST" })
  .validator(emptyInputSchema)
  .handler(async () =>
    createGoClient(VisualizationService).getProcurementByTradeMethod({}),
  );

export function useProcurementByTradeMethod() {
  const getProcurementByTradeMethod = useServerFn(
    getProcurementByTradeMethodFn,
  );
  return useQuery({
    queryKey: privateKey("viz", "procurement-by-trade-method"),
    queryFn: () =>
      getProcurementByTradeMethod({
        data: {},
      }),
    staleTime: STALE,
  });
}

export const getRegionalTrendsFn = createServerFn({ method: "POST" })
  .validator(z.object({ regionId: z.number().int().min(1).max(20) }))
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getRegionalTrends(data),
  );

export function useRegionalTrends(regionId: number | undefined) {
  const getRegionalTrends = useServerFn(getRegionalTrendsFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey(
      "viz",
      "regional-trends",
      regionId,
      authorization.scope,
    ),
    queryFn: () =>
      getRegionalTrends({
        data: { regionId: regionId! },
      }),
    enabled: !!regionId && authorization.ready,
    staleTime: STALE,
  });
}

type CompanyGraphInput = {
  graphType?: GraphType;
  year: number;
  focusBin?: string;
};

const companyGraphInputSchema: z.ZodType<CompanyGraphInput> = z.object({
  graphType: z
    .union([
      z.literal(GraphType.UNSPECIFIED),
      z.literal(GraphType.PARTNERSHIP),
      z.literal(GraphType.JOINT_BIDDERS),
    ])
    .optional(),
  year: yearSchema,
  focusBin: binSchema.optional(),
});

export const getCompanyGraphFn = createServerFn({ method: "POST" })
  .validator(companyGraphInputSchema)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, { private: true }).getCompanyGraph({
      graphType: data.graphType ?? GraphType.PARTNERSHIP,
      year: data.year,
      focusBin: data.focusBin ?? "",
    }),
  );

export function useCompanyGraph(params: {
  graphType?: GraphType;
  year: number | undefined;
  focusBin?: string;
}) {
  const getCompanyGraph = useServerFn(getCompanyGraphFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey("viz", "company-graph", params, authorization.scope),
    queryFn: () => getCompanyGraph({ data: { ...params, year: params.year! } }),
    enabled: params.year != null && authorization.ready,
    staleTime: STALE,
  });
}
