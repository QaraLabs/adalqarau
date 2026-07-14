import type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
} from "@proto/risk_indicators/v1/risk_indicators_pb";
import { RiskIndicatorsService } from "@proto/risk_indicators/v1/risk_indicators_pb";
import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { createServerFn, useServerFn } from "@tanstack/react-start";
import { toast } from "sonner";
import { m } from "@/paraglide/messages.js";
import type {
  PaginationInput,
  SortCriteriaInput,
  SortOptionsInput,
} from "../proto";
import { getErrorMessage } from "../errors";
import { privateKey } from "../query-keys";
import { createGoClient } from "../transport";

const QK = "risk-indicators";

export type RiskIndicatorFilters = {
  pagination: PaginationInput;
  searchText?: SortOptionsInput;
  year: number;
  status?: number;
  sortCriteria?: SortCriteriaInput[];
  truCode?: string;
};

type UpdateRiskIndicatorInput = {
  id: bigint;
  status: number;
  reason?: string;
};

export type {
  DuplicatePlanCost,
  RiskIndicatorPlanEvidence,
  SeasonalContractEvidence,
  SeasonalYearEndSpike,
  UnitQuantityAnomaly,
  UnitQuantityComparisonPosition,
};

export const listIndicatorAccessFlagsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listIndicatorAccessFlags({});
});

export function useIndicatorAccessFlags() {
  const listIndicatorAccessFlags = useServerFn(listIndicatorAccessFlagsFn);
  return useQuery({
    queryKey: privateKey(QK, "access-flags"),
    queryFn: () => listIndicatorAccessFlags(),
    staleTime: 60_000,
  });
}

export const listSeasonalYearEndSpikesFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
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

export const listSeasonalYearEndSpikeYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listSeasonalYearEndSpikeYears({});
});

export function useSeasonalYearEndSpikeYears() {
  const listSeasonalYearEndSpikeYears = useServerFn(
    listSeasonalYearEndSpikeYearsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "seasonal-year-end-spike", "years"),
    queryFn: () => listSeasonalYearEndSpikeYears(),
    staleTime: Infinity,
  });
}

export const updateSeasonalYearEndSpikeFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateSeasonalYearEndSpike(data);
  });

export function useUpdateSeasonalYearEndSpike() {
  const qc = useQueryClient();
  const updateSeasonalYearEndSpike = useServerFn(updateSeasonalYearEndSpikeFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateSeasonalYearEndSpike({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "seasonal-year-end-spike"),
      });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const listDuplicatePlanCostsFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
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

export const listDuplicatePlanCostYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listDuplicatePlanCostYears({});
});

export function useDuplicatePlanCostYears() {
  const listDuplicatePlanCostYears = useServerFn(listDuplicatePlanCostYearsFn);
  return useQuery({
    queryKey: privateKey(QK, "duplicate-plan-costs", "years"),
    queryFn: () => listDuplicatePlanCostYears(),
    staleTime: Infinity,
  });
}

export const updateDuplicatePlanCostFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateDuplicatePlanCost(data);
  });

export function useUpdateDuplicatePlanCost() {
  const qc = useQueryClient();
  const updateDuplicatePlanCost = useServerFn(updateDuplicatePlanCostFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateDuplicatePlanCost({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "duplicate-plan-costs"),
      });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}

export const listUnitQuantityAnomaliesFn = createServerFn({ method: "POST" })
  .inputValidator((data: RiskIndicatorFilters) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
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

export const listUnitQuantityAnomalyYearsFn = createServerFn({
  method: "GET",
}).handler(async () => {
  const client = createGoClient(RiskIndicatorsService);
  return client.listUnitQuantityAnomalyYears({});
});

export function useUnitQuantityAnomalyYears() {
  const listUnitQuantityAnomalyYears = useServerFn(
    listUnitQuantityAnomalyYearsFn,
  );
  return useQuery({
    queryKey: privateKey(QK, "unit-quantity-anomalies", "years"),
    queryFn: () => listUnitQuantityAnomalyYears(),
    staleTime: Infinity,
  });
}

type UnitQuantityComparisonInput = {
  anomalyId: bigint;
  pagination: PaginationInput;
};

export const getUnitQuantityAnomalyComparisonFn = createServerFn({
  method: "POST",
})
  .inputValidator((data: UnitQuantityComparisonInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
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

export const updateUnitQuantityAnomalyFn = createServerFn({ method: "POST" })
  .inputValidator((data: UpdateRiskIndicatorInput) => data)
  .handler(async ({ data }) => {
    const client = createGoClient(RiskIndicatorsService);
    return client.updateUnitQuantityAnomaly(data);
  });

export function useUpdateUnitQuantityAnomaly() {
  const qc = useQueryClient();
  const updateUnitQuantityAnomaly = useServerFn(updateUnitQuantityAnomalyFn);
  return useMutation({
    mutationFn: (vars: UpdateRiskIndicatorInput) =>
      updateUnitQuantityAnomaly({ data: vars }),
    onSuccess: () => {
      qc.invalidateQueries({
        queryKey: privateKey(QK, "unit-quantity-anomalies"),
      });
      toast.success(m.toast_status_updated());
    },
    onError: (error) => toast.error(getErrorMessage(error)),
  });
}
