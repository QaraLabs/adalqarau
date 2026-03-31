import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import {
  GraphType,
  VisualizationService,
} from "@/gen/visualization/v1/visualization_pb";
import type {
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
import { publicTransport, transport } from "./transport";

const client = createClient(VisualizationService, transport);
const publicClient = createClient(VisualizationService, publicTransport);

const STALE = 10 * 60 * 1000;
export const PUBLIC_VISUALIZATION_RANGE = {
  fromYear: 2016,
  toYear: 2019,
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

export function useMarketStats() {
  return useQuery({
    queryKey: privateKey("viz", "market-stats"),
    queryFn: () => client.getMarketStats({}),
    staleTime: STALE,
  });
}

export function useTenderCompetition(excludeDirectProcurement = false) {
  return useQuery({
    queryKey: privateKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () => client.getTenderCompetition({ excludeDirectProcurement }),
    staleTime: STALE,
  });
}

export function usePublicTenderCompetition(excludeDirectProcurement = false) {
  return useQuery({
    queryKey: publicKey("viz", "tender-competition", excludeDirectProcurement),
    queryFn: () =>
      publicClient.getTenderCompetition({
        excludeDirectProcurement,
        ...PUBLIC_VISUALIZATION_RANGE,
      }),
    staleTime: STALE,
  });
}

export function useIndicatorsByRegion() {
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-region"),
    queryFn: () => client.getIndicatorsByRegion({}),
    staleTime: STALE,
  });
}

export function usePublicIndicatorsByRegion(year?: number) {
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-region", year),
    queryFn: () => publicClient.getIndicatorsByRegion({ year }),
    staleTime: STALE,
  });
}

export function useIndicatorsByYear() {
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-year"),
    queryFn: () => client.getIndicatorsByYear({}),
    staleTime: STALE,
  });
}

export function usePublicIndicatorsByYear() {
  return useQuery({
    queryKey: publicKey("viz", "indicators-by-year"),
    queryFn: () => publicClient.getIndicatorsByYear(PUBLIC_VISUALIZATION_RANGE),
    staleTime: STALE,
  });
}

export function useProcurementByTradeMethod() {
  return useQuery({
    queryKey: privateKey("viz", "procurement-by-trade-method"),
    queryFn: () => client.getProcurementByTradeMethod({}),
    staleTime: STALE,
  });
}

export function usePublicProcurementByTradeMethod() {
  return useQuery({
    queryKey: publicKey("viz", "procurement-by-trade-method"),
    queryFn: () =>
      publicClient.getProcurementByTradeMethod(PUBLIC_VISUALIZATION_RANGE),
    staleTime: STALE,
  });
}

export function useTenderDistribution(excludeDirectProcurement = false) {
  return useQuery({
    queryKey: privateKey(
      "viz",
      "tender-distribution",
      excludeDirectProcurement,
    ),
    queryFn: () => client.getTenderDistribution({ excludeDirectProcurement }),
    staleTime: STALE,
  });
}

export function useRegionalTrends(regionId: number | undefined) {
  return useQuery({
    queryKey: privateKey("viz", "regional-trends", regionId),
    queryFn: () => client.getRegionalTrends({ regionId: regionId! }),
    enabled: !!regionId,
    staleTime: STALE,
  });
}

export function usePublicRegionalTrends(regionId: number | undefined) {
  return useQuery({
    queryKey: publicKey("viz", "regional-trends", regionId),
    queryFn: () =>
      publicClient.getRegionalTrends({
        regionId: regionId!,
        ...PUBLIC_VISUALIZATION_RANGE,
      }),
    enabled: !!regionId,
    staleTime: STALE,
  });
}

export function useHighRiskCobidders() {
  return useQuery({
    queryKey: privateKey("viz", "high-risk-cobidders"),
    queryFn: () => client.getHighRiskCobidders({}),
    staleTime: STALE,
  });
}

export function useIndicatorStatusDistribution() {
  return useQuery({
    queryKey: privateKey("viz", "indicator-status-distribution"),
    queryFn: () => client.getIndicatorStatusDistribution({}),
    staleTime: STALE,
  });
}

export function usePublicIndicatorStatusDistribution(year?: number) {
  return useQuery({
    queryKey: publicKey("viz", "indicator-status-distribution", year),
    queryFn: () => publicClient.getIndicatorStatusDistribution({ year }),
    staleTime: STALE,
  });
}

export function usePublicMarketStats() {
  return useQuery({
    queryKey: publicKey("viz", "market-stats"),
    queryFn: () => publicClient.getMarketStats(PUBLIC_VISUALIZATION_RANGE),
    staleTime: STALE,
  });
}

export function useCompanyGraph(params: {
  graphType?: GraphType;
  year?: number;
  focusBin?: string;
}) {
  return useQuery({
    queryKey: privateKey("viz", "company-graph", params),
    queryFn: () =>
      client.getCompanyGraph({
        graphType: params.graphType ?? GraphType.PARTNERSHIP,
        year: params.year,
        focusBin: params.focusBin ?? "",
      }),
    staleTime: STALE,
  });
}
