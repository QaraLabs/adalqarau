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
    queryKey: ["viz", "market-stats"],
    queryFn: () => client.getMarketStats({}),
    staleTime: STALE,
  });
}

export function useTenderCompetition() {
  return useQuery({
    queryKey: ["viz", "tender-competition"],
    queryFn: () => client.getTenderCompetition({}),
    staleTime: STALE,
  });
}

export function useIndicatorsByRegion() {
  return useQuery({
    queryKey: ["viz", "indicators-by-region"],
    queryFn: () => client.getIndicatorsByRegion({}),
    staleTime: STALE,
  });
}

export function useIndicatorsByYear() {
  return useQuery({
    queryKey: ["viz", "indicators-by-year"],
    queryFn: () => client.getIndicatorsByYear({}),
    staleTime: STALE,
  });
}

export function useProcurementByTradeMethod() {
  return useQuery({
    queryKey: ["viz", "procurement-by-trade-method"],
    queryFn: () => client.getProcurementByTradeMethod({}),
    staleTime: STALE,
  });
}

export function useTenderDistribution() {
  return useQuery({
    queryKey: ["viz", "tender-distribution"],
    queryFn: () => client.getTenderDistribution({}),
    staleTime: STALE,
  });
}

export function useRegionalTrends(regionId: number | undefined) {
  return useQuery({
    queryKey: ["viz", "regional-trends", regionId],
    queryFn: () => client.getRegionalTrends({ regionId: regionId! }),
    enabled: !!regionId,
    staleTime: STALE,
  });
}

export function useHighRiskCobidders() {
  return useQuery({
    queryKey: ["viz", "high-risk-cobidders"],
    queryFn: () => client.getHighRiskCobidders({}),
    staleTime: STALE,
  });
}

export function useIndicatorStatusDistribution() {
  return useQuery({
    queryKey: ["viz", "indicator-status-distribution"],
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
    queryKey: ["viz", "company-graph", params],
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
