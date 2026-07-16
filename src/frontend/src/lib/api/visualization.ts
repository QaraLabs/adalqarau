import type {
  GetMarketStatsResponse,
  GetIndicatorsByRegionResponse,
  GetIndicatorsByYearResponse,
  GetProcurementByTradeMethodResponse,
  GetRegionalTrendsResponse,
  GetTenderCompetitionResponse,
  GetTenderDistributionResponse,
  HighRiskYearStats,
  IndicatorStatusCounts,
  IndicatorYearData,
  MarketYearStats,
  ParticipantCountBucket,
  RegionIndicatorData,
  TenderCompetitionYearStats,
  TradeMethodData,
  YearCount,
} from "@proto/visualization/v1/visualization_pb";
import { toJson } from "@bufbuild/protobuf";
import {
  GetMarketStatsResponseSchema,
  GetIndicatorsByRegionResponseSchema,
  GetIndicatorsByYearResponseSchema,
  GetProcurementByTradeMethodResponseSchema,
  GetRegionalTrendsResponseSchema,
  GetTenderCompetitionResponseSchema,
  GraphType,
  VisualizationService,
} from "@proto/visualization/v1/visualization_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { privateKey, publicKey } from "./query-keys";
import { createGoClient } from "./transport";
import { useRoleVaryingQueryAuthorization } from "./viewer-authorization";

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

type PublicYearCount = {
  year: number;
  count: bigint | number | string;
};

type PublicIndicatorYearData = {
  indicator: string;
  label: string;
  years: PublicYearCount[];
};

type PublicTenderCompetitionStats = {
  years: Array<{
    year: number;
    avgParticipants: number;
    totalTenders: string;
  }>;
  lastUpdated?: string;
};

type PublicIndicatorsByRegion = {
  regions: Array<{
    regionId: number;
    regionName: string;
    indicators: Array<{
      indicator: string;
      label: string;
      count: bigint | number | string;
    }>;
    totalContracts: bigint | number | string;
    contracts10mCount: bigint | number | string;
    directContractsCount: bigint | number | string;
    items100kCount: bigint | number | string;
    uniquePairsCount: bigint | number | string;
  }>;
  lastUpdated?: string;
};

type PublicIndicatorsByYear = {
  indicators: PublicIndicatorYearData[];
  lastUpdated?: string;
};

type PublicRegionalTrends = {
  regionId: number;
  regionName: string;
  indicators: PublicIndicatorYearData[];
  contractsByYears: PublicYearCount[];
  contracts10mByYears: PublicYearCount[];
  directContractsByYears: PublicYearCount[];
  items100kByYears: PublicYearCount[];
  uniquePairsByYears: PublicYearCount[];
  lastUpdated?: string;
};

type PublicProcurementByTradeMethod = {
  tradeMethods: Array<{
    tradeMethod: string;
    years: PublicYearCount[];
    tradeMethodKk?: string;
  }>;
  availableTradeMethods: string[];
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
  .handler(async ({ data }) => {
    const competition = await createGoClient(VisualizationService, {
      private: !data.public,
    }).getTenderCompetition({
      excludeDirectProcurement: data.excludeDirectProcurement,
      ...(data.public ? PUBLIC_VISUALIZATION_RANGE : {}),
    });

    if (data.public) {
      return toJson(GetTenderCompetitionResponseSchema, competition, {
        alwaysEmitImplicit: true,
      });
    }

    return competition;
  });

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

export function usePublicTenderCompetition(excludeDirectProcurement = false) {
  const getTenderCompetition = useServerFn(getTenderCompetitionFn);
  return useQuery({
    queryKey: publicKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () =>
      getTenderCompetition({
        data: { excludeDirectProcurement, public: true },
      }) as Promise<PublicTenderCompetitionStats>,
    staleTime: STALE,
  });
}

export const getIndicatorsByRegionFn = createServerFn({ method: "POST" })
  .inputValidator((data: { year: number; public?: boolean }) => data)
  .handler(async ({ data }) => {
    const regions = await createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorsByRegion({ year: data.year });

    if (data.public) {
      return toJson(GetIndicatorsByRegionResponseSchema, regions, {
        alwaysEmitImplicit: true,
      });
    }

    return regions;
  });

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

export function usePublicIndicatorsByRegion(year: number | undefined) {
  const getIndicatorsByRegion = useServerFn(getIndicatorsByRegionFn);
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-region", year),
    queryFn: () =>
      getIndicatorsByRegion({
        data: { year: year!, public: true },
      }) as Promise<PublicIndicatorsByRegion>,
    enabled: year != null,
    staleTime: STALE,
  });
}

export const getIndicatorsByYearFn = createServerFn({ method: "POST" })
  .inputValidator((data: { public?: boolean }) => data)
  .handler(async ({ data }) => {
    const indicators = await createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorsByYear(data.public ? PUBLIC_VISUALIZATION_RANGE : {});

    if (data.public) {
      return toJson(GetIndicatorsByYearResponseSchema, indicators, {
        alwaysEmitImplicit: true,
      });
    }

    return indicators;
  });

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

export function usePublicIndicatorsByYear() {
  const getIndicatorsByYear = useServerFn(getIndicatorsByYearFn);
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-year"),
    queryFn: () =>
      getIndicatorsByYear({
        data: { public: true },
      }) as Promise<PublicIndicatorsByYear>,
    staleTime: STALE,
  });
}

export const getProcurementByTradeMethodFn = createServerFn({ method: "POST" })
  .inputValidator((data: { public?: boolean }) => data)
  .handler(async ({ data }) => {
    const methods = await createGoClient(VisualizationService, {
      private: !data.public,
    }).getProcurementByTradeMethod(
      data.public ? PUBLIC_VISUALIZATION_RANGE : {},
    );

    if (data.public) {
      return toJson(GetProcurementByTradeMethodResponseSchema, methods, {
        alwaysEmitImplicit: true,
      });
    }

    return methods;
  });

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

export function usePublicProcurementByTradeMethod() {
  const getProcurementByTradeMethod = useServerFn(
    getProcurementByTradeMethodFn,
  );
  return useQuery({
    queryKey: publicKey("viz", "procurement-by-trade-method"),
    queryFn: () =>
      getProcurementByTradeMethod({
        data: { public: true },
      }) as Promise<PublicProcurementByTradeMethod>,
    staleTime: STALE,
  });
}

export const getTenderDistributionFn = createServerFn({ method: "POST" })
  .inputValidator(
    (data: { year: number; excludeDirectProcurement: boolean }) => data,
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
  .inputValidator((data: { regionId: number; public?: boolean }) => data)
  .handler(async ({ data }) => {
    const trends = await createGoClient(VisualizationService, {
      private: !data.public,
    }).getRegionalTrends({
      regionId: data.regionId,
      ...(data.public ? PUBLIC_VISUALIZATION_RANGE : {}),
    });

    if (data.public) {
      return toJson(GetRegionalTrendsResponseSchema, trends, {
        alwaysEmitImplicit: true,
      });
    }

    return trends;
  });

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

export function usePublicRegionalTrends(regionId: number | undefined) {
  const getRegionalTrends = useServerFn(getRegionalTrendsFn);
  return useQuery({
    queryKey: publicKey("viz", "regional-trends", regionId),
    queryFn: () =>
      getRegionalTrends({
        data: { regionId: regionId!, public: true },
      }) as Promise<PublicRegionalTrends>,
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
  .inputValidator((data: { year: number; public?: boolean }) => data)
  .handler(async ({ data }) =>
    createGoClient(VisualizationService, {
      private: !data.public,
    }).getIndicatorStatusDistribution({ year: data.year }),
  );

export function useIndicatorStatusDistribution(year: number | undefined) {
  const getIndicatorStatusDistribution = useServerFn(
    getIndicatorStatusDistributionFn,
  );
  const authorization = useRoleVaryingQueryAuthorization();
  return useQuery({
    queryKey: privateKey(
      "viz",
      "indicator-status-distribution",
      year,
      authorization.scope,
    ),
    queryFn: () => getIndicatorStatusDistribution({ data: { year: year! } }),
    enabled: year != null && authorization.ready,
    staleTime: STALE,
  });
}

export function usePublicIndicatorStatusDistribution(year: number | undefined) {
  const getIndicatorStatusDistribution = useServerFn(
    getIndicatorStatusDistributionFn,
  );
  return useQuery({
    queryKey: publicKey("viz", "indicator-status-distribution", year),
    queryFn: () =>
      getIndicatorStatusDistribution({ data: { year: year!, public: true } }),
    enabled: year != null,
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
    queryFn: () => getPublicMarketStats(),
    staleTime: STALE,
  });
}

function toPublicMarketStats(stats: GetMarketStatsResponse): PublicMarketStats {
  return toJson(GetMarketStatsResponseSchema, stats, {
    alwaysEmitImplicit: true,
  }) as PublicMarketStats;
}

export type CompanyGraphInput = {
  graphType?: GraphType;
  year: number;
  focusBin?: string;
};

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
  .inputValidator((data: CompanyGraphInput) => data)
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
