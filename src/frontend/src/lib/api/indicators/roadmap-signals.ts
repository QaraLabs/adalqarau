import type { RoadmapSignal } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { RiskIndicatorsService } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortOrder,
} from "@/lib/api/proto";
import { privateKey } from "@/lib/api/query-keys";
import { createGoClient } from "@/lib/api/transport";

export const ROADMAP_INDICATORS = [
  "direct_award_concentration",
  "repeated_need",
  "multi_supplier_fragmentation",
  "payment_without_act",
  "shared_supplier_contacts",
  "anomalous_prepayment",
] as const;

export type RoadmapIndicator = (typeof ROADMAP_INDICATORS)[number];
export type RoadmapSignalsInput = {
  indicator: RoadmapIndicator;
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sortField?: string;
  sortOrder?: SortOrder;
  truCode?: string;
};

export type { RoadmapSignal };

export const listRoadmapSignalsFn = createServerFn({ method: "POST" })
  .inputValidator((data: RoadmapSignalsInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.listRoadmapSignals(data);
  });

export function useRoadmapSignals(input: RoadmapSignalsInput) {
  const listRoadmapSignals = useServerFn(listRoadmapSignalsFn);
  return useQuery({
    queryKey: privateKey("risk-indicators", "roadmap-signals", input),
    queryFn: () => listRoadmapSignals({ data: input }),
    retry: false,
    placeholderData: (previous) => previous,
  });
}
