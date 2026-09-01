import type {
  GetIndicatorsByRegionResponse,
  GetIndicatorsByYearResponse,
  GetProcurementByTradeMethodResponse,
  GetRegionalTrendsResponse,
  GetTenderCompetitionResponse,
  GetTenderDistributionResponse,
  HighRiskYearStats,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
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
  HighRiskYearStats,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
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

export const getTenderCompetitionFn = createServerFn({ method: "POST" })
  .validator(z.object({ excludeDirectProcurement: z.boolean() }))
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getTenderCompetition(data),
  );

export function useTenderCompetition(excludeDirectProcurement = false) {
  const getTenderCompetition = useServerFn(getTenderCompetitionFn);
  return useQuery({
    queryKey: privateKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () =>
      getTenderCompetition({
        data: { excludeDirectProcurement },
      }) as Promise<GetTenderCompetitionResponse>,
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
      }) as Promise<GetIndicatorsByRegionResponse>,
    enabled: year != null && authorization.ready,
    staleTime: STALE,
  });
}

export const getIndicatorsByYearFn = createServerFn({ method: "POST" })
  .validator(emptyInputSchema)
  .handler(async () =>
    createGoClient(VisualizationService).getIndicatorsByYear({}),
  );

export function useIndicatorsByYear() {
  const getIndicatorsByYear = useServerFn(getIndicatorsByYearFn);
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-year", authorization.scope),
    queryFn: () =>
      getIndicatorsByYear({ data: {} }) as Promise<GetIndicatorsByYearResponse>,
    enabled: authorization.ready,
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
      }) as Promise<GetProcurementByTradeMethodResponse>,
    staleTime: STALE,
  });
}

export const getTenderDistributionFn = createServerFn({ method: "POST" })
  .validator(
    z.object({ year: yearSchema, excludeDirectProcurement: z.boolean() }),
  )
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getTenderDistribution(data),
  );

export function useTenderDistribution(
  year: number | undefined,
  excludeDirectProcurement = false,
) {
  const getTenderDistribution = useServerFn(getTenderDistributionFn);
  return useQuery({
    queryKey: privateKey(
      "viz",
      "tender-distribution",
      year,
      excludeDirectProcurement,
    ),
    queryFn: () =>
      getTenderDistribution({
        data: { year: year!, excludeDirectProcurement },
      }) as Promise<GetTenderDistributionResponse>,
    enabled: year != null,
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
      }) as Promise<GetRegionalTrendsResponse>,
    enabled: !!regionId && authorization.ready,
    staleTime: STALE,
  });
}

export const getHighRiskCobiddersFn = createServerFn({ method: "GET" }).handler(
  async () => createGoClient(VisualizationService).getHighRiskCobidders({}),
);

export function useHighRiskCobidders() {
  const getHighRiskCobidders = useServerFn(getHighRiskCobiddersFn);
  return useQuery({
    queryKey: privateKey("viz", "high-risk-cobidders"),
    queryFn: () => getHighRiskCobidders(),
    staleTime: STALE,
  });
}

export type CompanyGraphInput = {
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

type CompanyGraphTransportFactory = (options: {
  private: true;
}) => Pick<
  ReturnType<typeof createGoClient<typeof VisualizationService>>,
  "getCompanyGraph"
>;

export function requestCompanyGraph(
  data: CompanyGraphInput,
  transportFactory: CompanyGraphTransportFactory,
) {
  return transportFactory({ private: true }).getCompanyGraph({
    graphType: data.graphType ?? GraphType.PARTNERSHIP,
    year: data.year,
    focusBin: data.focusBin ?? "",
  });
}

export const getCompanyGraphFn = createServerFn({ method: "POST" })
  .validator(companyGraphInputSchema)
  .handler(async ({ data }) =>
    requestCompanyGraph(data, (options) =>
      createGoClient(VisualizationService, options),
    ),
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
