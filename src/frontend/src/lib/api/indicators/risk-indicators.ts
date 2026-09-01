import type { DuplicatePlanCost } from "@proto/indicators/v1/duplicate_plan_costs_pb";
import type {
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
} from "@proto/indicators/v1/seasonal_year_end_spike_pb";
import type {
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
} from "@proto/indicators/v1/unit_quantity_anomalies_pb";
import type { RiskIndicatorPlanEvidence } from "@proto/shared/v1/shared_pb";
import { DuplicatePlanCostsService } from "@proto/indicators/v1/duplicate_plan_costs_pb";
import { SeasonalYearEndSpikeService } from "@proto/indicators/v1/seasonal_year_end_spike_pb";
import { UnitQuantityAnomaliesService } from "@proto/indicators/v1/unit_quantity_anomalies_pb";
import { useQuery } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { z } from "zod";
import type {
  CommonFiltersInput,
  PaginationInput,
  SortCriteriaInput,
} from "../proto";
import { SortIndicator } from "../proto";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";
import {
  boundedTextSchema,
  commonFiltersSchema,
  paginationSchema,
  positiveBigIntSchema,
  sortCriteriaSchema,
} from "../validation";

const QK = "risk-indicators";

export type RiskIndicatorFilters = {
  pagination: PaginationInput;
  commonFilters?: CommonFiltersInput;
  sort?: SortCriteriaInput;
  truCode?: string;
};

export type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
};

const riskIndicatorFiltersSchema = z.object({
  pagination: paginationSchema,
  commonFilters: commonFiltersSchema.optional(),
  sort: sortCriteriaSchema.optional(),
  truCode: boundedTextSchema.optional(),
});

type StandaloneRiskIndicator =
  | SortIndicator.SEASONAL_YEAR_END_SPIKE
  | SortIndicator.DUPLICATE_PLAN_COSTS
  | SortIndicator.UNIT_QUANTITY_ANOMALIES;

export const listSeasonalYearEndSpikesFn = createServerFn({ method: "POST" })
  .validator(riskIndicatorFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(SeasonalYearEndSpikeService);
    return client.listSeasonalYearEndSpikes(data);
  });

export function useSeasonalYearEndSpikes(req: RiskIndicatorFilters | null) {
  const listSeasonalYearEndSpikes = useServerFn(listSeasonalYearEndSpikesFn);
  return useQuery({
    queryKey: privateKey(QK, "seasonal-year-end-spike", req),
    queryFn: () => listSeasonalYearEndSpikes({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const getRiskIndicatorFilterOptionsFn = createServerFn({
  method: "GET",
})
  .validator(
    z.union([
      z.literal(SortIndicator.SEASONAL_YEAR_END_SPIKE),
      z.literal(SortIndicator.DUPLICATE_PLAN_COSTS),
      z.literal(SortIndicator.UNIT_QUANTITY_ANOMALIES),
    ]),
  )
  .handler(async ({ data: indicator }) => {
    switch (indicator) {
      case SortIndicator.SEASONAL_YEAR_END_SPIKE:
        return createGoClient(SeasonalYearEndSpikeService).getFilterOptions({});
      case SortIndicator.DUPLICATE_PLAN_COSTS:
        return createGoClient(DuplicatePlanCostsService).getFilterOptions({});
      case SortIndicator.UNIT_QUANTITY_ANOMALIES:
        return createGoClient(UnitQuantityAnomaliesService).getFilterOptions(
          {},
        );
      default:
        throw new Error(`Unsupported indicator: ${indicator}`);
    }
  });

export function useRiskIndicatorFilterOptions(
  indicator: StandaloneRiskIndicator,
) {
  const getFilterOptions = useServerFn(getRiskIndicatorFilterOptionsFn);
  return useQuery({
    queryKey: privateKey(QK, "filter-options", indicator),
    queryFn: () => getFilterOptions({ data: indicator }),
    staleTime: Infinity,
  });
}

export const listDuplicatePlanCostsFn = createServerFn({ method: "POST" })
  .validator(riskIndicatorFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(DuplicatePlanCostsService);
    return client.listDuplicatePlanCosts(data);
  });

export function useDuplicatePlanCosts(req: RiskIndicatorFilters | null) {
  const listDuplicatePlanCosts = useServerFn(listDuplicatePlanCostsFn);
  return useQuery({
    queryKey: privateKey(QK, "duplicate-plan-costs", req),
    queryFn: () => listDuplicatePlanCosts({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

export const listUnitQuantityAnomaliesFn = createServerFn({ method: "POST" })
  .validator(riskIndicatorFiltersSchema)
  .handler(async ({ data }) => {
    const client = createGoClient(UnitQuantityAnomaliesService);
    return client.listUnitQuantityAnomalies(data);
  });

export function useUnitQuantityAnomalies(req: RiskIndicatorFilters | null) {
  const listUnitQuantityAnomalies = useServerFn(listUnitQuantityAnomaliesFn);
  return useQuery({
    queryKey: privateKey(QK, "unit-quantity-anomalies", req),
    queryFn: () => listUnitQuantityAnomalies({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
  });
}

type UnitQuantityComparisonInput = {
  anomalyId: bigint;
  pagination: PaginationInput;
};

export const getUnitQuantityAnomalyComparisonFn = createServerFn({
  method: "POST",
})
  .validator(
    z.object({
      anomalyId: positiveBigIntSchema,
      pagination: paginationSchema,
    }),
  )
  .handler(async ({ data }) => {
    const client = createGoClient(UnitQuantityAnomaliesService);
    return client.getUnitQuantityAnomalyComparison(data);
  });

export function useUnitQuantityAnomalyComparison(
  req: UnitQuantityComparisonInput | null,
) {
  const getComparison = useServerFn(getUnitQuantityAnomalyComparisonFn);
  return useQuery({
    queryKey: privateKey(
      QK,
      "unit-quantity-anomalies",
      "comparison",
      req?.anomalyId.toString(),
      req?.pagination.page,
      req?.pagination.limit,
    ),
    queryFn: () => getComparison({ data: req! }),
    enabled: !!req,
    placeholderData: (prev) => prev,
    staleTime: 5 * 60 * 1000,
  });
}
