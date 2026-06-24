import { toJson } from "@bufbuild/protobuf";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import {
  GetMarketStatsResponseSchema,
  GraphType,
  VisualizationService,
} from "@/gen/visualization/v1/visualization_pb";
import type {
  GetMarketStatsResponse,
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
} from "@/gen/visualization/v1/visualization_pb";
import { privateKey, publicKey } from "./query-keys";
import { createGoClient } from "./transport";

const STALE = 10 * 60 * 1000;
export const PUBLIC_VISUALIZATION_RANGE = {
  fromYear: 2016,
} as const;

export type {
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
};

type PublicMarketStats = {
  years: Array<{
    year: number;
    contractCount: string;
    uniqueCustomers: string;
    uniqueSuppliers: string;
  }>;
  totalContracts: string;
  totalCustomers: string;
  totalSuppliers: string;
  lastUpdated?: string;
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
  .inputValidator(
    (data: { excludeDirectProcurement: boolean; public?: boolean }) => data,
  )
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getTenderCompetition({
      excludeDirectProcurement: data.excludeDirectProcurement,
      ...(data.public ? PUBLIC_VISUALIZATION_RANGE : {}),
    }),
  );

export function useTenderCompetition(excludeDirectProcurement = false) {
  const getTenderCompetition = useServerFn(getTenderCompetitionFn);
  return useQuery({
    queryKey: privateKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () => getTenderCompetition({ data: { excludeDirectProcurement } }),
    staleTime: STALE,
  });
}

export function usePublicTenderCompetition(excludeDirectProcurement = false) {
  const getTenderCompetition = useServerFn(getTenderCompetitionFn);
  return useQuery({
    queryKey: publicKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () =>
      getTenderCompetition({
        data: { excludeDirectProcurement, public: true },
      }),
    staleTime: STALE,
  });
}

export const getIndicatorsByRegionFn = createServerFn({ method: "POST" })
  .inputValidator((data: { year?: number; public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorsByRegion({ year: data.year }),
  );

export function useIndicatorsByRegion() {
  const getIndicatorsByRegion = useServerFn(getIndicatorsByRegionFn);
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-region"),
    queryFn: () => getIndicatorsByRegion({ data: {} }),
    staleTime: STALE,
  });
}

export function usePublicIndicatorsByRegion(year?: number) {
  const getIndicatorsByRegion = useServerFn(getIndicatorsByRegionFn);
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-region", year),
    queryFn: () => getIndicatorsByRegion({ data: { year, public: true } }),
    staleTime: STALE,
  });
}

export const getIndicatorsByYearFn = createServerFn({ method: "POST" })
  .inputValidator((data: { public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorsByYear(data.public ? PUBLIC_VISUALIZATION_RANGE : {}),
  );

export function useIndicatorsByYear() {
  const getIndicatorsByYear = useServerFn(getIndicatorsByYearFn);
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-year"),
    queryFn: () => getIndicatorsByYear({ data: {} }),
    staleTime: STALE,
  });
}

export function usePublicIndicatorsByYear() {
  const getIndicatorsByYear = useServerFn(getIndicatorsByYearFn);
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-year"),
    queryFn: () => getIndicatorsByYear({ data: { public: true } }),
    staleTime: STALE,
  });
}

export const getProcurementByTradeMethodFn = createServerFn({ method: "POST" })
  .inputValidator((data: { public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getProcurementByTradeMethod(
      data.public ? PUBLIC_VISUALIZATION_RANGE : {},
    ),
  );

export function useProcurementByTradeMethod() {
  const getProcurementByTradeMethod = useServerFn(
    getProcurementByTradeMethodFn,
  );
  return useQuery({
    queryKey: privateKey("viz", "procurement-by-trade-method"),
    queryFn: () => getProcurementByTradeMethod({ data: {} }),
    staleTime: STALE,
  });
}

export function usePublicProcurementByTradeMethod() {
  const getProcurementByTradeMethod = useServerFn(
    getProcurementByTradeMethodFn,
  );
  return useQuery({
    queryKey: publicKey("viz", "procurement-by-trade-method"),
    queryFn: () => getProcurementByTradeMethod({ data: { public: true } }),
    staleTime: STALE,
  });
}

export const getTenderDistributionFn = createServerFn({ method: "POST" })
  .inputValidator((data: { excludeDirectProcurement: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getTenderDistribution(data),
  );

export function useTenderDistribution(excludeDirectProcurement = false) {
  const getTenderDistribution = useServerFn(getTenderDistributionFn);
  return useQuery({
    queryKey: privateKey(
      "viz",
      "tender-distribution",
      excludeDirectProcurement,
    ),
    queryFn: () =>
      getTenderDistribution({ data: { excludeDirectProcurement } }),
    staleTime: STALE,
  });
}

export const getRegionalTrendsFn = createServerFn({ method: "POST" })
  .inputValidator((data: { regionId: number; public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getRegionalTrends({
      regionId: data.regionId,
      ...(data.public ? PUBLIC_VISUALIZATION_RANGE : {}),
    }),
  );

export function useRegionalTrends(regionId: number | undefined) {
  const getRegionalTrends = useServerFn(getRegionalTrendsFn);
  return useQuery({
    queryKey: privateKey("viz", "regional-trends", regionId),
    queryFn: () => getRegionalTrends({ data: { regionId: regionId! } }),
    enabled: !!regionId,
    staleTime: STALE,
  });
}

export function usePublicRegionalTrends(regionId: number | undefined) {
  const getRegionalTrends = useServerFn(getRegionalTrendsFn);
  return useQuery({
    queryKey: publicKey("viz", "regional-trends", regionId),
    queryFn: () =>
      getRegionalTrends({ data: { regionId: regionId!, public: true } }),
    enabled: !!regionId,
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

export const getIndicatorStatusDistributionFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: { year?: number; public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorStatusDistribution({ year: data.year }),
  );

export function useIndicatorStatusDistribution() {
  const getIndicatorStatusDistribution = useServerFn(
    getIndicatorStatusDistributionFn,
  );
  return useQuery({
    queryKey: privateKey("viz", "indicator-status-distribution"),
    queryFn: () => getIndicatorStatusDistribution({ data: {} }),
    staleTime: STALE,
  });
}

export function usePublicIndicatorStatusDistribution(year?: number) {
  const getIndicatorStatusDistribution = useServerFn(
    getIndicatorStatusDistributionFn,
  );
  return useQuery({
    queryKey: publicKey("viz", "indicator-status-distribution", year),
    queryFn: () =>
      getIndicatorStatusDistribution({ data: { year, public: true } }),
    staleTime: STALE,
  });
}

export const getPublicMarketStatsFn = createServerFn({ method: "GET" }).handler(
  async () => {
    const stats = await createGoClient(VisualizationService, {
      private: false,
    }).getMarketStats(PUBLIC_VISUALIZATION_RANGE);

    return toPublicMarketStats(stats);
  },
);

export function usePublicMarketStats() {
  const getPublicMarketStats = useServerFn(getPublicMarketStatsFn);
  return useQuery({
    queryKey: publicKey("viz", "market-stats"),
    queryFn: () => getPublicMarketStats() as Promise<PublicMarketStats>,
    staleTime: STALE,
  });
}

function toPublicMarketStats(stats: GetMarketStatsResponse): PublicMarketStats {
  return toJson(GetMarketStatsResponseSchema, stats, {
    alwaysEmitImplicit: true,
  }) as PublicMarketStats;
}

type CompanyGraphInput = {
  graphType?: GraphType;
  year?: number;
  focusBin?: string;
};

export const getCompanyGraphFn = createServerFn({ method: "POST" })
  .inputValidator((data: CompanyGraphInput) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService).getCompanyGraph({
      graphType: data.graphType ?? GraphType.PARTNERSHIP,
      year: data.year,
      focusBin: data.focusBin ?? "",
    }),
  );

export function useCompanyGraph(params: {
  graphType?: GraphType;
  year?: number;
  focusBin?: string;
}) {
  const getCompanyGraph = useServerFn(getCompanyGraphFn);
  return useQuery({
    queryKey: privateKey("viz", "company-graph", params),
    queryFn: () => getCompanyGraph({ data: params }),
    staleTime: STALE,
  });
}
