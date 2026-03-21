import { createClient } from "@connectrpc/connect";
import { useQuery } from "@tanstack/react-query";
import { VisualizationService } from "@/gen/visualization/v1/visualization_pb";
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
import { privateKey } from "./query-keys";
import { transport } from "./transport";

const client = createClient(VisualizationService, transport);

const STALE = 10 * 60 * 1000;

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

export function useIndicatorsByRegion() {
  return useQuery({
    queryKey: privateKey("viz", "indicators-by-region"),
    queryFn: () => client.getIndicatorsByRegion({}),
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

export function useProcurementByTradeMethod() {
  return useQuery({
    queryKey: privateKey("viz", "procurement-by-trade-method"),
    queryFn: () => client.getProcurementByTradeMethod({}),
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

export function useCompanyGraph(params: {
  graphType?: number;
  year?: number;
  minEdgeWeight?: number;
  minPercentage?: number;
  participantCount?: number;
  focusBins?: string[];
}) {
  return useQuery({
    queryKey: privateKey("viz", "company-graph", params),
    queryFn: () =>
      client.getCompanyGraph({
        graphType: params.graphType ?? 0,
        year: params.year,
        minEdgeWeight: params.minEdgeWeight ?? 0,
        minPercentage: params.minPercentage ?? 0,
        participantCount: params.participantCount ?? 0,
        focusBins: params.focusBins ?? [],
      }),
    staleTime: STALE,
  });
}
